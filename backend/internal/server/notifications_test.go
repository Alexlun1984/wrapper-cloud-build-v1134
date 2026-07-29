package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wearminsk-collab/wrapper/backend/internal/config"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func TestHRCanSendNotificationAndEmployeeCanReadIt(t *testing.T) {
	employees, err := fixture.NewEmployeeStore([]byte(`[{"id":"EMP-1","displayName":"Алексей Морозов"}]`))
	if err != nil {
		t.Fatal(err)
	}
	tasks, err := fixture.NewPracticalTaskStore([]byte(`[{"id":"PT-1","employee":{"id":"EMP-1"},"attemptNumber":1,"status":"assigned"}]`))
	if err != nil {
		t.Fatal(err)
	}
	notifications := fixture.NewNotificationStore()
	cfg := config.Config{
		Port: 8080, ContractVersion: "contract-test", AllowedOrigin: "http://localhost:3000", UploadDirectory: t.TempDir(),
		DevHRToken: "test-hr-token-123456", DevHRID: "HR-1", DevHRName: "HR",
		DevEmployeeToken: "test-employee-token-123456", DevEmployeeID: "EMP-1", DevEmployeeName: "Алексей Морозов",
	}
	srv, err := New(cfg, employees, tasks, fixture.NewPracticeWorkflow(tasks, employees), employees, nil, nil, nil, nil, nil, nil, nil, notifications, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	send := httptest.NewRequest(http.MethodPost, "/api/v1/employees/EMP-1/notifications", bytes.NewBufferString(`{"text":"Ознакомьтесь с обновлённым планом."}`))
	send.Header.Set("Authorization", "Bearer "+cfg.DevHRToken)
	sendResult := httptest.NewRecorder()
	srv.Handler.ServeHTTP(sendResult, send)
	if sendResult.Code != http.StatusCreated {
		t.Fatalf("send status = %d, body = %s", sendResult.Code, sendResult.Body.String())
	}

	list := httptest.NewRequest(http.MethodGet, "/api/v1/notifications", nil)
	list.Header.Set("Authorization", "Bearer "+cfg.DevEmployeeToken)
	listResult := httptest.NewRecorder()
	srv.Handler.ServeHTTP(listResult, list)
	if listResult.Code != http.StatusOK {
		t.Fatalf("list status = %d, body = %s", listResult.Code, listResult.Body.String())
	}
	if !strings.Contains(listResult.Body.String(), "Ознакомьтесь с обновлённым планом.") {
		t.Fatalf("notification missing: %s", listResult.Body.String())
	}
}
