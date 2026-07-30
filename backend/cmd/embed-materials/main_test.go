package main

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/wearminsk-collab/wrapper/backend/internal/rag"
)

type testEmbeddingProvider struct{}

func (testEmbeddingProvider) Embed(context.Context, []string) ([][]float32, error) {
	return nil, nil
}
func (testEmbeddingProvider) EmbedQuery(context.Context, string) ([]float32, error) {
	return nil, nil
}
func (testEmbeddingProvider) Dimensions() int { return 2 }
func (testEmbeddingProvider) Name() string    { return "test:stable" }

func TestReuseUnchangedVectorsRequiresMatchingIDTextAndDimensions(t *testing.T) {
	provider := testEmbeddingProvider{}
	path := filepath.Join(t.TempDir(), "materials.json")
	existing := []rag.EmbeddedChunk{
		{Chunk: rag.Chunk{ID: "MAT-1-1", MaterialID: "MAT-1", Text: "unchanged"}, Vector: []float32{1, 2}},
		{Chunk: rag.Chunk{ID: "MAT-2-1", MaterialID: "MAT-2", Text: "bad vector"}, Vector: []float32{1}},
	}
	if err := rag.SaveEmbeddings(path, provider, existing, "2026-07-30T00:00:00Z"); err != nil {
		t.Fatal(err)
	}

	reused, pending, err := reuseUnchangedVectors(path, provider, []rag.Chunk{
		{ID: "MAT-1-1", MaterialID: "MAT-1", Text: "unchanged"},
		{ID: "MAT-1-2", MaterialID: "MAT-1", Text: "new"},
		{ID: "MAT-2-1", MaterialID: "MAT-2", Text: "bad vector"},
		{ID: "MAT-3-1", MaterialID: "MAT-3", Text: "unchanged"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(reused) != 1 || reused[0].ID != "MAT-1-1" {
		t.Fatalf("reused = %#v, want only MAT-1-1", reused)
	}
	if len(pending) != 3 {
		t.Fatalf("pending count = %d, want 3", len(pending))
	}
}
