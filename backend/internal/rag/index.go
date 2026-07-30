package rag

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
)

// EmbeddedChunk is a Chunk plus its persisted vector — what the offline
// embedding job (cmd/embed-materials) writes and the online index loads.
type EmbeddedChunk struct {
	Chunk
	Vector []float32 `json:"vector"`
}

type embeddingFile struct {
	Provider    string          `json:"provider"`
	Dimensions  int             `json:"dimensions"`
	GeneratedAt string          `json:"generatedAt"`
	Chunks      []EmbeddedChunk `json:"chunks"`
}

// Index is a brute-force cosine-similarity search over embedded chunks held
// in memory. Fine up to a few thousand chunks — today's catalog is a few
// hundred; move to DuckDB's vss extension (or a dedicated vector store) if
// the material catalog grows an order of magnitude past that.
type Index struct {
	provider    EmbeddingProvider
	chunks      []EmbeddedChunk
	generatedAt string
}

func NewIndex(provider EmbeddingProvider, chunks []EmbeddedChunk) *Index {
	return &Index{provider: provider, chunks: chunks}
}

// IndexStats exposes non-sensitive operational metadata for admin diagnostics.
// It intentionally contains no vectors, chunk text, credentials or file paths.
type IndexStats struct {
	Provider    string `json:"provider"`
	Dimensions  int    `json:"dimensions"`
	Chunks      int    `json:"chunks"`
	Materials   int    `json:"materials"`
	GeneratedAt string `json:"generatedAt,omitempty"`
}

func (index *Index) Stats() IndexStats {
	if index == nil {
		return IndexStats{}
	}
	materials := make(map[string]struct{})
	for _, chunk := range index.chunks {
		materials[chunk.MaterialID] = struct{}{}
	}
	return IndexStats{
		Provider:    index.provider.Name(),
		Dimensions:  index.provider.Dimensions(),
		Chunks:      len(index.chunks),
		Materials:   len(materials),
		GeneratedAt: index.generatedAt,
	}
}

// LoadIndex reads a previously generated embeddings file. It refuses to load
// a file embedded with a different provider/model, since query vectors from
// today's provider would not be comparable to stale document vectors.
func LoadIndex(path string, provider EmbeddingProvider) (*Index, error) {
	payload, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read embeddings file: %w", err)
	}
	var file embeddingFile
	if err := json.Unmarshal(payload, &file); err != nil {
		return nil, fmt.Errorf("decode embeddings file: %w", err)
	}
	if file.Provider != provider.Name() {
		return nil, fmt.Errorf("embeddings were generated with provider %q, current provider is %q; regenerate with cmd/embed-materials", file.Provider, provider.Name())
	}
	return &Index{provider: provider, chunks: file.Chunks, generatedAt: file.GeneratedAt}, nil
}

// SaveEmbeddings writes chunks embedded by provider to path (cmd/embed-materials).
func SaveEmbeddings(path string, provider EmbeddingProvider, chunks []EmbeddedChunk, generatedAt string) error {
	file := embeddingFile{Provider: provider.Name(), Dimensions: provider.Dimensions(), GeneratedAt: generatedAt, Chunks: chunks}
	payload, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return fmt.Errorf("encode embeddings file: %w", err)
	}
	if err := os.WriteFile(path, payload, 0o644); err != nil {
		return fmt.Errorf("write embeddings file: %w", err)
	}
	return nil
}

// Result is a chunk with its similarity score, ready to hand to an LLM as
// grounding context or to cite back to the user.
type Result struct {
	Chunk
	Score float64 `json:"score"`
}

// Search embeds the query with the index's provider and returns the topK
// chunks ranked by cosine similarity — the retrieval half of RAG. The
// generation half (calling an LLM with these chunks as context) is a
// separate, later step this endpoint intentionally doesn't own.
func (index *Index) Search(ctx context.Context, query string, topK int) ([]Result, error) {
	if topK <= 0 {
		topK = 5
	}
	queryVector, err := index.provider.EmbedQuery(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("embed query: %w", err)
	}
	results := make([]Result, 0, len(index.chunks))
	queryTokens := meaningfulQueryTokens(query)
	for _, chunk := range index.chunks {
		score := cosineSimilarity(queryVector, chunk.Vector)
		searchable := strings.ToLower(chunk.Title + " " + chunk.Text)
		if len(queryTokens) > 0 {
			matches := 0
			seen := make(map[string]struct{}, len(queryTokens))
			for _, token := range queryTokens {
				if _, ok := seen[token]; ok {
					continue
				}
				seen[token] = struct{}{}
				if strings.Contains(searchable, token) {
					matches++
				}
			}
			lexicalScore := float64(matches) / float64(len(seen))
			if lexicalScore > score {
				score = lexicalScore
			}
		}
		results = append(results, Result{Chunk: chunk.Chunk, Score: score})
	}
	sort.Slice(results, func(i, j int) bool { return results[i].Score > results[j].Score })
	if len(results) > topK {
		results = results[:topK]
	}
	return results, nil
}

func meaningfulQueryTokens(query string) []string {
	stopwords := map[string]struct{}{
		"что": {}, "такое": {}, "это": {}, "как": {}, "какие": {}, "какой": {},
		"где": {}, "когда": {}, "почему": {}, "зачем": {}, "ли": {}, "и": {},
		"в": {}, "во": {}, "на": {}, "по": {}, "для": {}, "из": {}, "с": {},
	}
	tokens := tokenize(query)
	filtered := make([]string, 0, len(tokens))
	for _, token := range tokens {
		if _, skip := stopwords[token]; !skip {
			filtered = append(filtered, token)
		}
	}
	if len(filtered) == 0 {
		return tokens
	}
	return filtered
}

func cosineSimilarity(a, b []float32) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	var dot, normA, normB float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}
