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

func TestEmployeeProfileHandlerUsesHRIdentity(t *testing.T) {
	employees, err := fixture.NewEmployeeStore([]byte(`[
	  {"id":"EMP-1","displayName":"Иванов Иван","branchId":"MSQ-01","employmentStatus":"active","jobTitle":"wrapper","version":1}
	]`))
	if err != nil {
		t.Fatal(err)
	}
	tasks, err := fixture.NewPracticalTaskStore([]byte(`[
	  {"id":"PT-1","employee":{"id":"EMP-1"},"attemptNumber":1,"status":"closed","version":1}
	]`))
	if err != nil {
		t.Fatal(err)
	}
	workflow := fixture.NewPracticeWorkflow(tasks, employees)
	authenticator := auth.MultiAuthenticator{
		auth.NewStaticTokenAuthenticator("hr-token", auth.Actor{ID: "HR-01", Role: "hr", DisplayName: "HR-01"}),
		auth.NewStaticTokenAuthenticator("master-token", auth.Actor{ID: "MASTER-01", Role: "master", DisplayName: "Мастер-01"}),
	}
	body := map[string]any{
		"lastName": "Петров", "firstName": "Пётр", "patronymic": "",
		"branchId": "MSQ-02", "employmentStatus": "active", "jobTitle": "wrapper",
		"reason": "Согласованный перевод", "expectedVersion": 1,
	}
	payload, _ := json.Marshal(body)
	handler := &EmployeeHandler{
		Store: employees, Workflow: workflow, Authenticator: authenticator,
		ContractVersion: "contract-v10", Now: func() time.Time { return time.Date(2026, 7, 24, 10, 0, 0, 0, time.UTC) },
	}

	masterRequest := httptest.NewRequest(http.MethodPatch, "/api/v1/employees/EMP-1", bytes.NewReader(payload))
	masterRequest.SetPathValue("id", "EMP-1")
	masterRequest.Header.Set("Authorization", "Bearer master-token")
	masterRecorder := httptest.NewRecorder()
	handler.ServeHTTP(masterRecorder, masterRequest)
	if masterRecorder.Code != http.StatusForbidden {
		t.Fatalf("master status=%d body=%s", masterRecorder.Code, masterRecorder.Body.String())
	}

	hrRequest := httptest.NewRequest(http.MethodPatch, "/api/v1/employees/EMP-1", bytes.NewReader(payload))
	hrRequest.SetPathValue("id", "EMP-1")
	hrRequest.Header.Set("Authorization", "Bearer hr-token")
	hrRecorder := httptest.NewRecorder()
	handler.ServeHTTP(hrRecorder, hrRequest)
	if hrRecorder.Code != http.StatusOK {
		t.Fatalf("hr status=%d body=%s", hrRecorder.Code, hrRecorder.Body.String())
	}
	var response employeeOperationResponse
	if err := json.NewDecoder(hrRecorder.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	if response.Data.Version != 2 || response.Data.BranchID != "MSQ-02" {
		t.Fatalf("unexpected response: %+v", response.Data)
	}
}
