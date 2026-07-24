package fixture

import (
	"testing"
	"time"
)

func TestSkillStoreCRUDSeedKitsAndAudit(t *testing.T) {
	tasks, err := NewPracticalTaskStore([]byte(`[
	  {"id":"PT-1","employee":{"id":"EMP-1"},"attemptNumber":1,"status":"closed","version":1}
	]`))
	if err != nil {
		t.Fatal(err)
	}
	store := NewSkillStore(nil, tasks)
	skills, _ := store.ListSkills(false)
	kits, _ := store.ListSkillKits()
	if len(skills) != 10 || len(kits) != 5 {
		t.Fatalf("seed skills=%d kits=%d", len(skills), len(kits))
	}
	actor := ReviewActor{ID: "HR-01", Role: "hr", DisplayName: "HR-01"}
	now := time.Date(2026, 7, 24, 16, 0, 0, 0, time.UTC)
	created, err := store.CreateSkill(SkillCreateInput{
		ID: "SKILL-TEST", Code: "TEST_SKILL", Title: "Тестовый навык", Description: "Навык для проверки CRUD.",
		Category: "quality", Level: "basic", Criteria: []string{"Критерий выполнен"},
		EvidenceTypes: []string{"checklist"}, Position: 20, Reason: "Согласованное добавление навыка",
	}, actor, now)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	updated, err := store.UpdateSkill(created.EntityID, SkillUpdateInput{
		Title: "Тестовый навык качества", Description: "Навык для проверки CRUD и аудита.",
		Category: "quality", Level: "intermediate", Criteria: []string{"Критерий выполнен", "Результат проверен"},
		EvidenceTypes: []string{"checklist", "practical_review"}, Position: 20, Status: SkillCatalogActive,
		Reason: "Уточнение критериев навыка", ExpectedVersion: created.Version,
	}, actor, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	archived, err := store.ArchiveSkill(created.EntityID, SkillArchiveInput{
		Reason: "Навык заменён утверждённой версией", ExpectedVersion: updated.Version,
	}, actor, now.Add(2*time.Minute))
	if err != nil {
		t.Fatalf("archive: %v", err)
	}
	if !archived.Archived || archived.Version != 3 {
		t.Fatalf("archived: %+v", archived)
	}
	events, _ := tasks.ListAuditEvents(AuditEventFilter{EntityType: "skill"})
	if len(events) != 3 {
		t.Fatalf("audit events=%d", len(events))
	}
}

func TestSkillStoreProtectsKitSkillAndRequiresHR(t *testing.T) {
	store := NewSkillStore(nil, nil)
	_, err := store.ArchiveSkill("SKILL-SURFACE-PREP", SkillArchiveInput{
		Reason: "Попытка архивировать связанный навык", ExpectedVersion: 1,
	}, ReviewActor{ID: "HR-01", Role: "hr"}, time.Now())
	if practiceErrorCode(err) != "skill_in_use" {
		t.Fatalf("usage error=%v", err)
	}
	_, err = store.CreateSkill(SkillCreateInput{
		ID: "SKILL-X", Code: "X", Title: "Навык X", Category: "quality", Level: "basic",
		Criteria: []string{"Критерий"}, EvidenceTypes: []string{"checklist"}, Position: 20,
		Reason: "Достаточное основание",
	}, ReviewActor{ID: "MASTER-01", Role: "master"}, time.Now())
	if practiceErrorCode(err) != "forbidden" {
		t.Fatalf("role error=%v", err)
	}
}
