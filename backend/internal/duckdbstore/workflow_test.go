package duckdbstore

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

const (
	employeeFixtures = "../../../data/fixtures/employees.json"
	taskFixtures     = "../../../data/fixtures/practical-tasks.json"
)

func TestReviewPersistsWithTransactionalAudit(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "wrapper.duckdb")
	store := openSeededStore(t, databasePath)
	result, err := store.SubmitReview("PT-2026-019", acceptedReview(1), testMaster(), time.Date(2026, 7, 22, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("submit review: %v", err)
	}
	if result.Version != 2 || result.EffectiveDecision != fixture.PracticeDecisionAccepted || result.EffectiveScore != 9 {
		t.Fatalf("unexpected result: %+v", result)
	}
	if got := scalarCount(t, store, "SELECT COUNT(*) FROM audit_events WHERE operation_id = ?", result.OperationID); got != 2 {
		t.Fatalf("audit event count = %d, want 2", got)
	}
	if got := scalarCount(t, store, "SELECT COUNT(*) FROM operations WHERE operation_id = ? AND status = 'completed'", result.OperationID); got != 1 {
		t.Fatalf("completed operation count = %d, want 1", got)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}

	reopened, err := Open(context.Background(), Options{DatabasePath: databasePath, TenantID: "TENANT-TEST"})
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	defer reopened.Close()
	payload, ok, err := reopened.GetPracticalTask("PT-2026-019")
	if err != nil || !ok {
		t.Fatalf("get persisted task: ok=%v err=%v", ok, err)
	}
	var persisted struct {
		Status  string `json:"status"`
		Version int    `json:"version"`
	}
	if err := json.Unmarshal(payload, &persisted); err != nil {
		t.Fatalf("decode persisted task: %v", err)
	}
	if persisted.Status != "closed" || persisted.Version != 2 {
		t.Fatalf("persisted task = %+v", persisted)
	}

	_, err = reopened.SubmitReview("PT-2026-019", acceptedReview(1), testMaster(), time.Date(2026, 7, 22, 12, 1, 0, 0, time.UTC))
	var domainError *fixture.PracticeError
	if !errors.As(err, &domainError) || domainError.Code != "version_conflict" {
		t.Fatalf("stale write error = %v, want version_conflict", err)
	}
	if got := scalarCount(t, reopened, "SELECT COUNT(*) FROM audit_events"); got != 2 {
		t.Fatalf("stale write changed audit event count to %d", got)
	}
}

func TestFailedEmployeeProjectionRollsBackTaskAndAudit(t *testing.T) {
	store := openSeededStore(t, filepath.Join(t.TempDir(), "rollback.duckdb"))
	defer store.Close()
	before, ok, err := store.GetPracticalTask("PT-2026-019")
	if err != nil || !ok {
		t.Fatalf("get task before operation: ok=%v err=%v", ok, err)
	}
	if _, err := store.db.Exec("DELETE FROM employees WHERE tenant_id = ? AND id = ?", store.tenantID, "EMP-TEST-009"); err != nil {
		t.Fatalf("delete employee fixture: %v", err)
	}
	if _, err := store.SubmitReview("PT-2026-019", acceptedReview(1), testMaster(), time.Now().UTC()); err == nil {
		t.Fatal("submit review must fail when employee projection is missing")
	}
	after, ok, err := store.GetPracticalTask("PT-2026-019")
	if err != nil || !ok {
		t.Fatalf("get task after rollback: ok=%v err=%v", ok, err)
	}
	if string(after) != string(before) {
		t.Fatalf("task changed despite rollback\nbefore=%s\nafter=%s", before, after)
	}
	if got := scalarCount(t, store, "SELECT COUNT(*) FROM audit_events"); got != 0 {
		t.Fatalf("audit event count after rollback = %d, want 0", got)
	}
	if got := scalarCount(t, store, "SELECT COUNT(*) FROM operations"); got != 0 {
		t.Fatalf("operation count after rollback = %d, want 0", got)
	}
}

func TestAttestationAndCoefficientPersistWithTransactionalAudit(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "employee-workflow.duckdb")
	store := openSeededStore(t, databasePath)
	now := time.Date(2026, 7, 22, 20, 0, 0, 0, time.UTC)
	attestation, err := store.RecordAttestation("EMP-TEST-008", fixture.AttestationInput{
		Status: fixture.AttestationStatusPassed, Score: 89, Comment: "Аттестация успешно пройдена.", ExpectedVersion: 1,
	}, testMaster(), now)
	if err != nil {
		t.Fatalf("record attestation: %v", err)
	}
	coefficient, err := store.ChangeCoefficient("EMP-TEST-008", fixture.CoefficientChangeInput{
		Value: 1.25, Reason: "Аттестация успешно пройдена", ExpectedVersion: 1,
	}, fixture.ReviewActor{ID: "HR-01", Role: "hr", DisplayName: "HR-01"}, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("change coefficient: %v", err)
	}
	for _, operationID := range []string{attestation.OperationID, coefficient.OperationID} {
		if got := scalarCount(t, store, "SELECT COUNT(*) FROM operations WHERE operation_id = ? AND status = 'completed'", operationID); got != 1 {
			t.Fatalf("completed operation %s count = %d", operationID, got)
		}
		if got := scalarCount(t, store, "SELECT COUNT(*) FROM audit_events WHERE operation_id = ?", operationID); got != 1 {
			t.Fatalf("audit event %s count = %d", operationID, got)
		}
	}
	if err := store.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}

	reopened, err := Open(context.Background(), Options{DatabasePath: databasePath, TenantID: "TENANT-TEST"})
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	defer reopened.Close()
	payload, ok, err := reopened.GetEmployee("EMP-TEST-008")
	if err != nil || !ok {
		t.Fatalf("get persisted employee: ok=%v err=%v", ok, err)
	}
	var persisted struct {
		Coefficient struct {
			Current                  float64 `json:"current"`
			Version                  int     `json:"version"`
			EligibleAfterAttestation bool    `json:"eligibleAfterAttestation"`
			Attestation              struct {
				Status  string `json:"status"`
				Version int    `json:"version"`
			} `json:"attestation"`
		} `json:"coefficient"`
	}
	if err := json.Unmarshal(payload, &persisted); err != nil {
		t.Fatalf("decode employee: %v", err)
	}
	if persisted.Coefficient.Current != 1.25 || persisted.Coefficient.Version != 2 || persisted.Coefficient.EligibleAfterAttestation {
		t.Fatalf("unexpected persisted coefficient: %+v", persisted.Coefficient)
	}
	if persisted.Coefficient.Attestation.Status != fixture.AttestationStatusPassed || persisted.Coefficient.Attestation.Version != 2 {
		t.Fatalf("unexpected persisted attestation: %+v", persisted.Coefficient.Attestation)
	}

	_, err = reopened.ChangeCoefficient("EMP-TEST-008", fixture.CoefficientChangeInput{
		Value: 1.3, Reason: "Повторная устаревшая запись", ExpectedVersion: 1,
	}, fixture.ReviewActor{ID: "HR-01", Role: "hr"}, now.Add(2*time.Minute))
	var domainError *fixture.PracticeError
	if !errors.As(err, &domainError) || domainError.Code != "version_conflict" {
		t.Fatalf("stale coefficient error = %v", err)
	}
	if got := scalarCount(t, reopened, "SELECT COUNT(*) FROM audit_events"); got != 2 {
		t.Fatalf("stale write changed audit event count to %d", got)
	}
}

func TestEmployeeOnboardingPersistsWithTransactionalAudit(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "employee-onboarding.duckdb")
	store := openSeededStore(t, databasePath)
	now := time.Date(2026, 7, 23, 15, 0, 0, 0, time.UTC)
	hr := fixture.ReviewActor{ID: "HR-01", Role: "hr", DisplayName: "HR-01"}
	created, err := store.CreateEmployee(fixture.CreateEmployeeInput{
		ID: "EMP-2026-011", DisplayName: "Сотрудник-11", BranchID: "MSQ-01",
		EmploymentStatus: "стажёр", JobTitle: "оклейщик", InitialCoefficient: 0,
	}, hr, now)
	if err != nil {
		t.Fatalf("create employee: %v", err)
	}
	assigned, err := store.AssignDevelopmentPlan(created.EntityID, fixture.AssignDevelopmentPlanInput{
		PlanID: "WRAPPER-BASE", PlanTitle: "Базовая программа", StageTitle: "Организационный онбординг",
		PlannedEndDate: "2026-07-22", Position: 1, Total: 5, ExpectedVersion: created.Version,
	}, hr, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("assign development plan: %v", err)
	}
	for _, operationID := range []string{created.OperationID, assigned.OperationID} {
		if got := scalarCount(t, store, "SELECT COUNT(*) FROM operations WHERE operation_id = ? AND status = 'completed'", operationID); got != 1 {
			t.Fatalf("completed operation %s count = %d", operationID, got)
		}
		if got := scalarCount(t, store, "SELECT COUNT(*) FROM audit_events WHERE operation_id = ?", operationID); got != 1 {
			t.Fatalf("audit event %s count = %d", operationID, got)
		}
	}
	if err := store.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}

	reopened, err := Open(context.Background(), Options{DatabasePath: databasePath, TenantID: "TENANT-TEST"})
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	defer reopened.Close()
	payload, ok, err := reopened.GetEmployee(created.EntityID)
	if err != nil || !ok {
		t.Fatalf("get employee: ok=%v err=%v", ok, err)
	}
	var persisted struct {
		Version int `json:"version"`
		Stage   struct {
			Status string `json:"status"`
		} `json:"stage"`
		Risk struct {
			Status string `json:"status"`
			Source string `json:"source"`
		} `json:"risk"`
	}
	if err := json.Unmarshal(payload, &persisted); err != nil {
		t.Fatalf("decode employee: %v", err)
	}
	if persisted.Version != 2 || persisted.Stage.Status != "overdue" || persisted.Risk.Status != "at_risk" || persisted.Risk.Source != "stage_overdue" {
		t.Fatalf("unexpected persisted employee: %+v", persisted)
	}

	_, err = reopened.AssignDevelopmentPlan(created.EntityID, fixture.AssignDevelopmentPlanInput{
		PlanID: "WRAPPER-BASE", PlanTitle: "Базовая программа", StageTitle: "Организационный онбординг",
		PlannedEndDate: "2026-08-23", Position: 1, Total: 5, ExpectedVersion: 1,
	}, hr, now.Add(2*time.Minute))
	var domainError *fixture.PracticeError
	if !errors.As(err, &domainError) || domainError.Code != "version_conflict" {
		t.Fatalf("stale assignment error = %v", err)
	}
	if got := scalarCount(t, reopened, "SELECT COUNT(*) FROM audit_events"); got != 2 {
		t.Fatalf("stale write changed audit event count to %d", got)
	}
}

func TestEmployeeProfilePersistsPIIAuditAndAccessPolicy(t *testing.T) {
	store := openSeededStore(t, filepath.Join(t.TempDir(), "employee-profile.duckdb"))
	defer store.Close()
	now := time.Date(2026, 7, 24, 14, 0, 0, 0, time.UTC)
	result, err := store.UpdateEmployeeProfile("EMP-TEST-002", fixture.EmployeeProfileUpdateInput{
		LastName: "Петров", FirstName: "Пётр", Patronymic: "Иванович",
		BranchID: "MSQ-02", EmploymentStatus: "suspended", JobTitle: "senior_wrapper",
		Reason: "Согласованное кадровое изменение", ExpectedVersion: 1,
	}, fixture.ReviewActor{ID: "HR-01", Role: "hr", DisplayName: "HR-01"}, now)
	if err != nil {
		t.Fatalf("update employee profile: %v", err)
	}
	if result.Version != 2 || !result.AccessBlocked {
		t.Fatalf("unexpected profile result: %+v", result)
	}
	if got := scalarCount(t, store, "SELECT COUNT(*) FROM audit_events WHERE operation_id = ?", result.OperationID); got != 1 {
		t.Fatalf("employee profile audit count=%d", got)
	}
	if got := scalarCount(t, store, "SELECT COUNT(*) FROM audit_pii_payloads WHERE event_id = ?", result.OperationID+"-employee"); got != 1 {
		t.Fatalf("employee profile PII audit count=%d", got)
	}
	payload, ok, err := store.GetEmployee("EMP-TEST-002")
	if err != nil || !ok {
		t.Fatalf("get employee: ok=%v err=%v", ok, err)
	}
	if !fixture.EmployeeAccessBlocked(payload) {
		t.Fatal("persisted employee access is not blocked")
	}
	events, err := store.ListAuditEvents(fixture.AuditEventFilter{Action: "employee_profile_updated"})
	if err != nil || len(events) != 1 || events[0].Metadata["piiChanges"] == nil {
		t.Fatalf("profile audit read: events=%#v err=%v", events, err)
	}
}

func TestDevelopmentStageCRUDPersistsAndProtectsUsage(t *testing.T) {
	store := openSeededStore(t, filepath.Join(t.TempDir(), "stages.duckdb"))
	defer store.Close()
	now := time.Date(2026, 7, 24, 15, 0, 0, 0, time.UTC)
	hr := fixture.ReviewActor{ID: "HR-01", Role: "hr", DisplayName: "HR-01"}
	created, err := store.CreateStage(fixture.StageCreateInput{
		ID: "STAGE-PRO", Code: "PRO", Title: "Профессиональный уровень",
		Description: "Сложные элементы.", Position: 6, DurationDays: 30,
		Reason: "Согласованное добавление этапа",
	}, hr, now)
	if err != nil {
		t.Fatalf("create stage: %v", err)
	}
	updated, err := store.UpdateStage(created.EntityID, fixture.StageUpdateInput{
		Title: "Профессиональный уровень оклейщика", Description: "Сложные элементы и самостоятельная работа.",
		Position: 6, DurationDays: 45, Status: fixture.StageCatalogActive,
		Reason: "Уточнение содержания этапа", ExpectedVersion: created.Version,
	}, hr, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("update stage: %v", err)
	}
	archived, err := store.ArchiveStage(created.EntityID, fixture.StageArchiveInput{
		Reason: "Этап заменён новой программой", ExpectedVersion: updated.Version,
	}, hr, now.Add(2*time.Minute))
	if err != nil {
		t.Fatalf("archive stage: %v", err)
	}
	if !archived.Archived || scalarCount(t, store, "SELECT COUNT(*) FROM audit_events WHERE entity_type = 'development_stage'") != 3 {
		t.Fatalf("unexpected archived result: %+v", archived)
	}
	_, err = store.ArchiveStage("STAGE-ONBOARDING", fixture.StageArchiveInput{
		Reason: "Попытка удалить используемый этап", ExpectedVersion: 1,
	}, hr, now.Add(3*time.Minute))
	var domainError *fixture.PracticeError
	if !errors.As(err, &domainError) || domainError.Code != "stage_in_use" {
		t.Fatalf("used stage error=%v", err)
	}
}

func TestSkillCRUDPersistsAndSeedsKits(t *testing.T) {
	store := openSeededStore(t, filepath.Join(t.TempDir(), "skills.duckdb"))
	defer store.Close()
	skills, err := store.ListSkills(false)
	if err != nil || len(skills) != 10 {
		t.Fatalf("seed skills=%d err=%v", len(skills), err)
	}
	kits, err := store.ListSkillKits()
	if err != nil || len(kits) != 5 {
		t.Fatalf("seed kits=%d err=%v", len(kits), err)
	}
	now := time.Date(2026, 7, 24, 16, 0, 0, 0, time.UTC)
	hr := fixture.ReviewActor{ID: "HR-01", Role: "hr", DisplayName: "HR-01"}
	created, err := store.CreateSkill(fixture.SkillCreateInput{
		ID: "SKILL-TEST", Code: "TEST_SKILL", Title: "Тестовый навык", Description: "Навык для проверки.",
		Category: "quality", Level: "basic", Criteria: []string{"Критерий выполнен"},
		EvidenceTypes: []string{"checklist"}, Position: 20, Reason: "Согласованное добавление навыка",
	}, hr, now)
	if err != nil {
		t.Fatalf("create skill: %v", err)
	}
	updated, err := store.UpdateSkill(created.EntityID, fixture.SkillUpdateInput{
		Title: "Тестовый навык качества", Description: "Навык для проверки CRUD.",
		Category: "quality", Level: "intermediate", Criteria: []string{"Критерий выполнен", "Результат проверен"},
		EvidenceTypes: []string{"checklist"}, Position: 20, Status: fixture.SkillCatalogActive,
		Reason: "Уточнение критериев навыка", ExpectedVersion: created.Version,
	}, hr, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("update skill: %v", err)
	}
	archived, err := store.ArchiveSkill(created.EntityID, fixture.SkillArchiveInput{
		Reason: "Навык заменён утверждённой версией", ExpectedVersion: updated.Version,
	}, hr, now.Add(2*time.Minute))
	if err != nil {
		t.Fatalf("archive skill: %v", err)
	}
	if !archived.Archived || scalarCount(t, store, "SELECT COUNT(*) FROM audit_events WHERE entity_type = 'skill'") != 3 {
		t.Fatalf("unexpected archived result: %+v", archived)
	}
	_, err = store.ArchiveSkill("SKILL-SURFACE-PREP", fixture.SkillArchiveInput{
		Reason: "Попытка архивировать связанный навык", ExpectedVersion: 1,
	}, hr, now.Add(3*time.Minute))
	var domainError *fixture.PracticeError
	if !errors.As(err, &domainError) || domainError.Code != "skill_in_use" {
		t.Fatalf("used skill error=%v", err)
	}
}

func TestEmployeeLearningProgressPersistsAcrossReopen(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "employee-learning.duckdb")
	store := openSeededStore(t, databasePath)
	progress, ok, err := store.EmployeeLearningProgress("EMP-TEST-002")
	if err != nil || !ok {
		store.Close()
		t.Fatalf("get seeded learning progress: ok=%v err=%v", ok, err)
	}
	if progress.SourceVersion != fixture.LearningSourceVersion || progress.Summary.AssignedCourses != 3 {
		store.Close()
		t.Fatalf("unexpected seeded learning progress: %+v", progress)
	}
	if got := scalarCount(t, store,
		"SELECT COUNT(*) FROM employee_learning_progress WHERE tenant_id = ?",
		"TENANT-TEST",
	); got != 10 {
		store.Close()
		t.Fatalf("learning progress rows=%d", got)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("close seeded store: %v", err)
	}

	reopened, err := Open(context.Background(), Options{
		DatabasePath: databasePath,
		TenantID:     "TENANT-TEST",
	})
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	defer reopened.Close()
	persisted, ok, err := reopened.EmployeeLearningProgress("EMP-TEST-002")
	if err != nil || !ok {
		t.Fatalf("get persisted learning progress: ok=%v err=%v", ok, err)
	}
	if persisted.Version != 1 || persisted.Summary.CompletedLessons != 6 {
		t.Fatalf("unexpected persisted learning progress: %+v", persisted)
	}
}

func TestCoefficientCatalogPersistsLabelAndAuditTransactionally(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "coefficients.duckdb")
	store := openSeededStore(t, databasePath)
	items, err := store.ListCoefficientLevels()
	if err != nil || len(items) != 6 {
		store.Close()
		t.Fatalf("seed coefficients=%d err=%v", len(items), err)
	}
	now := time.Date(2026, 7, 24, 18, 30, 0, 0, time.UTC)
	result, err := store.UpdateCoefficientLabel("COEFF-105", fixture.CoefficientLabelUpdateInput{
		Label: "Специалист", Reason: "Название согласовано заказчиком", ExpectedVersion: 1,
	}, fixture.ReviewActor{ID: "HR-01", Role: "hr", DisplayName: "HR-01"}, now)
	if err != nil {
		store.Close()
		t.Fatalf("update coefficient: %v", err)
	}
	if result.Version != 2 || scalarCount(t, store, "SELECT COUNT(*) FROM audit_events WHERE entity_type = 'coefficient_level'") != 1 {
		store.Close()
		t.Fatalf("unexpected operation result: %+v", result)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}

	reopened, err := Open(context.Background(), Options{DatabasePath: databasePath, TenantID: "TENANT-TEST"})
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	defer reopened.Close()
	updated, ok, err := reopened.GetCoefficientLevel("COEFF-105")
	if err != nil || !ok {
		t.Fatalf("get persisted coefficient: ok=%v err=%v", ok, err)
	}
	if updated.Label != "Специалист" || updated.Value != 1.05 || updated.Position != 3 || updated.Version != 2 {
		t.Fatalf("unexpected persisted coefficient: %+v", updated)
	}
}

func openSeededStore(t *testing.T, databasePath string) *Store {
	t.Helper()
	store, err := Open(context.Background(), Options{DatabasePath: databasePath, TenantID: "TENANT-TEST"})
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	if err := store.SeedFixtures(context.Background(), employeeFixtures, taskFixtures); err != nil {
		store.Close()
		t.Fatalf("seed store: %v", err)
	}
	return store
}

func acceptedReview(expectedVersion int) fixture.PracticeReviewInput {
	return fixture.PracticeReviewInput{
		Decision: fixture.PracticeDecisionAccepted,
		Score:    9,
		Criteria: []fixture.PracticeCriterionInput{
			{ID: "safe", Passed: true},
			{ID: "surface", Passed: true},
			{ID: "folds", Passed: true},
			{ID: "edges", Passed: true},
		},
		ExpectedVersion: expectedVersion,
	}
}

func testMaster() fixture.ReviewActor {
	return fixture.ReviewActor{ID: "MASTER-02", Role: "master", DisplayName: "Мастер-02"}
}

func scalarCount(t *testing.T, store *Store, query string, args ...any) int {
	t.Helper()
	var count int
	if err := store.db.QueryRow(query, args...).Scan(&count); err != nil {
		t.Fatalf("query count: %v", err)
	}
	return count
}
