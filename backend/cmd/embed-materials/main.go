// Command embed-materials is the offline half of the RAG pipeline: it reads
// the learning material catalog, chunks it, embeds every chunk, and writes
// the result to a JSON file the backend loads at startup for search.
//
// Run it once, and again whenever the material catalog changes:
//
//	cd backend && go run ./cmd/embed-materials
//
// Set VOYAGE_API_KEY to embed with Voyage AI (Anthropic's recommended
// embedding partner); without it, a deterministic local fallback runs so the
// pipeline works end-to-end with no external key while you wire things up.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
	"github.com/wearminsk-collab/wrapper/backend/internal/rag"
)

const (
	minRequestInterval = 21 * time.Second
	targetTokensPerMin = 8000
	minRuneBudget      = 800
	maxRuneBudget      = 8000
	// rateLimitPause clears a rolling one-minute window after an unexpected
	// 429. Shorter retries can keep consuming every newly available slot.
	rateLimitPause = 65 * time.Second
)

func main() {
	outputPath := flag.String("out", "../data/embeddings/materials.json", "output path for the embeddings file")
	batchSize := flag.Int("batch", 16, "maximum chunks embedded per API call")
	batchRunes := flag.Int("batch-runes", 2000, "initial maximum Unicode characters embedded per API call")
	reuseExisting := flag.Bool("reuse-existing", true, "reuse vectors whose chunk id and text are unchanged")
	flag.Parse()
	if *batchSize < 1 || *batchRunes < 1 {
		log.Fatal("batch and batch-runes must be positive")
	}

	materials, err := fixture.NewLearningMaterialStore().ListLearningMaterials(fixture.LearningMaterialFilter{})
	if err != nil {
		log.Fatalf("list learning materials: %v", err)
	}
	chunks := rag.ChunksFromMaterials(materials)
	if len(chunks) == 0 {
		log.Fatal("no chunks produced from learning materials")
	}

	provider := rag.NewProviderFromEnv()
	fmt.Printf("Embedding %d chunks from %d materials with provider %q (%d dims)\n", len(chunks), len(materials), provider.Name(), provider.Dimensions())

	embedded := make([]rag.EmbeddedChunk, 0, len(chunks))
	if *reuseExisting {
		reused, pending, err := reuseUnchangedVectors(*outputPath, provider, chunks)
		if err != nil {
			fmt.Printf("  existing index not reused: %v\n", err)
		} else {
			embedded = append(embedded, reused...)
			chunks = pending
			fmt.Printf("  reused %d unchanged chunks; %d chunks require embedding\n", len(reused), len(pending))
		}
	}
	if len(chunks) == 0 {
		if err := rag.SaveEmbeddings(*outputPath, provider, embedded, time.Now().UTC().Format(time.RFC3339)); err != nil {
			log.Fatalf("save embeddings: %v", err)
		}
		fmt.Printf("Saved %s\n", *outputPath)
		return
	}
	ctx := context.Background()
	runeBudget := *batchRunes
	for start := 0; start < len(chunks); {
		end := start
		runes := 0
		for end < len(chunks) && end-start < *batchSize {
			nextRunes := utf8.RuneCountInString(chunks[end].Text)
			if end > start && runes+nextRunes > runeBudget {
				break
			}
			runes += nextRunes
			end++
		}
		var vectors [][]float32
		for attempt := 1; ; attempt++ {
			batch := chunks[start:end]
			texts := make([]string, len(batch))
			runes = 0
			for i, chunk := range batch {
				texts[i] = chunk.Text
				runes += utf8.RuneCountInString(chunk.Text)
			}
			vectors, err = provider.Embed(ctx, texts)
			if err == nil {
				break
			}
			if !errors.Is(err, rag.ErrRateLimited) || attempt >= 10 {
				log.Fatalf("embed batch %d-%d: %v", start, end, err)
			}
			if end-start > 1 {
				end = start + max(1, (end-start)/2)
				runeBudget = min(runeBudget, runes)
			}
			fmt.Printf("  rate limited: %v; waiting %s before retrying batch %d-%d (attempt %d)\n", err, rateLimitPause, start, end, attempt)
			time.Sleep(rateLimitPause)
		}
		batch := chunks[start:end]
		for i, chunk := range batch {
			embedded = append(embedded, rag.EmbeddedChunk{Chunk: chunk, Vector: vectors[i]})
		}
		usageTokens := 0
		if usageProvider, ok := provider.(interface{ LastUsageTokens() int }); ok {
			usageTokens = usageProvider.LastUsageTokens()
		}
		fmt.Printf("  embedded %d/%d (%d runes, %d tokens)\n", end, len(chunks), runes, usageTokens)
		if end < len(chunks) && strings.HasPrefix(provider.Name(), "voyage:") {
			wait := minRequestInterval
			if usageTokens > 0 {
				tokenWait := time.Duration(math.Ceil(float64(usageTokens)*60/targetTokensPerMin)) * time.Second
				if tokenWait > wait {
					wait = tokenWait
				}
				suggestedBudget := int(float64(runes) * targetTokensPerMin / float64(usageTokens))
				runeBudget = max(minRuneBudget, min(maxRuneBudget, suggestedBudget))
			}
			time.Sleep(wait)
		}
		start = end
	}

	if err := os.MkdirAll(filepath.Dir(*outputPath), 0o755); err != nil {
		log.Fatalf("create output directory: %v", err)
	}
	if err := rag.SaveEmbeddings(*outputPath, provider, embedded, time.Now().UTC().Format(time.RFC3339)); err != nil {
		log.Fatalf("save embeddings: %v", err)
	}
	fmt.Printf("Saved %s\n", *outputPath)
}

func reuseUnchangedVectors(path string, provider rag.EmbeddingProvider, chunks []rag.Chunk) ([]rag.EmbeddedChunk, []rag.Chunk, error) {
	payload, err := os.ReadFile(path)
	if err != nil {
		return nil, chunks, err
	}
	var existing struct {
		Provider   string              `json:"provider"`
		Dimensions int                 `json:"dimensions"`
		Chunks     []rag.EmbeddedChunk `json:"chunks"`
	}
	if err := json.Unmarshal(payload, &existing); err != nil {
		return nil, chunks, err
	}
	if existing.Provider != provider.Name() || existing.Dimensions != provider.Dimensions() {
		return nil, chunks, fmt.Errorf("provider or dimensions changed")
	}
	vectorByChunk := make(map[string][]float32, len(existing.Chunks))
	for _, item := range existing.Chunks {
		if len(item.Vector) == provider.Dimensions() {
			vectorByChunk[item.ID+"\x00"+item.Text] = item.Vector
		}
	}
	reused := make([]rag.EmbeddedChunk, 0, len(chunks))
	pending := make([]rag.Chunk, 0)
	for _, chunk := range chunks {
		if vector, ok := vectorByChunk[chunk.ID+"\x00"+chunk.Text]; ok {
			reused = append(reused, rag.EmbeddedChunk{Chunk: chunk, Vector: vector})
		} else {
			pending = append(pending, chunk)
		}
	}
	return reused, pending, nil
}
