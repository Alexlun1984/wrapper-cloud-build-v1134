package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func TestEmployeeLearningProgressHandlerIsHRReadOnly(t *testing.T) {
	store, err := fixture.NewEmployeeStore([]byte(`[{"id":"EMP-TEST-002","displayName":"Сотрудник-02"}]`))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	authenticator := auth.MultiAuthenticator{
		auth.NewStaticTokenAuthenticator("hr-token", auth.Actor{ID: "HR-01", Role: "hr", DisplayName: "HR-01"}),
		auth.NewStaticTokenAuthenticator("master-token", auth.Actor{ID: "MASTER-01", Role: "master", DisplayName: "Мастер-01"}),
	}
	handler := &EmployeeLearningProgressHandler{
		Store: store, Authenticator: authenticator, ContractVersion: "v12", Source: "fixture",
	}

	request := httptest.NewRequest(http.MethodGet, "/api/v1/employees/EMP-TEST-002/learning-progress", nil)
	request.SetPathValue("id", "EMP-TEST-002")
	request.Header.Set("Authorization", "Bearer hr-token")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("HR status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var response struct {
		Data fixture.EmployeeLearningProgress `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Data.EmployeeID != "EMP-TEST-002" || response.Data.Summary.TotalLessons != 9 {
		t.Fatalf("unexpected response: %+v", response.Data)
	}

	masterRequest := httptest.NewRequest(http.MethodGet, "/api/v1/employees/EMP-TEST-002/learning-progress", nil)
	masterRequest.SetPathValue("id", "EMP-TEST-002")
	masterRequest.Header.Set("Authorization", "Bearer master-token")
	masterRecorder := httptest.NewRecorder()
	handler.ServeHTTP(masterRecorder, masterRequest)
	if masterRecorder.Code != http.StatusForbidden {
		t.Fatalf("master status=%d body=%s", masterRecorder.Code, masterRecorder.Body.String())
	}

	postRequest := httptest.NewRequest(http.MethodPost, "/api/v1/employees/EMP-TEST-002/learning-progress", nil)
	postRecorder := httptest.NewRecorder()
	handler.ServeHTTP(postRecorder, postRequest)
	if postRecorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status=%d", postRecorder.Code)
	}
}
