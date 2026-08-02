package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func newEmployeesHandler(t *testing.T) *EmployeesHandler {
	t.Helper()
	store, err := fixture.NewEmployeeStore([]byte(`[
      {"id":"EMP-1","displayName":"Сотрудник-01","branchId":"MSQ-01","assignedMaster":{"id":"MASTER-1"},"risk":{"isInRiskZone":false},"coefficient":{"eligibleAfterAttestation":false}},
      {"id":"EMP-2","displayName":"Сотрудник-02","branchId":"MSQ-02","assignedMaster":{"id":"MASTER-2"},"risk":{"isInRiskZone":true},"coefficient":{"eligibleAfterAttestation":false}}
    ]`))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	return &EmployeesHandler{
		Store: store,
		Authenticator: auth.NewStaticTokenAuthenticator("hr-token", auth.Actor{
			ID: "HR-01", Role: "hr", DisplayName: "HR-01",
		}),
		ContractVersion: "contract-test",
		Now: func() time.Time {
			return time.Date(2026, 7, 22, 9, 0, 0, 0, time.UTC)
		},
	}
}

func TestEmployeesHandlerReturnsEnvelope(t *testing.T) {
	h := newEmployeesHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/employees?scope=risk", nil)
	req.Header.Set("Authorization", "Bearer hr-token")
	req.Header.Set("X-Request-ID", "request-test")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d body=%s", rec.Code, http.StatusOK, rec.Body.String())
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

func TestEmployeesHandlerRequiresAuth(t *testing.T) {
	h := newEmployeesHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/employees", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestEmployeesHandlerScopesMasterAssignments(t *testing.T) {
	h := newEmployeesHandler(t)
	h.Authenticator = auth.NewStaticTokenAuthenticator("master-token", auth.Actor{
		ID: "MASTER-1", Role: "master", DisplayName: "Мастер-01",
	})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/employees", nil)
	req.Header.Set("Authorization", "Bearer master-token")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Data struct {
			Items []map[string]any `json:"items"`
			Total int              `json:"total"`
		} `json:"data"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Data.Total != 1 || body.Data.Items[0]["id"] != "EMP-1" {
		t.Fatalf("unexpected scoped list: %#v", body.Data)
	}
}

func TestEmployeesHandlerScopesEmployeeMentorAssignments(t *testing.T) {
	store, err := fixture.NewEmployeeStore([]byte(`[
	  {"id":"EMP-MENTOR","displayName":"Наставник","isMentor":true,"menteeIds":["EMP-1"],"risk":{"isInRiskZone":false},"coefficient":{"eligibleAfterAttestation":false}},
	  {"id":"EMP-1","displayName":"Сотрудник-01","assignedMaster":{"id":"EMP-MENTOR"},"risk":{"isInRiskZone":false},"coefficient":{"eligibleAfterAttestation":false}},
	  {"id":"EMP-2","displayName":"Сотрудник-02","assignedMaster":{"id":"OTHER"},"risk":{"isInRiskZone":false},"coefficient":{"eligibleAfterAttestation":false}}
	]`))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	h := &EmployeesHandler{
		Store: store,
		Authenticator: auth.NewStaticTokenAuthenticator("mentor-token", auth.Actor{
			ID: "EMP-MENTOR", Role: fixture.RoleEmployee, DisplayName: "Наставник",
		}),
		ContractVersion: "contract-test",
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/employees", nil)
	req.Header.Set("Authorization", "Bearer mentor-token")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Data struct {
			Items []map[string]any `json:"items"`
			Total int              `json:"total"`
		} `json:"data"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Data.Total != 2 {
		t.Fatalf("mentor scoped total = %d, want self plus one mentee", body.Data.Total)
	}
}

func TestEmployeesHandlerRejectsUnknownScope(t *testing.T) {
	h := newEmployeesHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/employees?scope=unknown", nil)
	req.Header.Set("Authorization", "Bearer hr-token")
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
	req := httptest.NewRequest(http.MethodPut, "/api/v1/employees", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func TestValidateRegistrationInvite(t *testing.T) {
	if err := validateRegistrationInvite("", "", "development"); err != nil {
		t.Fatalf("open development should allow empty invite: %v", err)
	}
	if err := validateRegistrationInvite("bad", "secret", "development"); err == nil {
		t.Fatal("wrong invite should fail")
	}
	if err := validateRegistrationInvite("secret", "secret", "development"); err != nil {
		t.Fatalf("matching invite should pass: %v", err)
	}
	if err := validateRegistrationInvite("secret", "", "pilot"); err == nil {
		t.Fatal("pilot without configured invite should reject")
	}
}

func TestRegistrationsHandlerRejectsWrongInvite(t *testing.T) {
	students := fixture.NewStudentStore(nil)
	store := fixture.NewRegistrationStore(students, nil)
	h := &RegistrationsHandler{
		Service: store, InviteCode: "invite-ok", Env: "development", PublicCreate: true,
		ContractVersion: "contract-test",
	}
	body := `{"email":"new@example.com","fullName":"Новый Студент","password":"Student8","inviteCode":"wrong"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestRegistrationsHandlerAcceptsInvite(t *testing.T) {
	students := fixture.NewStudentStore(nil)
	store := fixture.NewRegistrationStore(students, nil)
	h := &RegistrationsHandler{
		Service: store, InviteCode: "invite-ok", Env: "development", PublicCreate: true,
		ContractVersion: "contract-test",
	}
	body := `{"email":"new@example.com","fullName":"Новый Студент","password":"Student8","inviteCode":"invite-ok"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}
