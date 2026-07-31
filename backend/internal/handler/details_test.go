package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func newDetailStores(t *testing.T) (*fixture.EmployeeStore, *fixture.PracticalTaskStore) {
	t.Helper()
	employees, err := fixture.NewEmployeeStore([]byte(`[
	  {"id":"EMP-1","displayName":"Сотрудник-01","assignedMaster":{"id":"MASTER-1"},"reviewHistory":[{"id":"REVIEW-1","score":90}]},
	  {"id":"EMP-2","displayName":"Сотрудник-02","assignedMaster":{"id":"MASTER-2"},"reviewHistory":[]}
	]`))
	if err != nil {
		t.Fatalf("employees: %v", err)
	}
	tasks, err := fixture.NewPracticalTaskStore([]byte(`[
	  {"id":"PT-1","employee":{"id":"EMP-1"},"attemptNumber":1,"status":"assigned"}
	]`))
	if err != nil {
		t.Fatalf("tasks: %v", err)
	}
	return employees, tasks
}

func hrAuth() auth.Authenticator {
	return auth.NewStaticTokenAuthenticator("hr-token", auth.Actor{ID: "HR-01", Role: "hr", DisplayName: "HR-01"})
}

func TestEmployeeAndAssessmentHistoryHandlers(t *testing.T) {
	employees, _ := newDetailStores(t)
	authenticator := hrAuth()

	employeeRequest := httptest.NewRequest(http.MethodGet, "/api/v1/employees/EMP-1", nil)
	employeeRequest.SetPathValue("id", "EMP-1")
	employeeRequest.Header.Set("Authorization", "Bearer hr-token")
	employeeRecorder := httptest.NewRecorder()
	(&EmployeeHandler{Store: employees, Authenticator: authenticator, ContractVersion: "contract-test"}).ServeHTTP(employeeRecorder, employeeRequest)
	if employeeRecorder.Code != http.StatusOK {
		t.Fatalf("employee status = %d", employeeRecorder.Code)
	}

	historyRequest := httptest.NewRequest(http.MethodGet, "/api/v1/employees/EMP-1/assessment-history", nil)
	historyRequest.SetPathValue("id", "EMP-1")
	historyRequest.Header.Set("Authorization", "Bearer hr-token")
	historyRecorder := httptest.NewRecorder()
	(&AssessmentHistoryHandler{Store: employees, Authenticator: authenticator, ContractVersion: "contract-test"}).ServeHTTP(historyRecorder, historyRequest)
	var history struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.NewDecoder(historyRecorder.Body).Decode(&history); err != nil {
		t.Fatalf("decode history: %v", err)
	}
	if historyRecorder.Code != http.StatusOK || len(history.Data) != 1 || history.Data[0]["id"] != "REVIEW-1" {
		t.Fatalf("unexpected history: status=%d data=%#v", historyRecorder.Code, history.Data)
	}
}

func TestEmployeeHandlerRequiresAuth(t *testing.T) {
	employees, _ := newDetailStores(t)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/employees/EMP-1", nil)
	request.SetPathValue("id", "EMP-1")
	recorder := httptest.NewRecorder()
	(&EmployeeHandler{Store: employees, Authenticator: hrAuth(), ContractVersion: "contract-test"}).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
}

func TestCurrentStageAndPracticalTaskHandlers(t *testing.T) {
	employees, tasks := newDetailStores(t)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/employees/EMP-1/current-stage", nil)
	request.SetPathValue("id", "EMP-1")
	request.Header.Set("Authorization", "Bearer hr-token")
	recorder := httptest.NewRecorder()
	(&CurrentStageHandler{Employees: employees, Tasks: tasks, Authenticator: hrAuth(), ContractVersion: "contract-test"}).ServeHTTP(recorder, request)
	var currentStage struct {
		Data struct {
			Employee         map[string]any `json:"employee"`
			NextPracticeTask map[string]any `json:"nextPracticeTask"`
		} `json:"data"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&currentStage); err != nil {
		t.Fatalf("decode current stage: %v", err)
	}
	if recorder.Code != http.StatusOK || currentStage.Data.Employee["id"] != "EMP-1" || currentStage.Data.NextPracticeTask["id"] != "PT-1" {
		t.Fatalf("unexpected current stage: %#v", currentStage.Data)
	}

	taskRequest := httptest.NewRequest(http.MethodGet, "/api/v1/practical-tasks/PT-1", nil)
	taskRequest.SetPathValue("id", "PT-1")
	taskRecorder := httptest.NewRecorder()
	(&PracticalTaskHandler{Store: tasks, ContractVersion: "contract-test"}).ServeHTTP(taskRecorder, taskRequest)
	if taskRecorder.Code != http.StatusOK {
		t.Fatalf("task status = %d", taskRecorder.Code)
	}
}

func TestDetailHandlersReturnNotFound(t *testing.T) {
	employees, _ := newDetailStores(t)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/employees/EMP-404", nil)
	request.SetPathValue("id", "EMP-404")
	request.Header.Set("Authorization", "Bearer hr-token")
	recorder := httptest.NewRecorder()
	(&EmployeeHandler{Store: employees, Authenticator: hrAuth(), ContractVersion: "contract-test"}).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}
