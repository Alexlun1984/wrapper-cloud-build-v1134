package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
	"github.com/wearminsk-collab/wrapper/backend/internal/rag"
)

const placeholderMarker = "Карточка и порядок материала синхронизированы"

type auditReport struct {
	Materials            int            `json:"materials"`
	Chunks               int            `json:"chunks"`
	PlaceholderMaterials int            `json:"placeholderMaterials"`
	PlaceholderChunks    int            `json:"placeholderChunks"`
	RealTextMaterials    int            `json:"realTextMaterials"`
	RealTextChunks       int            `json:"realTextChunks"`
	PlaceholdersByCourse map[string]int `json:"placeholdersByCourse"`
}

func main() {
	materials := fixture.DefaultLearningMaterials()
	chunks := rag.ChunksFromMaterials(materials)
	report := auditReport{
		Materials:            len(materials),
		Chunks:               len(chunks),
		PlaceholdersByCourse: make(map[string]int),
	}
	placeholderIDs := make(map[string]bool)
	for _, material := range materials {
		placeholder := len(material.Content) > 0 && strings.Contains(material.Content[0], placeholderMarker)
		if placeholder {
			report.PlaceholderMaterials++
			report.PlaceholdersByCourse[material.CourseTitle]++
			placeholderIDs[material.ID] = true
		} else {
			report.RealTextMaterials++
		}
	}
	for _, chunk := range chunks {
		if placeholderIDs[chunk.MaterialID] {
			report.PlaceholderChunks++
		} else {
			report.RealTextChunks++
		}
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(report); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
