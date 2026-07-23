package duckdbstore

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/config"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
	appserver "github.com/wearminsk-collab/wrapper/backend/internal/server"
)

const (
	e2eEmployeeID = "EMP-E2E-001"
	e2eRootTaskID = "PT-E2E-001"
	e2eMasterToken = "test-master-token"
	e2eHRToken = "test-hr-token"
)

type employeeOperationEnvelope struct {
	Data fixture.EmployeeOperationResult `json:"data"`
}

type practiceOperationEnvelope struct {
	Data fixture.PracticeOperationResult `json:"data"`
}

type rawEnvelope struct {
	Data json.RawMessage `json:"data"`
}

type workflowEmployeeProjection struct {
	Version  int `json:"version"`
	Practice struct {
		Status       string `json:"status"`
		FailedChecks int    `json:"failedChecks"`
	} `json:"practice"`
	Risk struct {
		Status       string `json:"status"`
		Source       string `json:"source"`
		IsInRiskZone bool   `json:"isInRiskZone"`
	} `json:"risk"`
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

// TestHTTPWorkflowPersistsRiskAttestationCoefficientAndAudit exercises the
// public HTTP boundary, authentication, domain rules and the durable DuckDB
// transaction layer as one workflow. Attempt completion is prepared directly
// because employee evidence submission is not part of the current API scope.
func TestHTTPWorkflowPersistsRiskAttestationCoefficientAndAudit(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "api-workflow.duckdb")
	store := openWorkflowStore(t, databasePath)
	apiServer := newWorkflowHTTPServer(store)

	var created employeeOperationEnvelope
	doWorkflowJSON(t, apiServer.Client(), http.MethodPost, apiServer.URL+"/api/v1/employees", e2eHRToken, map[string]any{
		"id": e2eEmployeeID, "displayName": "Сотрудник-E2E", "branchId": "MSQ-01",
		"employmentStatus": "стажёр", "jobTitle": "оклейщик", "initialCoefficient": 1.0,
	}, http.StatusCreated, &created)
	if created.Data.EntityID != e2eEmployeeID || created.Data.Version != 1 {
		t.Fatalf("unexpected employee creation: %+v", created.Data)
	}

	var assigned employeeOperationEnvelope
	doWorkflowJSON(t, apiServer.Client(), http.MethodPost,
		apiServer.URL+"/api/v1/employees/"+e2eEmployeeID+"/development-plan-assignments",
		e2eHRToken, map[string]any{
			"planId": "WRAPPER-BASE", "planTitle": "Базовая программа",
			"stageTitle": "Практика оклейки", "plannedEndDate": "2099-12-31",
			"position": 1, "total": 5, "expectedVersion": created.Data.Version,
		}, http.StatusCreated, &assigned)
	if assigned.Data.Version != 2 || assigned.Data.StageStatus != "in_progress" {
		t.Fatalf("unexpected plan assignment: %+v", assigned.Data)
	}

	seedAwaitingReviewTask(t, store)

	firstFailure := submitWorkflowReview(t, apiServer, e2eRootTaskID, fixture.PracticeDecisionCheckFailed, 54, "Нужно устранить складки на кромке.", 1)
	if firstFailure.Data.NextAttempt == nil || firstFailure.Data.NextAttempt.ID != e2eRootTaskID+"-A2" {
		t.Fatalf("unexpected next attempt after first failure: %+v", firstFailure.Data)
	}

	completeWorkflowAttempt(t, store, firstFailure.Data.NextAttempt.ID)
	secondFailure := submitWorkflowReview(t, apiServer, firstFailure.Data.NextAttempt.ID, fixture.PracticeDecisionCheckFailed, 61, "Кромка снова обработана не полностью.", 1)
	if secondFailure.Data.NextAttempt == nil || secondFailure.Data.NextAttempt.ID != e2eRootTaskID+"-A3" {
		t.Fatalf("unexpected next attempt after second failure: %+v", secondFailure.Data)
	}

	atRisk := getWorkflowEmployee(t, apiServer)
	if !atRisk.Risk.IsInRiskZone || atRisk.Risk.Status != "at_risk" || atRisk.Risk.Source != "failed_checks" || atRisk.Practice.FailedChecks != 2 {
		t.Fatalf("employee was not moved to risk after two failed checks: %+v", atRisk)
	}

	completeWorkflowAttempt(t, store, secondFailure.Data.NextAttempt.ID)
	confirmed := submitWorkflowReview(t, apiServer, secondFailure.Data.NextAttempt.ID, fixture.PracticeDecisionConfirmed, 93, "", 1)
	if confirmed.Data.EffectiveDecision != fixture.PracticeDecisionConfirmed {
		t.Fatalf("unexpected confirmation: %+v", confirmed.Data)
	}

	var attestation employeeOperationEnvelope
	doWorkflowJSON(t, apiServer.Client(), http.MethodPost,
		apiServer.URL+"/api/v1/employees/"+e2eEmployeeID+"/attestations",
		e2eMasterToken, map[string]any{
			"status": fixture.AttestationStatusPassed, "score": 91,
			"comment": "Аттестация успешно пройдена.", "expectedVersion": 1,
		}, http.StatusCreated, &attestation)
	if attestation.Data.AttestationStatus != fixture.AttestationStatusPassed || attestation.Data.Version != 2 {
		t.Fatalf("unexpected attestation: %+v", attestation.Data)
	}

	var coefficient employeeOperationEnvelope
	doWorkflowJSON(t, apiServer.Client(), http.MethodPost,
		apiServer.URL+"/api/v1/employees/"+e2eEmployeeID+"/coefficient-changes",
		e2eHRToken, map[string]any{
			"value": 1.1, "reason": "Аттестация успешно пройдена", "expectedVersion": 1,
		}, http.StatusCreated, &coefficient)
	if coefficient.Data.Coefficient != 1.1 || coefficient.Data.Version != 2 {
		t.Fatalf("unexpected coefficient change: %+v", coefficient.Data)
	}

	apiServer.Close()
	if err := store.Close(); err != nil {
		t.Fatalf("close workflow store: %v", err)
	}

	reopened := openWorkflowStore(t, databasePath)
	defer reopened.Close()
	reopenedServer := newWorkflowHTTPServer(reopened)
	defer reopenedServer.Close()

	persisted := getWorkflowEmployee(t, reopenedServer)
	if persisted.Version != 2 {
		t.Fatalf("employee document version = %d, want 2", persisted.Version)
	}
	if persisted.Practice.Status != "confirmed" || persisted.Practice.FailedChecks != 0 {
		t.Fatalf("unexpected persisted practice: %+v", persisted.Practice)
	}
	if persisted.Risk.IsInRiskZone || persisted.Risk.Status != "no_risk" || persisted.Risk.Source != "none" {
		t.Fatalf("unexpected persisted risk: %+v", persisted.Risk)
	}
	if persisted.Coefficient.Current != 1.1 || persisted.Coefficient.Version != 2 || persisted.Coefficient.EligibleAfterAttestation {
		t.Fatalf("unexpected persisted coefficient: %+v", persisted.Coefficient)
	}
	if persisted.Coefficient.Attestation.Status != fixture.AttestationStatusPassed || persisted.Coefficient.Attestation.Version != 2 {
		t.Fatalf("unexpected persisted attestation: %+v", persisted.Coefficient.Attestation)
	}

	var taskResponse rawEnvelope
	doWorkflowJSON(t, reopenedServer.Client(), http.MethodGet,
		reopenedServer.URL+"/api/v1/practical-tasks/"+e2eRootTaskID+"-A3",
		"", nil, http.StatusOK, &taskResponse)
	var persistedTask fixture.PracticalTask
	if err := json.Unmarshal(taskResponse.Data, &persistedTask); err != nil {
		t.Fatalf("decode persisted practical task: %v", err)
	}
	if persistedTask.Status != "confirmed" || persistedTask.Version != 2 {
		t.Fatalf("unexpected persisted practical task: %+v", persistedTask)
	}

	if got := scalarCount(t, reopened, "SELECT COUNT(*) FROM schema_migrations"); got != 1 {
		t.Fatalf("schema migration count = %d, want 1", got)
	}
	if got := scalarCount(t, reopened, "SELECT COUNT(*) FROM operations WHERE tenant_id = ? AND status = 'completed'", reopened.tenantID); got != 7 {
		t.Fatalf("completed operation count = %d, want 7", got)
	}
	if got := scalarCount(t, reopened, `
		SELECT COUNT(*) FROM operations o
		LEFT JOIN audit_events a ON a.operation_id = o.operation_id
		WHERE o.tenant_id = ? AND a.operation_id IS NULL`, reopened.tenantID); got != 0 {
		t.Fatalf("completed operations without audit = %d, want 0", got)
	}
	if got := scalarCount(t, reopened, "SELECT COUNT(*) FROM audit_events WHERE tenant_id = ?", reopened.tenantID); got != 12 {
		t.Fatalf("audit event count = %d, want 12", got)
	}

	expectedAuditActions := map[string]int{
		"employee_created":             1,
		"development_plan_assigned":    1,
		"review_created":               3,
		"practice_projection_updated":  3,
		"practice_attempt_created":     2,
		"attestation_recorded":         1,
		"coefficient_changed":          1,
	}
	for action, want := range expectedAuditActions {
		if got := scalarCount(t, reopened, "SELECT COUNT(*) FROM audit_events WHERE tenant_id = ? AND action = ?", reopened.tenantID, action); got != want {
			t.Fatalf("audit action %q count = %d, want %d", action, got, want)
		}
	}
}

func openWorkflowStore(t *testing.T, databasePath string) *Store {
	t.Helper()
	store, err := Open(context.Background(), Options{DatabasePath: databasePath, TenantID: "TENANT-E2E"})
	if err != nil {
		t.Fatalf("open workflow store: %v", err)
	}
	return store
}

func newWorkflowHTTPServer(store *Store) *httptest.Server {
	cfg := config.Config{
		Port: 8080, Env: "test", Version: "test", ContractVersion: "contract-e2e",
		AllowedOrigin: "http://localhost:3000", StorageMode: "duckdb",
		DevMasterToken: e2eMasterToken, DevMasterID: "MASTER-E2E", DevMasterName: "Мастер-E2E",
		DevHRToken: e2eHRToken, DevHRID: "HR-E2E", DevHRName: "HR-E2E",
	}
	return httptest.NewServer(appserver.New(cfg, store, store, store, store).Handler)
}

func seedAwaitingReviewTask(t *testing.T, store *Store) {
	t.Helper()
	now := time.Date(2026, 7, 23, 10, 0, 0, 0, time.UTC)
	task := fixture.PracticalTask{
		ID: e2eRootTaskID, RootTaskID: e2eRootTaskID,
		Employee: fixture.TaskEmployee{ID: e2eEmployeeID, DisplayName: "Сотрудник-E2E"},
		KitCode: "K2.1", Title: "Оклейка элемента", AttemptNumber: 1,
		Status: "awaiting_review", StatusLabel: "На проверке",
		AssignedAt: "2026-07-23", DueAt: "2099-12-31T18:00:00Z", CriteriaVersion: "v1",
		Evidence: []fixture.PracticeEvidence{{ID: "E-E2E-1", Type: "image", Label: "Результат попытки"}},
		Criteria: []fixture.PracticeCriterion{
			{ID: "safe", Label: "Безопасность", Required: true},
			{ID: "quality", Label: "Качество", Required: true},
		},
		AssignedReviewer: fixture.ReviewActor{ID: "MASTER-E2E", Role: "master", DisplayName: "Мастер-E2E"},
		Assessments: []fixture.PracticeAssessment{}, ReviewHistory: []map[string]any{},
		AuditTrail: []map[string]any{}, Version: 1,
	}
	raw, err := json.Marshal(task)
	if err != nil {
		t.Fatalf("encode seed practical task: %v", err)
	}
	store.writeMu.Lock()
	defer store.writeMu.Unlock()
	tx, err := store.db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatalf("begin practical-task seed: %v", err)
	}
	defer tx.Rollback()
	if err := insertTask(context.Background(), tx, store.tenantID, raw, now, false); err != nil {
		t.Fatalf("insert practical-task seed: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit practical-task seed: %v", err)
	}
}

func completeWorkflowAttempt(t *testing.T, store *Store, taskID string) {
	t.Helper()
	raw, ok, err := store.GetPracticalTask(taskID)
	if err != nil || !ok {
		t.Fatalf("load attempt %q: ok=%v err=%v", taskID, ok, err)
	}
	var task fixture.PracticalTask
	if err := json.Unmarshal(raw, &task); err != nil {
		t.Fatalf("decode attempt %q: %v", taskID, err)
	}
	task.Status = "awaiting_review"
	task.StatusLabel = "На проверке"
	task.Evidence = []fixture.PracticeEvidence{{
		ID: "E-" + strings.ReplaceAll(taskID, "_", "-"), Type: "image", Label: "Результат попытки",
	}}
	updated, err := json.Marshal(task)
	if err != nil {
		t.Fatalf("encode completed attempt %q: %v", taskID, err)
	}

	store.writeMu.Lock()
	defer store.writeMu.Unlock()
	tx, err := store.db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatalf("begin attempt completion %q: %v", taskID, err)
	}
	defer tx.Rollback()
	if err := updateTask(context.Background(), tx, store.tenantID, task.Version, updated, time.Now().UTC()); err != nil {
		t.Fatalf("persist attempt completion %q: %v", taskID, err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit attempt completion %q: %v", taskID, err)
	}
}

func submitWorkflowReview(t *testing.T, apiServer *httptest.Server, taskID, decision string, score int, comment string, expectedVersion int) practiceOperationEnvelope {
	t.Helper()
	passed := decision == fixture.PracticeDecisionConfirmed
	var response practiceOperationEnvelope
	doWorkflowJSON(t, apiServer.Client(), http.MethodPost,
		apiServer.URL+"/api/v1/practical-tasks/"+taskID+"/reviews",
		e2eMasterToken, map[string]any{
			"decision": decision,
			"criteria": []map[string]any{
				{"id": "safe", "passed": passed},
				{"id": "quality", "passed": passed},
			},
			"score": score, "comment": comment, "expectedVersion": expectedVersion,
		}, http.StatusCreated, &response)
	return response
}

func getWorkflowEmployee(t *testing.T, apiServer *httptest.Server) workflowEmployeeProjection {
	t.Helper()
	var response rawEnvelope
	doWorkflowJSON(t, apiServer.Client(), http.MethodGet,
		apiServer.URL+"/api/v1/employees/"+e2eEmployeeID,
		"", nil, http.StatusOK, &response)
	var employee workflowEmployeeProjection
	if err := json.Unmarshal(response.Data, &employee); err != nil {
		t.Fatalf("decode workflow employee: %v", err)
	}
	return employee
}

func doWorkflowJSON(t *testing.T, client *http.Client, method, url, token string, payload any, expectedStatus int, target any) {
	t.Helper()
	var body *bytes.Reader
	if payload == nil {
		body = bytes.NewReader(nil)
	} else {
		encoded, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("encode %s %s request: %v", method, url, err)
		}
		body = bytes.NewReader(encoded)
	}
	request, err := http.NewRequest(method, url, body)
	if err != nil {
		t.Fatalf("create %s %s request: %v", method, url, err)
	}
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("execute %s %s request: %v", method, url, err)
	}
	defer response.Body.Close()
	if response.StatusCode != expectedStatus {
		var errorPayload json.RawMessage
		_ = json.NewDecoder(response.Body).Decode(&errorPayload)
		t.Fatalf("%s %s status = %d, want %d, body = %s", method, url, response.StatusCode, expectedStatus, errorPayload)
	}
	if target != nil {
		if err := json.NewDecoder(response.Body).Decode(target); err != nil {
			t.Fatalf("decode %s %s response: %v", method, url, err)
		}
	}
}
