package fixture

import (
	"testing"
	"time"
)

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

func TestLearningMaterialStoreHRCRUDAndAudit(t *testing.T) {
	audit, err := NewPracticalTaskStore([]byte(`[
	  {"id":"PT-1","employee":{"id":"EMP-1"},"attemptNumber":1,"status":"closed","version":1}
	]`))
	if err != nil {
		t.Fatal(err)
	}
	store := NewLearningMaterialStoreWithAudit(audit)
	actor := ReviewActor{ID: "HR-01", Role: "hr", DisplayName: "HR"}
	now := time.Date(2026, 7, 24, 12, 0, 0, 0, time.UTC)
	create := LearningMaterialCreateInput{
		ID: "COURSE-ORG-MAT-99", Slug: "work-organization-99", CourseID: "COURSE-ORG",
		CourseSlug: "work-organization", CourseTitle: "Организация работы", Category: "Рабочие процессы",
		Title: "Новый материал", Summary: "Краткое описание", MaterialType: "checklist", Required: true,
		Position: 99, EstimatedMinutes: 10, Tags: []string{"процесс"}, Content: []string{"Первый пункт"},
		SourceMaterialKey: "02-work-organization:099", SourceVersion: "test-v1", ReviewStatus: "draft",
		Reason: "Добавление подтверждённого материала",
	}
	created, err := store.CreateLearningMaterial(create, actor, now)
	if err != nil || created.Version != 1 {
		t.Fatalf("create: result=%+v err=%v", created, err)
	}
	item, _, _ := store.GetLearningMaterial(created.EntityID)
	update := LearningMaterialUpdateInput{
		Slug: item.Slug, CourseID: item.CourseID, CourseSlug: item.CourseSlug, CourseTitle: item.CourseTitle,
		Category: item.Category, Title: "Обновлённый материал", Summary: item.Summary, MaterialType: item.MaterialType,
		Required: item.Required, Position: item.Position, EstimatedMinutes: item.EstimatedMinutes, Tags: item.Tags,
		Content: item.Content, SourceMaterialKey: item.SourceMaterialKey, SourceVersion: item.SourceVersion,
		ReviewStatus: "reviewed", Reason: "Материал проверен владельцем", ExpectedVersion: item.Version,
	}
	updated, err := store.UpdateLearningMaterial(item.ID, update, actor, now.Add(time.Minute))
	if err != nil || updated.Version != 2 {
		t.Fatalf("update: result=%+v err=%v", updated, err)
	}
	archived, err := store.ArchiveLearningMaterial(item.ID, LearningMaterialArchiveInput{
		Reason: "Материал заменён новой редакцией", ExpectedVersion: updated.Version,
	}, actor, now.Add(2*time.Minute))
	if err != nil || !archived.Archived {
		t.Fatalf("archive: result=%+v err=%v", archived, err)
	}
	visible, _ := store.ListLearningMaterials(LearningMaterialFilter{})
	for _, current := range visible {
		if current.ID == item.ID {
			t.Fatal("archived material is visible by default")
		}
	}
	events, err := audit.ListAuditEvents(AuditEventFilter{EntityType: "learning_material"})
	if err != nil || len(events) != 3 {
		t.Fatalf("audit events=%d err=%v", len(events), err)
	}
}

func TestLearningMaterialStoreRejectsNonHRAndStaleVersion(t *testing.T) {
	store := NewLearningMaterialStore()
	item, _, _ := store.GetLearningMaterial("COURSE-ORG-MAT-01")
	input := LearningMaterialUpdateInput{
		Slug: item.Slug, CourseID: item.CourseID, CourseSlug: item.CourseSlug, CourseTitle: item.CourseTitle,
		Category: item.Category, Title: item.Title + " 2", Summary: item.Summary, MaterialType: item.MaterialType,
		Required: item.Required, Position: item.Position, EstimatedMinutes: item.EstimatedMinutes, Tags: item.Tags,
		Content: item.Content, SourceMaterialKey: item.SourceMaterialKey, SourceVersion: item.SourceVersion,
		ReviewStatus: item.ReviewStatus, Reason: "Корректировка текста материала", ExpectedVersion: 99,
	}
	_, err := store.UpdateLearningMaterial(item.ID, input, ReviewActor{ID: "MASTER-01", Role: "master"}, time.Now())
	if practiceErrorCode(err) != "forbidden" {
		t.Fatalf("non-HR error=%v", err)
	}
	_, err = store.UpdateLearningMaterial(item.ID, input, ReviewActor{ID: "HR-01", Role: "hr"}, time.Now())
	if practiceErrorCode(err) != "version_conflict" {
		t.Fatalf("stale error=%v", err)
	}
}
