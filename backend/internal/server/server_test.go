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
	srv := New(config.Config{
		Port:            8080,
		Version:         "test",
		Env:             "test",
		ContractVersion: "contract-test",
		AllowedOrigin:   "http://localhost:3000",
	}, store)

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
