package fixture

import (
	"strings"
	"testing"
)

func TestWhisperSmallTranscriptIsIncludedAsDraftMaterialContent(t *testing.T) {
	const materialID = "UNICRAFT-949CA1B5-48ED-4AB6-BF09-41BDAEC08284"
	for _, material := range DefaultLearningMaterials() {
		if material.ID != materialID {
			continue
		}
		content := strings.Join(material.Content, " ")
		if strings.Contains(content, "Карточка и порядок материала синхронизированы") {
			t.Fatal("transcribed material still contains the metadata placeholder")
		}
		if !strings.Contains(content, "Unicraft") || len([]rune(content)) < 3500 {
			t.Fatalf("transcript content is missing or unexpectedly short: %d runes", len([]rune(content)))
		}
		if material.ReviewStatus != "draft" {
			t.Fatalf("machine transcript must remain draft until editorial review, got %q", material.ReviewStatus)
		}
		return
	}
	t.Fatalf("material %s not found", materialID)
}
