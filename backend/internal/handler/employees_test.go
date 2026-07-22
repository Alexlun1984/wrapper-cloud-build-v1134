package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func newEmployeesHandler(t *testing.T) *EmployeesHandler {
	t.Helper()
	store, err := fixture.NewEmployeeStore([]byte(`[
      {"id":"EMP-1","displayName":"Сотрудник-01","branchId":"MSQ-01","risk":{"isInRiskZone":false},"coefficient":{"eligibleAfterAttestation":false}},
      {"id":"EMP-2","displayName":"Сотрудник-02","branchId":"MSQ-02","risk":{"isInRiskZone":true},"coefficient":{"eligibleAfterAttestation":false}}
    ]`))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	return &EmployeesHandler{
		Store:           store,
		ContractVersion: "contract-test",
		Now: func() time.Time {
			return time.Date(2026, 7, 22, 9, 0, 0, 0, time.UTC)
		},
	}
}

func TestEmployeesHandlerReturnsEnvelope(t *testing.T) {
	h := newEmployeesHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/employees?scope=risk", nil)
	req.Header.Set("X-Request-ID", "request-test")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var body struct {
		Data struct {
			Items   []map[string]any        `json:"items"`
			Total   int                     `json:"total"`
			Summary fixture.EmployeeSummary `json:"summary"`
		} `json:"data"`
		Meta responseMeta `json:"meta"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(body.Data.Items) != 1 || body.Data.Items[0]["id"] != "EMP-2" {
		t.Fatalf("unexpected employees: %#v", body.Data.Items)
	}
	if body.Data.Total != 1 || body.Data.Summary.Total != 2 {
		t.Fatalf("unexpected data summary: %+v", body.Data)
	}
	if body.Meta.RequestID != "request-test" || body.Meta.Source != "fixture" {
		t.Fatalf("unexpected meta: %+v", body.Meta)
	}
}

func TestEmployeesHandlerRejectsUnknownScope(t *testing.T) {
	h := newEmployeesHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/employees?scope=unknown", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	var body errorResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Error.Code != "validation_error" {
		t.Fatalf("code = %q", body.Error.Code)
	}
}

func TestEmployeesHandlerMethodNotAllowed(t *testing.T) {
	h := newEmployeesHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/employees", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
