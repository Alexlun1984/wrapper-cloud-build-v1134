// Package rag implements retrieval-augmented generation over the learning
// material catalog: chunk materials, embed the chunks, and answer a query
// with the closest chunks by cosine similarity. The embedding step is a
// pluggable provider so a real model can replace the local fallback without
// touching the indexing or search code.
package rag

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

// ErrRateLimited is returned when Voyage AI throttles a request (429). Voyage
// accounts without a payment method on file are capped at 3 requests/minute,
// so the offline embed-materials pipeline retries on this error; live search
// requests surface it as a normal error instead of blocking the caller.
var ErrRateLimited = errors.New("voyage: rate limited, retry after a pause")

// EmbeddingProvider turns text into a fixed-size vector.
type EmbeddingProvider interface {
	// Embed embeds a batch of document chunks for indexing.
	Embed(ctx context.Context, texts []string) ([][]float32, error)
	// EmbedQuery embeds a single search query. Kept separate from Embed
	// because Voyage trains an asymmetric encoder: a query and its matching
	// document land close in vector space only when each is embedded with
	// its own input_type. Embedding a query the same way as a document
	// measurably weakens retrieval (verified empirically against this
	// catalog: top result for "какие уровни коэффициентов у оклейщика" was
	// an unrelated HR document at input_type=document, the correct
	// "Система коэффициентов" chunk at input_type=query).
	EmbedQuery(ctx context.Context, text string) ([]float32, error)
	Dimensions() int
	// Name identifies the provider+model in the persisted embeddings file so
	// a stale index (embedded with a different model) is never queried with
	// mismatched query vectors.
	Name() string
}

// NewProviderFromEnv selects Voyage AI (Anthropic's recommended embedding
// partner — Claude has no first-party embeddings endpoint) when
// VOYAGE_API_KEY is set, otherwise a dependency-free local fallback so the
// pipeline still runs end-to-end without any external key.
func NewProviderFromEnv() EmbeddingProvider {
	if key := strings.TrimSpace(os.Getenv("VOYAGE_API_KEY")); key != "" {
		model := strings.TrimSpace(os.Getenv("VOYAGE_EMBEDDING_MODEL"))
		if model == "" {
			model = "voyage-3-lite"
		}
		return &VoyageProvider{apiKey: key, model: model, httpClient: &http.Client{Timeout: 30 * time.Second}}
	}
	return &LocalHashProvider{dimensions: 256}
}

// --- Voyage AI ---

type VoyageProvider struct {
	apiKey          string
	model           string
	httpClient      *http.Client
	lastUsageTokens atomic.Int64
}

func (p *VoyageProvider) Name() string { return "voyage:" + p.model }

func (p *VoyageProvider) Dimensions() int {
	if p.model == "voyage-3-lite" {
		return 512
	}
	return 1024
}

type voyageRequest struct {
	Input     []string `json:"input"`
	Model     string   `json:"model"`
	InputType string   `json:"input_type,omitempty"`
}

type voyageResponse struct {
	Data []struct {
		Embedding []float32 `json:"embedding"`
		Index     int       `json:"index"`
	} `json:"data"`
	Usage struct {
		TotalTokens int `json:"total_tokens"`
	} `json:"usage"`
}

// LastUsageTokens returns the token usage reported by the most recent
// successful request. The offline indexer uses it to stay below free TPM
// limits without adding latency to live query embedding.
func (p *VoyageProvider) LastUsageTokens() int {
	return int(p.lastUsageTokens.Load())
}

func (p *VoyageProvider) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	return p.embed(ctx, texts, "document")
}

func (p *VoyageProvider) EmbedQuery(ctx context.Context, text string) ([]float32, error) {
	vectors, err := p.embed(ctx, []string{text}, "query")
	if err != nil {
		return nil, err
	}
	if len(vectors) == 0 {
		return nil, fmt.Errorf("no embedding returned for query")
	}
	return vectors[0], nil
}

func (p *VoyageProvider) embed(ctx context.Context, texts []string, inputType string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}
	p.lastUsageTokens.Store(0)
	payload, err := json.Marshal(voyageRequest{Input: texts, Model: p.model, InputType: inputType})
	if err != nil {
		return nil, fmt.Errorf("encode voyage request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.voyageai.com/v1/embeddings", strings.NewReader(string(payload)))
	if err != nil {
		return nil, fmt.Errorf("build voyage request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call voyage embeddings: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if detail := strings.TrimSpace(string(body)); detail != "" {
			return nil, fmt.Errorf("%w: %s", ErrRateLimited, detail)
		}
		return nil, ErrRateLimited
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("voyage embeddings returned status %d", resp.StatusCode)
	}
	var decoded voyageResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return nil, fmt.Errorf("decode voyage response: %w", err)
	}
	p.lastUsageTokens.Store(int64(decoded.Usage.TotalTokens))
	vectors := make([][]float32, len(texts))
	for _, item := range decoded.Data {
		if item.Index >= 0 && item.Index < len(vectors) {
			vectors[item.Index] = item.Embedding
		}
	}
	return vectors, nil
}

// --- Local fallback (no external calls, deterministic) ---

// LocalHashProvider hashes word tokens into a fixed-size vector (the
// "hashing trick"). It proves the chunking/indexing/search mechanics without
// any API key; swap in VoyageProvider for real semantic quality.
type LocalHashProvider struct {
	dimensions int
}

func (p *LocalHashProvider) Name() string    { return "local-hash" }
func (p *LocalHashProvider) Dimensions() int { return p.dimensions }

func (p *LocalHashProvider) Embed(_ context.Context, texts []string) ([][]float32, error) {
	vectors := make([][]float32, len(texts))
	for i, text := range texts {
		vectors[i] = hashEmbed(text, p.dimensions)
	}
	return vectors, nil
}

func (p *LocalHashProvider) EmbedQuery(_ context.Context, text string) ([]float32, error) {
	return hashEmbed(text, p.dimensions), nil
}

func hashEmbed(text string, dimensions int) []float32 {
	vector := make([]float32, dimensions)
	for _, token := range tokenize(text) {
		vector[fnv1a(token)%uint32(dimensions)]++
	}
	normalize(vector)
	return vector
}

func tokenize(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		isLatin := r >= 'a' && r <= 'z'
		isDigit := r >= '0' && r <= '9'
		isCyrillic := r >= 'а' && r <= 'я'
		return !(isLatin || isDigit || isCyrillic || r == 'ё')
	})
}

func fnv1a(s string) uint32 {
	var h uint32 = 2166136261
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 16777619
	}
	return h
}

func normalize(vector []float32) {
	var sumSquares float64
	for _, v := range vector {
		sumSquares += float64(v) * float64(v)
	}
	if sumSquares == 0 {
		return
	}
	norm := float32(1 / math.Sqrt(sumSquares))
	for i := range vector {
		vector[i] *= norm
	}
}
