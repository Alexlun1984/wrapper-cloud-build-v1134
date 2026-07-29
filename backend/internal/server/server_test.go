package server

import (
	"bytes"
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
	srv, err := New(config.Config{
		Port:            8080,
		Version:         "test",
		Env:             "test",
		ContractVersion: "contract-test",
		AllowedOrigin:   "http://localhost:3000",
		UploadDirectory: t.TempDir(),
	}, store, tasks, fixture.NewPracticeWorkflow(tasks, store), store, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}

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

	blockedRequest := httptest.NewRequest(http.MethodGet, "/api/v1/employees", nil)
	blockedRequest.Header.Set("Origin", "https://untrusted.example")
	blockedRecorder := httptest.NewRecorder()
	srv.Handler.ServeHTTP(blockedRecorder, blockedRequest)
	if blockedRecorder.Code != http.StatusForbidden {
		t.Fatalf("untrusted origin status = %d, want %d", blockedRecorder.Code, http.StatusForbidden)
	}
}

func TestServerRegistersPracticeWriteRoutes(t *testing.T) {
	employees, err := fixture.NewEmployeeStore([]byte(`[
      {"id":"EMP-1","displayName":"Сотрудник-01","practice":{"status":"awaiting_review","failedChecks":0},"risk":{"isInRiskZone":false,"source":"none"},"reviewHistory":[]}
    ]`))
	if err != nil {
		t.Fatalf("new employee store: %v", err)
	}
	tasks, err := fixture.NewPracticalTaskStore([]byte(`[
      {
        "id":"PT-1","employee":{"id":"EMP-1"},"attemptNumber":1,"status":"awaiting_review",
        "evidence":[{"id":"E-1","type":"image"}],"criteria":[{"id":"safe","required":true,"passed":false}],
        "assignedReviewer":{"id":"MASTER-1","role":"master","displayName":"Мастер-01"},
        "assessments":[],"reviewHistory":[],"auditTrail":[],"currentReview":null,"version":1
      }
    ]`))
	if err != nil {
		t.Fatalf("new task store: %v", err)
	}
	srv, err := New(config.Config{
		Port: 8080, ContractVersion: "contract-v0.2", AllowedOrigin: "http://localhost:3000",
		DevMasterToken: "test-master-token", DevMasterID: "MASTER-1", DevMasterName: "Мастер-01",
		UploadDirectory: t.TempDir(),
	}, employees, tasks, fixture.NewPracticeWorkflow(tasks, employees), employees, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	body := []byte(`{"decision":"accepted","criteria":[{"id":"safe","passed":true}],"score":9,"comment":"","expectedVersion":1}`)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/practical-tasks/PT-1/reviews", bytes.NewReader(body))
	request.Header.Set("Authorization", "Bearer test-master-token")
	request.Header.Set("X-Actor-ID", "SPOOFED-ACTOR")
	recorder := httptest.NewRecorder()
	srv.Handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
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
	srv, err := New(config.Config{Port: 8080, ContractVersion: "contract-test", AllowedOrigin: "http://localhost:3000", UploadDirectory: t.TempDir()}, employees, tasks, fixture.NewPracticeWorkflow(tasks, employees), employees, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}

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

func TestServerRegistersHRLearningProgressRoute(t *testing.T) {
	employees, err := fixture.NewEmployeeStore([]byte(`[
      {"id":"EMP-TEST-002","displayName":"Сотрудник-02"}
    ]`))
	if err != nil {
		t.Fatalf("new employee store: %v", err)
	}
	tasks, err := fixture.NewPracticalTaskStore([]byte(`[
      {"id":"PT-1","employee":{"id":"EMP-TEST-002"},"attemptNumber":1,"status":"assigned"}
    ]`))
	if err != nil {
		t.Fatalf("new task store: %v", err)
	}
	cfg := config.Config{
		Port: 8080, ContractVersion: "contract-v12", AllowedOrigin: "http://localhost:3000",
		DevHRToken: "test-hr-token", DevHRID: "HR-1", DevHRName: "HR-01",
		UploadDirectory: t.TempDir(),
	}
	srv, err := New(cfg, employees, tasks, fixture.NewPracticeWorkflow(tasks, employees), employees, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/employees/EMP-TEST-002/learning-progress", nil)
	request.Header.Set("Authorization", "Bearer test-hr-token")
	recorder := httptest.NewRecorder()
	srv.Handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestServerRegistersAttestationAndCoefficientRoutes(t *testing.T) {
	employees, err := fixture.NewEmployeeStore([]byte(`[
      {"id":"EMP-1","displayName":"Сотрудник-01","coefficient":{"current":1,"version":1,"history":[],"eligibleAfterAttestation":false,"attestation":{"status":"ready","version":1,"history":[]}}}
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
	cfg := config.Config{
		Port: 8080, ContractVersion: "contract-v0.4", AllowedOrigin: "http://localhost:3000",
		DevMasterToken: "test-master-token", DevMasterID: "MASTER-1", DevMasterName: "Мастер-01",
		DevHRToken: "test-hr-token", DevHRID: "HR-1", DevHRName: "HR-01",
		UploadDirectory: t.TempDir(),
	}
	srv, err := New(cfg, employees, tasks, fixture.NewPracticeWorkflow(tasks, employees), employees, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	tests := []struct {
		path, token, body string
	}{
		{"/api/v1/employees/EMP-1/attestations", "test-master-token", `{"status":"passed","score":90,"comment":"Аттестация пройдена","expectedVersion":1}`},
		{"/api/v1/employees/EMP-1/coefficient-changes", "test-hr-token", `{"value":1.05,"reason":"Аттестация успешно пройдена","expectedVersion":1}`},
	}
	for _, test := range tests {
		request := httptest.NewRequest(http.MethodPost, test.path, bytes.NewBufferString(test.body))
		request.Header.Set("Authorization", "Bearer "+test.token)
		recorder := httptest.NewRecorder()
		srv.Handler.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusCreated {
			t.Fatalf("status = %d for %s, body = %s", recorder.Code, test.path, recorder.Body.String())
		}
	}
}

func TestServerRegistersEmployeeOnboardingRoutes(t *testing.T) {
	employees := fixture.NewEmptyEmployeeStore()
	tasks, err := fixture.NewPracticalTaskStore([]byte(`[
      {"id":"PT-1","employee":{"id":"EMP-SEED"},"attemptNumber":1,"status":"assigned"}
    ]`))
	if err != nil {
		t.Fatalf("new task store: %v", err)
	}
	cfg := config.Config{
		Port: 8080, ContractVersion: "contract-v0.5", AllowedOrigin: "http://localhost:3000",
		DevMasterToken: "test-master-token", DevMasterID: "MASTER-1", DevMasterName: "Мастер-01",
		DevHRToken: "test-hr-token", DevHRID: "HR-1", DevHRName: "HR-01",
		UploadDirectory: t.TempDir(),
	}
	srv, err := New(cfg, employees, tasks, fixture.NewPracticeWorkflow(tasks, employees), employees, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/employees", bytes.NewBufferString(
		`{"id":"EMP-2026-011","displayName":"Сотрудник-11","branchId":"MSQ-01","employmentStatus":"стажёр","jobTitle":"оклейщик","initialCoefficient":0}`,
	))
	request.Header.Set("Authorization", "Bearer test-hr-token")
	recorder := httptest.NewRecorder()
	srv.Handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("creation status = %d, body = %s", recorder.Code, recorder.Body.String())
	}

	request = httptest.NewRequest(http.MethodPost, "/api/v1/employees/EMP-2026-011/development-plan-assignments", bytes.NewBufferString(
		`{"planId":"BASE","planTitle":"Базовая программа","stageTitle":"Онбординг","plannedEndDate":"2026-08-23","position":1,"total":5,"expectedVersion":1}`,
	))
	request.Header.Set("Authorization", "Bearer test-hr-token")
	recorder = httptest.NewRecorder()
	srv.Handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("assignment status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}

func TestServerRegistersSkillCatalogRoutes(t *testing.T) {
	employees := fixture.NewEmptyEmployeeStore()
	tasks, err := fixture.NewPracticalTaskStore([]byte(`[
	  {"id":"PT-SEED","employee":{"id":"EMP-SEED"},"attemptNumber":1,"status":"closed","version":1}
	]`))
	if err != nil {
		t.Fatalf("new task store: %v", err)
	}
	cfg := config.Config{
		Port: 8080, ContractVersion: "contract-v11", AllowedOrigin: "http://localhost:3000",
		DevHRToken: "test-hr-token", DevHRID: "HR-1", DevHRName: "HR-01",
		UploadDirectory: t.TempDir(),
	}
	srv, err := New(cfg, employees, tasks, fixture.NewPracticeWorkflow(tasks, employees), employees, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}

	for _, path := range []string{"/api/v1/skills", "/api/v1/skill-kits"} {
		recorder := httptest.NewRecorder()
		srv.Handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("status = %d for %s, body = %s", recorder.Code, path, recorder.Body.String())
		}
	}

	request := httptest.NewRequest(http.MethodPost, "/api/v1/skills", bytes.NewBufferString(
		`{"id":"SKILL-SERVER-TEST","code":"SERVER_TEST","title":"Проверочный навык","description":"","category":"quality","level":"basic","criteria":["Критерий"],"evidenceTypes":["checklist"],"validityDays":0,"position":99,"reason":"Проверка маршрута каталога"}`,
	))
	request.Header.Set("Authorization", "Bearer test-hr-token")
	recorder := httptest.NewRecorder()
	srv.Handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("creation status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}

func TestServerRegistersCoefficientCatalogRoutes(t *testing.T) {
	employees := fixture.NewEmptyEmployeeStore()
	tasks, err := fixture.NewPracticalTaskStore([]byte(`[
	  {"id":"PT-SEED","employee":{"id":"EMP-SEED"},"attemptNumber":1,"status":"closed","version":1}
	]`))
	if err != nil {
		t.Fatalf("new task store: %v", err)
	}
	cfg := config.Config{
		Port: 8080, ContractVersion: "contract-v13", AllowedOrigin: "http://localhost:3000",
		DevHRToken: "test-hr-token", DevHRID: "HR-1", DevHRName: "HR-01",
		UploadDirectory: t.TempDir(),
	}
	srv, err := New(cfg, employees, tasks, fixture.NewPracticeWorkflow(tasks, employees), employees, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}

	recorder := httptest.NewRecorder()
	srv.Handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/coefficients", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", recorder.Code, recorder.Body.String())
	}

	request := httptest.NewRequest(http.MethodPatch, "/api/v1/coefficients/COEFF-105", bytes.NewBufferString(
		`{"label":"Специалист","reason":"Название согласовано заказчиком","expectedVersion":1}`,
	))
	request.Header.Set("Authorization", "Bearer test-hr-token")
	recorder = httptest.NewRecorder()
	srv.Handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("patch status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestServerRegistersLearningMaterialCatalogRoutes(t *testing.T) {
	employees := fixture.NewEmptyEmployeeStore()
	tasks, err := fixture.NewPracticalTaskStore([]byte(`[
	  {"id":"PT-SEED","employee":{"id":"EMP-SEED"},"attemptNumber":1,"status":"closed","version":1}
	]`))
	if err != nil {
		t.Fatalf("new task store: %v", err)
	}
	cfg := config.Config{
		Port: 8080, ContractVersion: "contract-v14", AllowedOrigin: "http://localhost:3000",
		UploadDirectory: t.TempDir(),
	}
	srv, err := New(cfg, employees, tasks, fixture.NewPracticeWorkflow(tasks, employees), employees, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}

	for _, path := range []string{
		"/api/v1/learning-materials?courseId=COURSE-SAFETY",
		"/api/v1/learning-materials/WRAP-SAFE-02",
	} {
		recorder := httptest.NewRecorder()
		srv.Handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("status=%d path=%s body=%s", recorder.Code, path, recorder.Body.String())
		}
	}
}
