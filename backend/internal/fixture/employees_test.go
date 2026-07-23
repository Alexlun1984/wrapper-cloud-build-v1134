package fixture

import (
	"encoding/json"
	"errors"
	"testing"
	"time"
)

const employeeFixture = `[
  {"id":"EMP-1","displayName":"Сотрудник-01","branchId":"MSQ-01","stage":{"title":"Онбординг","status":"in_progress"},"risk":{"isInRiskZone":false},"coefficient":{"eligibleAfterAttestation":false},"nextStep":{"scenario":"Новый сотрудник"}},
  {"id":"EMP-2","displayName":"Сотрудник-02","branchId":"MSQ-02","stage":{"title":"Адаптация","status":"overdue"},"risk":{"isInRiskZone":true},"coefficient":{"eligibleAfterAttestation":false},"nextStep":{"scenario":"Просрочил этап"}},
  {"id":"EMP-3","displayName":"Готовый сотрудник","branchId":"MSQ-02","stage":{"title":"Аттестация","status":"completed"},"risk":{"isInRiskZone":false},"coefficient":{"eligibleAfterAttestation":true},"nextStep":{"scenario":"Готов к коэффициенту"}}
]`

func TestEmployeeStoreFilters(t *testing.T) {
	store, err := NewEmployeeStore([]byte(employeeFixture))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}

	tests := []struct {
		name   string
		filter EmployeeFilter
		want   int
	}{
		{name: "all", filter: EmployeeFilter{}, want: 3},
		{name: "risk", filter: EmployeeFilter{Scope: "risk"}, want: 1},
		{name: "ready", filter: EmployeeFilter{Scope: "ready"}, want: 1},
		{name: "query by branch", filter: EmployeeFilter{Query: "msq-02"}, want: 2},
		{name: "query by name", filter: EmployeeFilter{Query: "готовый"}, want: 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			items, listErr := store.List(test.filter)
			if listErr != nil {
				t.Fatalf("list: %v", listErr)
			}
			if len(items) != test.want {
				t.Fatalf("len = %d, want %d", len(items), test.want)
			}
		})
	}
}

func TestEmployeeStoreSummary(t *testing.T) {
	store, err := NewEmployeeStore([]byte(employeeFixture))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	summary := store.Summary()
	if summary.Total != 3 || summary.Risk != 1 || summary.Overdue != 1 || summary.ReadyAfterAttestation != 1 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
}

func TestEmployeeStoreGetAndAssessmentHistory(t *testing.T) {
	store, err := NewEmployeeStore([]byte(`[
	  {"id":"EMP-1","displayName":"Сотрудник-01","reviewHistory":[{"id":"REVIEW-1"}]}
	]`))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	if _, ok := store.Get("EMP-1"); !ok {
		t.Fatal("employee must exist")
	}
	history, ok := store.AssessmentHistory("EMP-1")
	if !ok || !containsJSONField(history, `"id":"REVIEW-1"`) {
		t.Fatalf("unexpected history: %s", history)
	}
	if _, ok := store.Get("EMP-404"); ok {
		t.Fatal("unknown employee must not exist")
	}
}

func TestEmployeeStoreRejectsInvalidData(t *testing.T) {
	if _, err := NewEmployeeStore([]byte(`[]`)); err == nil {
		t.Fatal("empty fixture must fail")
	}
	if _, err := NewEmployeeStore([]byte(`[{"id":"EMP-1"}]`)); err == nil {
		t.Fatal("missing displayName must fail")
	}
}

func TestEmployeeStoreRejectsUnknownScope(t *testing.T) {
	store, err := NewEmployeeStore([]byte(employeeFixture))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	_, err = store.List(EmployeeFilter{Scope: "unknown"})
	if !errors.Is(err, ErrInvalidScope) {
		t.Fatalf("error = %v, want ErrInvalidScope", err)
	}
}

func TestEmployeeStoreRecordsAttestationAndChangesCoefficient(t *testing.T) {
	store, err := NewEmployeeStore([]byte(`[
      {"id":"EMP-1","displayName":"Сотрудник-01","coefficient":{"current":1,"version":1,"history":[],"eligibleAfterAttestation":false,"attestation":{"status":"ready","score":null,"comment":"","recordedBy":null,"version":1}}}
    ]`))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	now := time.Date(2026, 7, 22, 18, 0, 0, 0, time.UTC)
	attestation, err := store.RecordAttestation("EMP-1", AttestationInput{
		Status: AttestationStatusPassed, Score: 87, Comment: "Готов к следующему коэффициенту.", ExpectedVersion: 1,
	}, ReviewActor{ID: "MASTER-1", Role: "master", DisplayName: "Мастер-01"}, now)
	if err != nil {
		t.Fatalf("record attestation: %v", err)
	}
	if attestation.Version != 2 || attestation.AttestationStatus != AttestationStatusPassed {
		t.Fatalf("unexpected attestation result: %+v", attestation)
	}

	changed, err := store.ChangeCoefficient("EMP-1", CoefficientChangeInput{
		Value: 1.05, Reason: "Аттестация успешно пройдена", ExpectedVersion: 1,
	}, ReviewActor{ID: "HR-1", Role: "hr", DisplayName: "HR-01"}, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("change coefficient: %v", err)
	}
	if changed.Version != 2 || changed.Coefficient != 1.05 {
		t.Fatalf("unexpected coefficient result: %+v", changed)
	}
	payload, ok := store.Get("EMP-1")
	if !ok {
		t.Fatal("employee disappeared")
	}
	var document struct {
		Coefficient struct {
			Current                  float64 `json:"current"`
			Version                  int     `json:"version"`
			EligibleAfterAttestation bool    `json:"eligibleAfterAttestation"`
			History                  []any   `json:"history"`
			Attestation              struct {
				Status     string `json:"status"`
				RecordedBy string `json:"recordedBy"`
				Version    int    `json:"version"`
				History    []any  `json:"history"`
			} `json:"attestation"`
		} `json:"coefficient"`
	}
	if err := json.Unmarshal(payload, &document); err != nil {
		t.Fatalf("decode employee: %v", err)
	}
	if document.Coefficient.Current != 1.05 || document.Coefficient.Version != 2 || document.Coefficient.EligibleAfterAttestation {
		t.Fatalf("unexpected coefficient document: %+v", document.Coefficient)
	}
	if document.Coefficient.Attestation.Status != AttestationStatusPassed || document.Coefficient.Attestation.RecordedBy != "MASTER-1" || document.Coefficient.Attestation.Version != 2 {
		t.Fatalf("unexpected attestation document: %+v", document.Coefficient.Attestation)
	}
	if len(document.Coefficient.History) != 1 || len(document.Coefficient.Attestation.History) != 1 {
		t.Fatalf("history was not preserved: %+v", document.Coefficient)
	}
}

func TestEmployeeStoreRejectsWrongRoleAndStaleVersion(t *testing.T) {
	store, err := NewEmployeeStore([]byte(`[
      {"id":"EMP-1","displayName":"Сотрудник-01","coefficient":{"current":1,"version":2,"history":[],"attestation":{"status":"passed","version":3}}}
    ]`))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	_, err = store.RecordAttestation("EMP-1", AttestationInput{Status: AttestationStatusPassed, Score: 90, ExpectedVersion: 3}, ReviewActor{ID: "HR-1", Role: "hr"}, time.Now())
	assertPracticeErrorCode(t, err, "forbidden")
	_, err = store.RecordAttestation("EMP-1", AttestationInput{Status: AttestationStatusPassed, Score: 90, ExpectedVersion: 1}, ReviewActor{ID: "MASTER-1", Role: "master"}, time.Now())
	assertPracticeErrorCode(t, err, "version_conflict")
	_, err = store.ChangeCoefficient("EMP-1", CoefficientChangeInput{Value: 1.05, Reason: "Аттестация пройдена", ExpectedVersion: 2}, ReviewActor{ID: "MASTER-1", Role: "master"}, time.Now())
	assertPracticeErrorCode(t, err, "forbidden")
}

func TestEmployeeStoreCreatesEmployeeAndAssignsOverdueStage(t *testing.T) {
	store := NewEmptyEmployeeStore()
	now := time.Date(2026, 7, 23, 10, 0, 0, 0, time.UTC)
	hr := ReviewActor{ID: "HR-1", Role: "hr", DisplayName: "HR-01"}
	created, err := store.CreateEmployee(CreateEmployeeInput{
		ID: "EMP-2026-011", DisplayName: "Сотрудник-11", BranchID: "MSQ-01",
		EmploymentStatus: "стажёр", JobTitle: "оклейщик", InitialCoefficient: 0,
	}, hr, now)
	if err != nil {
		t.Fatalf("create employee: %v", err)
	}
	if created.Version != 1 || created.StageStatus != "not_started" {
		t.Fatalf("unexpected creation result: %+v", created)
	}
	assigned, err := store.AssignDevelopmentPlan(created.EntityID, AssignDevelopmentPlanInput{
		PlanID: "WRAPPER-BASE", PlanTitle: "Базовая программа", StageTitle: "Организационный онбординг",
		PlannedEndDate: "2026-07-22", Position: 1, Total: 5, ExpectedVersion: created.Version,
	}, hr, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("assign development plan: %v", err)
	}
	if assigned.Version != 2 || assigned.StageStatus != "overdue" || assigned.RiskStatus != "at_risk" {
		t.Fatalf("unexpected assignment result: %+v", assigned)
	}
	payload, ok := store.Get(created.EntityID)
	if !ok {
		t.Fatal("created employee disappeared")
	}
	var document struct {
		Version int `json:"version"`
		Stage struct {
			Status string `json:"status"`
		} `json:"stage"`
		Risk struct {
			Source       string `json:"source"`
			IsInRiskZone bool   `json:"isInRiskZone"`
		} `json:"risk"`
	}
	if err := json.Unmarshal(payload, &document); err != nil {
		t.Fatalf("decode employee: %v", err)
	}
	if document.Version != 2 || document.Stage.Status != "overdue" || document.Risk.Source != "stage_overdue" || !document.Risk.IsInRiskZone {
		t.Fatalf("unexpected employee document: %+v", document)
	}
	_, err = store.CreateEmployee(CreateEmployeeInput{
		ID: "EMP-2026-011", DisplayName: "Дубликат", BranchID: "MSQ-01",
		EmploymentStatus: "стажёр", JobTitle: "оклейщик",
	}, hr, now)
	assertPracticeErrorCode(t, err, "already_exists")
}

func TestEmployeeStoreOnboardingRejectsWrongRoleAndStaleVersion(t *testing.T) {
	store := NewEmptyEmployeeStore()
	now := time.Date(2026, 7, 23, 10, 0, 0, 0, time.UTC)
	_, err := store.CreateEmployee(CreateEmployeeInput{
		ID: "EMP-2026-012", DisplayName: "Сотрудник-12", BranchID: "MSQ-01",
		EmploymentStatus: "стажёр", JobTitle: "оклейщик",
	}, ReviewActor{ID: "MASTER-1", Role: "master"}, now)
	assertPracticeErrorCode(t, err, "forbidden")

	hr := ReviewActor{ID: "HR-1", Role: "hr"}
	_, err = store.CreateEmployee(CreateEmployeeInput{
		ID: "EMP-2026-012", DisplayName: "Сотрудник-12", BranchID: "MSQ-01",
		EmploymentStatus: "стажёр", JobTitle: "оклейщик",
	}, hr, now)
	if err != nil {
		t.Fatalf("create employee: %v", err)
	}
	_, err = store.AssignDevelopmentPlan("EMP-2026-012", AssignDevelopmentPlanInput{
		PlanID: "BASE", PlanTitle: "Базовая", StageTitle: "Онбординг",
		PlannedEndDate: "2026-08-23", Position: 1, Total: 5, ExpectedVersion: 2,
	}, hr, now)
	assertPracticeErrorCode(t, err, "version_conflict")
}

func assertPracticeErrorCode(t *testing.T, err error, code string) {
	t.Helper()
	var domainError *PracticeError
	if !errors.As(err, &domainError) || domainError.Code != code {
		t.Fatalf("error = %v, want %s", err, code)
	}
}
