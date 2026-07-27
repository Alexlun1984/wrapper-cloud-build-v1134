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

func testMultiAuthenticator() auth.Authenticator {
	return auth.MultiAuthenticator{
		auth.NewStaticTokenAuthenticator(testMasterToken, auth.Actor{ID: "MASTER-1", Role: "master", DisplayName: "Мастер-01"}),
		auth.NewStaticTokenAuthenticator(testHRToken, auth.Actor{ID: "HR-1", Role: "hr", DisplayName: "HR-01"}),
	}
}

func newPracticeRequestWorkflow(t *testing.T) *fixture.PracticeRequestWorkflow {
	t.Helper()
	employees, err := fixture.NewEmployeeStore([]byte(`[
      {"id":"EMP-1","displayName":"Сотрудник-01","access":{"blocked":false},"reviewHistory":[]}
    ]`))
	if err != nil {
		t.Fatalf("employees: %v", err)
	}
	tasks := fixture.NewEmptyPracticalTaskStore()
	practice := fixture.NewPracticeWorkflow(tasks, employees)
	return fixture.NewPracticeRequestWorkflow(fixture.NewEmptyPracticeRequestStore(), practice)
}

func jsonRequest(t *testing.T, method, url, token string, body any) *http.Request {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(payload)
	} else {
		reader = bytes.NewReader(nil)
	}
	request := httptest.NewRequest(method, url, reader)
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	request.Header.Set("Content-Type", "application/json")
	return request
}

func TestPracticeRequestCreateHandler(t *testing.T) {
	workflow := newPracticeRequestWorkflow(t)
	handler := &PracticeRequestCreateHandler{
		Workflow: workflow, Authenticator: testMultiAuthenticator(), ContractVersion: "contract-test",
		Now: func() time.Time { return fixedNowForHandlers },
	}
	request := jsonRequest(t, http.MethodPost, "/api/v1/employees/EMP-1/practice-requests", testMasterToken, map[string]any{
		"kitCode": "K3.1", "title": "Оклейка капота", "reason": "Нет подходящего автомобиля",
	})
	request.SetPathValue("id", "EMP-1")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}

	var response practiceRequestOperationResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if response.Data.EntityID == "" || response.Data.Status != "completed" {
		t.Fatalf("unexpected response: %+v", response.Data)
	}
}

func TestPracticeRequestCreateHandlerForbidsHR(t *testing.T) {
	workflow := newPracticeRequestWorkflow(t)
	handler := &PracticeRequestCreateHandler{Workflow: workflow, Authenticator: testMultiAuthenticator(), ContractVersion: "contract-test"}
	request := jsonRequest(t, http.MethodPost, "/api/v1/employees/EMP-1/practice-requests", testHRToken, map[string]any{
		"kitCode": "K3.1", "title": "Оклейка капота", "reason": "Нет подходящего автомобиля",
	})
	request.SetPathValue("id", "EMP-1")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}

func TestPracticeRequestsHandlerScopesByRole(t *testing.T) {
	workflow := newPracticeRequestWorkflow(t)
	if _, err := workflow.CreatePracticeRequest("EMP-1", fixture.PracticeRequestInput{
		KitCode: "K3.1", Title: "Оклейка капота", Reason: "Нет подходящего автомобиля",
	}, fixture.ReviewActor{ID: "MASTER-1", Role: "master", DisplayName: "Мастер-01"}, fixedNowForHandlers); err != nil {
		t.Fatalf("seed request: %v", err)
	}

	listHandler := &PracticeRequestsHandler{Store: workflow, Authenticator: testMultiAuthenticator(), ContractVersion: "contract-test"}

	hrRecorder := httptest.NewRecorder()
	listHandler.ServeHTTP(hrRecorder, jsonRequest(t, http.MethodGet, "/api/v1/practice-requests", testHRToken, nil))
	if hrRecorder.Code != http.StatusOK {
		t.Fatalf("hr status = %d, body = %s", hrRecorder.Code, hrRecorder.Body.String())
	}
	var hrResponse practiceRequestsResponse
	if err := json.NewDecoder(hrRecorder.Body).Decode(&hrResponse); err != nil {
		t.Fatalf("decode hr: %v", err)
	}
	if hrResponse.Data.Total != 1 {
		t.Fatalf("hr should see the request, total = %d", hrResponse.Data.Total)
	}

	otherMasterRecorder := httptest.NewRecorder()
	otherMasterAuth := auth.MultiAuthenticator{auth.NewStaticTokenAuthenticator("other-master-token", auth.Actor{ID: "MASTER-2", Role: "master", DisplayName: "Мастер-02"})}
	otherHandler := &PracticeRequestsHandler{Store: workflow, Authenticator: otherMasterAuth, ContractVersion: "contract-test"}
	otherHandler.ServeHTTP(otherMasterRecorder, jsonRequest(t, http.MethodGet, "/api/v1/practice-requests", "other-master-token", nil))
	var otherResponse practiceRequestsResponse
	if err := json.NewDecoder(otherMasterRecorder.Body).Decode(&otherResponse); err != nil {
		t.Fatalf("decode other master: %v", err)
	}
	if otherResponse.Data.Total != 0 {
		t.Fatalf("a different master should not see this request, total = %d", otherResponse.Data.Total)
	}
}

func TestPracticeRequestFulfillHandler(t *testing.T) {
	workflow := newPracticeRequestWorkflow(t)
	created, err := workflow.CreatePracticeRequest("EMP-1", fixture.PracticeRequestInput{
		KitCode: "K3.1", Title: "Оклейка капота", Reason: "Нет подходящего автомобиля",
	}, fixture.ReviewActor{ID: "MASTER-1", Role: "master", DisplayName: "Мастер-01"}, fixedNowForHandlers)
	if err != nil {
		t.Fatalf("seed request: %v", err)
	}

	handler := &PracticeRequestFulfillHandler{
		Workflow: workflow, Authenticator: testMultiAuthenticator(), ContractVersion: "contract-test",
		Now: func() time.Time { return fixedNowForHandlers.Add(time.Hour) },
	}
	request := jsonRequest(t, http.MethodPost, "/api/v1/practice-requests/"+created.EntityID+"/fulfillments", testMasterToken, map[string]any{
		"title": "Оклейка капота", "kitCode": "K3.1",
		"dueAt":           fixedNowForHandlers.Add(48 * time.Hour).UTC().Format(time.RFC3339),
		"criteriaVersion": "K3.1-v1",
		"criteria":        []map[string]any{{"id": "surface", "label": "Поверхность подготовлена", "required": true}},
		"expectedVersion": 1,
	})
	request.SetPathValue("id", created.EntityID)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}

var fixedNowForHandlers = time.Date(2026, time.July, 27, 12, 0, 0, 0, time.UTC)
