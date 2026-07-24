package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

const testMasterToken = "test-master-token"

func testAuthenticator() auth.Authenticator {
	return auth.NewStaticTokenAuthenticator(testMasterToken, auth.Actor{
		ID: "MASTER-1", Role: "master", DisplayName: "Мастер-01",
	})
}

func newWriteStores(t *testing.T) (*fixture.EmployeeStore, *fixture.PracticalTaskStore) {
	t.Helper()
	employees, err := fixture.NewEmployeeStore([]byte(`[
      {"id":"EMP-1","displayName":"Сотрудник-01","practice":{"status":"awaiting_review","failedChecks":0},"risk":{"isInRiskZone":false,"source":"none"},"reviewHistory":[]}
    ]`))
	if err != nil {
		t.Fatalf("employees: %v", err)
	}
	tasks, err := fixture.NewPracticalTaskStore([]byte(`[
      {
        "id":"PT-1","employee":{"id":"EMP-1","displayName":"Сотрудник-01"},"attemptNumber":1,
        "status":"awaiting_review","evidence":[{"id":"E-1","type":"image"}],
        "criteria":[{"id":"safe","required":true,"passed":false}],
        "assignedReviewer":{"id":"MASTER-1","role":"master","displayName":"Мастер-01"},
        "assessments":[],"reviewHistory":[],"auditTrail":[],"currentReview":null,"version":1
      }
    ]`))
	if err != nil {
		t.Fatalf("tasks: %v", err)
	}
	return employees, tasks
}

func reviewRequest(t *testing.T, body any) *http.Request {
	t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/practical-tasks/PT-1/reviews", bytes.NewReader(payload))
	request.SetPathValue("id", "PT-1")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+testMasterToken)
	return request
}

func TestPracticeReviewHandlerCreatesReview(t *testing.T) {
	employees, tasks := newWriteStores(t)
	fixedNow := time.Date(2026, time.July, 22, 15, 0, 0, 0, time.UTC)
	handler := &PracticeReviewHandler{
		Workflow: fixture.NewPracticeWorkflow(tasks, employees), Authenticator: testAuthenticator(), ContractVersion: "contract-v0.2", Now: func() time.Time { return fixedNow },
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, reviewRequest(t, map[string]any{
		"decision": "accepted", "criteria": []map[string]any{{"id": "safe", "passed": true}},
		"score": 9, "comment": "", "expectedVersion": 1,
	}))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var response practiceOperationResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Data.EffectiveScore != 9 || response.Data.EffectiveDecision != fixture.PracticeDecisionAccepted || response.Data.Version != 2 {
		t.Fatalf("unexpected response: %+v", response.Data)
	}
	payload, ok := tasks.Get("PT-1")
	if !ok || !containsPayload(payload, `"status":"closed"`) {
		t.Fatalf("task was not updated: %s", payload)
	}
	employeePayload, ok := employees.Get("EMP-1")
	if !ok || !containsPayload(employeePayload, `"decision":"accepted"`) || !containsPayload(employeePayload, `"reviewHistory"`) {
		t.Fatalf("employee review history was not synced: %s", employeePayload)
	}
	if !containsPayload(employeePayload, `"score":9`) || !containsPayload(employeePayload, `"reviewerId":"MASTER-1"`) {
		t.Fatalf("employee review history missing score/reviewer: %s", employeePayload)
	}
}

func TestPracticeReviewHandlerMapsAuthorizationAndValidationErrors(t *testing.T) {
	employees, tasks := newWriteStores(t)
	handler := &PracticeReviewHandler{Workflow: fixture.NewPracticeWorkflow(tasks, employees), Authenticator: testAuthenticator(), ContractVersion: "contract-v0.2"}
	validBody := map[string]any{
		"decision": "accepted", "criteria": []map[string]any{{"id": "safe", "passed": true}},
		"score": 9, "comment": "", "expectedVersion": 1,
	}

	unauthorized := reviewRequest(t, validBody)
	unauthorized.Header.Del("Authorization")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, unauthorized)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	if challenge := recorder.Header().Get("WWW-Authenticate"); challenge != "Bearer" {
		t.Fatalf("WWW-Authenticate = %q", challenge)
	}

	invalid := reviewRequest(t, map[string]any{
		"decision": "accepted", "criteria": []map[string]any{{"id": "safe", "passed": true}},
		"score": 11, "comment": "", "expectedVersion": 1,
	})
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, invalid)
	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("validation status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}

func containsPayload(payload []byte, fragment string) bool {
	return bytes.Contains(payload, []byte(fragment))
}
