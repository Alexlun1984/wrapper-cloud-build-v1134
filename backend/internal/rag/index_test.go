package rag

import (
	"context"
	"testing"
)

func TestSearchPrioritizesExactDomainTerm(t *testing.T) {
	provider := &LocalHashProvider{dimensions: 256}
	chunks := []EmbeddedChunk{
		{
			Chunk:  Chunk{ID: "generic", MaterialID: "GENERIC", Title: "Общие сведения", Text: "Что такое подготовка автомобиля и как её выполнять."},
			Vector: hashEmbed("Что такое подготовка автомобиля и как её выполнять.", 256),
		},
		{
			Chunk:  Chunk{ID: "glossary", MaterialID: "WRAP-GLOSSARY-01", Title: "Словарь оклейщика", Text: "Пролежни — вдавленная зона от длительного давления."},
			Vector: hashEmbed("Пролежни — вдавленная зона от длительного давления.", 256),
		},
	}

	results, err := NewIndex(provider, chunks).Search(context.Background(), "Что такое пролежни?", 2)
	if err != nil {
		t.Fatalf("Search returned error: %v", err)
	}
	if len(results) == 0 || results[0].MaterialID != "WRAP-GLOSSARY-01" {
		t.Fatalf("top result = %#v, want WRAP-GLOSSARY-01", results)
	}
}
