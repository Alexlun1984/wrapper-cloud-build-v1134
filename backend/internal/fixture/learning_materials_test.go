package fixture

import "testing"

func TestLearningMaterialStoreSeedsListFiltersAndDetail(t *testing.T) {
	store := NewLearningMaterialStore()
	items, err := store.ListLearningMaterials(LearningMaterialFilter{})
	if err != nil {
		t.Fatalf("list learning materials: %v", err)
	}
	if len(items) != 18 {
		t.Fatalf("material count = %d, want 18", len(items))
	}
	filtered, err := store.ListLearningMaterials(LearningMaterialFilter{
		CourseID: "COURSE-SAFETY", Query: "алгоритм",
	})
	if err != nil {
		t.Fatalf("filter learning materials: %v", err)
	}
	if len(filtered) != 1 || filtered[0].ID != "COURSE-SAFETY-MAT-02" {
		t.Fatalf("unexpected filtered materials: %+v", filtered)
	}
	item, ok, err := store.GetLearningMaterial("COURSE-SAFETY-MAT-02")
	if err != nil || !ok {
		t.Fatalf("get learning material: ok=%v err=%v", ok, err)
	}
	if item.SourceMaterialKey != "04-safety:002" || len(item.Content) == 0 || item.ReviewStatus != "reviewed" {
		t.Fatalf("unexpected learning material: %+v", item)
	}
}
