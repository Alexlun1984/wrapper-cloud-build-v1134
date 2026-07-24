package fixture

import (
	"testing"
	"time"
)

func TestStageStoreCRUDAndAudit(t *testing.T) {
	employees, err := NewEmployeeStore([]byte(`[
	  {"id":"EMP-1","displayName":"Сотрудник-01","stage":{"title":"Организационный онбординг"}}
	]`))
	if err != nil {
		t.Fatal(err)
	}
	tasks, err := NewPracticalTaskStore([]byte(`[
	  {"id":"PT-1","employee":{"id":"EMP-1"},"attemptNumber":1,"status":"closed","version":1}
	]`))
	if err != nil {
		t.Fatal(err)
	}
	store := NewStageStore(employees, tasks)
	actor := ReviewActor{ID: "HR-01", Role: "hr", DisplayName: "HR-01"}
	now := time.Date(2026, 7, 24, 12, 0, 0, 0, time.UTC)

	created, err := store.CreateStage(StageCreateInput{
		ID: "STAGE-PRO", Code: "PRO", Title: "Профессиональный уровень",
		Description: "Сложные элементы.", Position: 6, DurationDays: 45,
		Reason: "Добавление согласованного этапа",
	}, actor, now)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.Version != 1 {
		t.Fatalf("created: %+v", created)
	}
	updated, err := store.UpdateStage(created.EntityID, StageUpdateInput{
		Title: "Профессиональный уровень оклейщика", Description: "Сложные элементы и самостоятельная работа.",
		Position: 6, DurationDays: 60, Status: StageCatalogActive,
		Reason: "Уточнение содержания этапа", ExpectedVersion: 1,
	}, actor, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	archived, err := store.ArchiveStage(created.EntityID, StageArchiveInput{
		Reason: "Этап заменён новой программой", ExpectedVersion: updated.Version,
	}, actor, now.Add(2*time.Minute))
	if err != nil {
		t.Fatalf("archive: %v", err)
	}
	if !archived.Archived || archived.Version != 3 {
		t.Fatalf("archived: %+v", archived)
	}
	items, _ := store.ListStages(false)
	if len(items) != 5 {
		t.Fatalf("active list len=%d", len(items))
	}
	all, _ := store.ListStages(true)
	if len(all) != 6 {
		t.Fatalf("all list len=%d", len(all))
	}
	events, _ := tasks.ListAuditEvents(AuditEventFilter{EntityType: "development_stage"})
	if len(events) != 3 {
		t.Fatalf("audit events=%d", len(events))
	}
}

func TestStageStoreProtectsUsedStageAndRequiresHR(t *testing.T) {
	employees, _ := NewEmployeeStore([]byte(`[
	  {"id":"EMP-1","displayName":"Сотрудник-01","stage":{"title":"Организационный онбординг"}}
	]`))
	tasks, _ := NewPracticalTaskStore([]byte(`[
	  {"id":"PT-1","employee":{"id":"EMP-1"},"attemptNumber":1,"status":"closed","version":1}
	]`))
	store := NewStageStore(employees, tasks)
	if _, err := store.ArchiveStage("STAGE-ONBOARDING", StageArchiveInput{
		Reason: "Попытка удалить используемый этап", ExpectedVersion: 1,
	}, ReviewActor{ID: "HR-01", Role: "hr"}, time.Now()); practiceErrorCode(err) != "stage_in_use" {
		t.Fatalf("usage error=%v", err)
	}
	if _, err := store.CreateStage(StageCreateInput{
		ID: "STAGE-X", Code: "X", Title: "Этап X", Position: 6, DurationDays: 10, Reason: "Достаточное основание",
	}, ReviewActor{ID: "MASTER-01", Role: "master"}, time.Now()); practiceErrorCode(err) != "forbidden" {
		t.Fatalf("role error=%v", err)
	}
}
