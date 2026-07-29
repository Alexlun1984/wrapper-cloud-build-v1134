package rag

import (
	"strconv"
	"strings"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

// Chunk is one retrievable unit of learning content, keyed back to its
// source material so a search result can be cited and linked to.
type Chunk struct {
	ID          string `json:"id"`
	MaterialID  string `json:"materialId"`
	CourseTitle string `json:"courseTitle"`
	Title       string `json:"title"`
	Position    int    `json:"position"`
	Text        string `json:"text"`
}

// minChunkRunes: paragraphs shorter than this are merged with the next one so
// a lone bullet ("Наденьте перчатки.") still carries enough context to embed
// meaningfully instead of matching on isolated fragments.
const minChunkRunes = 80

// ChunksFromMaterials splits each material's content paragraphs into
// retrievable chunks, one material.Content[]string entry at a time.
func ChunksFromMaterials(materials []fixture.LearningMaterial) []Chunk {
	chunks := make([]Chunk, 0, len(materials)*3)
	for _, material := range materials {
		var buffer strings.Builder
		position := 0
		flush := func() {
			text := strings.TrimSpace(buffer.String())
			buffer.Reset()
			if text == "" {
				return
			}
			position++
			chunks = append(chunks, Chunk{
				ID:          material.ID + "-" + strconv.Itoa(position),
				MaterialID:  material.ID,
				CourseTitle: material.CourseTitle,
				Title:       material.Title,
				Position:    position,
				Text:        text,
			})
		}
		for _, paragraph := range material.Content {
			if buffer.Len() > 0 {
				buffer.WriteByte(' ')
			}
			buffer.WriteString(strings.TrimSpace(paragraph))
			if len([]rune(buffer.String())) >= minChunkRunes {
				flush()
			}
		}
		flush()
		if len(material.Content) == 0 && strings.TrimSpace(material.Summary) != "" {
			buffer.WriteString(material.Summary)
			flush()
		}
	}
	return chunks
}
