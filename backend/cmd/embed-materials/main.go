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
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
	"github.com/wearminsk-collab/wrapper/backend/internal/rag"
)

func main() {
	outputPath := flag.String("out", "../data/embeddings/materials.json", "output path for the embeddings file")
	batchSize := flag.Int("batch", 32, "chunks embedded per API call")
	flag.Parse()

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
	ctx := context.Background()
	for start := 0; start < len(chunks); start += *batchSize {
		end := min(start+*batchSize, len(chunks))
		batch := chunks[start:end]
		texts := make([]string, len(batch))
		for i, chunk := range batch {
			texts[i] = chunk.Text
		}
		vectors, err := provider.Embed(ctx, texts)
		if err != nil {
			log.Fatalf("embed batch %d-%d: %v", start, end, err)
		}
		for i, chunk := range batch {
			embedded = append(embedded, rag.EmbeddedChunk{Chunk: chunk, Vector: vectors[i]})
		}
		fmt.Printf("  embedded %d/%d\n", end, len(chunks))
	}

	if err := os.MkdirAll(filepath.Dir(*outputPath), 0o755); err != nil {
		log.Fatalf("create output directory: %v", err)
	}
	if err := rag.SaveEmbeddings(*outputPath, provider, embedded, time.Now().UTC().Format(time.RFC3339)); err != nil {
		log.Fatalf("save embeddings: %v", err)
	}
	fmt.Printf("Saved %s\n", *outputPath)
}
