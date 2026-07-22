package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wearminsk-collab/wrapper/backend/internal/config"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func TestServerRegistersEmployeesAndCORS(t *testing.T) {
	store, err := fixture.NewEmployeeStore([]byte(`[
      {"id":"EMP-1","displayName":"Сотрудник-01","branchId":"MSQ-01","risk":{"isInRiskZone":false},"coefficient":{"eligibleAfterAttestation":false}}
    ]`))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	tasks, err := fixture.NewPracticalTaskStore([]byte(`[
      {"id":"PT-1","employee":{"id":"EMP-1"},"attemptNumber":1,"status":"assigned"}
    ]`))
	if err != nil {
		t.Fatalf("new task store: %v", err)
	}
	srv := New(config.Config{
		Port:            8080,
		Version:         "test",
		Env:             "test",
		ContractVersion: "contract-test",
		AllowedOrigin:   "http://localhost:3000",
	}, store, tasks)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/employees", nil)
	rec := httptest.NewRecorder()
	srv.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if origin := rec.Header().Get("Access-Control-Allow-Origin"); origin != "http://localhost:3000" {
		t.Fatalf("origin = %q", origin)
	}
	if srv.ReadHeaderTimeout == 0 || srv.WriteTimeout == 0 {
		t.Fatal("server timeouts must be configured")
	}
}

func TestServerRegistersReadOnlyDetailRoutes(t *testing.T) {
	employees, err := fixture.NewEmployeeStore([]byte(`[
      {"id":"EMP-1","displayName":"Сотрудник-01","reviewHistory":[]}
    ]`))
	if err != nil {
		t.Fatalf("new employee store: %v", err)
	}
	tasks, err := fixture.NewPracticalTaskStore([]byte(`[
      {"id":"PT-1","employee":{"id":"EMP-1"},"attemptNumber":1,"status":"assigned"}
    ]`))
	if err != nil {
		t.Fatalf("new task store: %v", err)
	}
	srv := New(config.Config{Port: 8080, ContractVersion: "contract-test", AllowedOrigin: "http://localhost:3000"}, employees, tasks)

	for _, path := range []string{
		"/api/v1/employees/EMP-1",
		"/api/v1/employees/EMP-1/current-stage",
		"/api/v1/employees/EMP-1/assessment-history",
		"/api/v1/practical-tasks/PT-1",
	} {
		t.Run(path, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			srv.Handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d for %s", recorder.Code, path)
			}
		})
	}
}
