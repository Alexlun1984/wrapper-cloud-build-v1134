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

func employeeWriteStore(t *testing.T) *fixture.EmployeeStore {
	t.Helper()
	store, err := fixture.NewEmployeeStore([]byte(`[
      {"id":"EMP-1","displayName":"Сотрудник-01","coefficient":{"current":1,"version":1,"history":[],"eligibleAfterAttestation":false,"attestation":{"status":"ready","version":1,"history":[]}}}
    ]`))
	if err != nil {
		t.Fatalf("new employee store: %v", err)
	}
	return store
}

func employeeWriteAuthenticator() auth.Authenticator {
	return auth.MultiAuthenticator{
		auth.NewStaticTokenAuthenticator("test-master-token", auth.Actor{ID: "MASTER-1", Role: "master", DisplayName: "Мастер-01"}),
		auth.NewStaticTokenAuthenticator("test-hr-token", auth.Actor{ID: "HR-1", Role: "hr", DisplayName: "HR-01"}),
	}
}

func employeeWriteRequest(t *testing.T, path, token string, body any) *http.Request {
	t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(payload))
	request.SetPathValue("id", "EMP-1")
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")
	return request
}

func TestAttestationAndCoefficientHandlersUseServerVerifiedRoles(t *testing.T) {
	store := employeeWriteStore(t)
	now := time.Date(2026, 7, 22, 19, 0, 0, 0, time.UTC)
	attestationHandler := &AttestationHandler{
		Workflow: store, Authenticator: employeeWriteAuthenticator(), ContractVersion: "contract-v0.4", Now: func() time.Time { return now },
	}
	attestationRequest := employeeWriteRequest(t, "/api/v1/employees/EMP-1/attestations", "test-master-token", map[string]any{
		"status": "passed", "score": 91, "comment": "Аттестация пройдена.", "expectedVersion": 1,
	})
	attestationRecorder := httptest.NewRecorder()
	attestationHandler.ServeHTTP(attestationRecorder, attestationRequest)
	if attestationRecorder.Code != http.StatusCreated {
		t.Fatalf("attestation status = %d, body = %s", attestationRecorder.Code, attestationRecorder.Body.String())
	}

	coefficientHandler := &CoefficientChangeHandler{
		Workflow: store, Authenticator: employeeWriteAuthenticator(), ContractVersion: "contract-v0.4", Now: func() time.Time { return now.Add(time.Minute) },
	}
	coefficientRequest := employeeWriteRequest(t, "/api/v1/employees/EMP-1/coefficient-changes", "test-hr-token", map[string]any{
		"value": 1.05, "reason": "Аттестация успешно пройдена", "expectedVersion": 1,
	})
	coefficientRecorder := httptest.NewRecorder()
	coefficientHandler.ServeHTTP(coefficientRecorder, coefficientRequest)
	if coefficientRecorder.Code != http.StatusCreated {
		t.Fatalf("coefficient status = %d, body = %s", coefficientRecorder.Code, coefficientRecorder.Body.String())
	}
	var response employeeOperationResponse
	if err := json.NewDecoder(coefficientRecorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Data.Coefficient != 1.05 || response.Data.Version != 2 {
		t.Fatalf("unexpected response: %+v", response.Data)
	}
}

func TestEmployeeWriteHandlersRejectWrongRoleAndUnknownFields(t *testing.T) {
	store := employeeWriteStore(t)
	handler := &AttestationHandler{Workflow: store, Authenticator: employeeWriteAuthenticator(), ContractVersion: "contract-v0.4"}
	wrongRole := employeeWriteRequest(t, "/api/v1/employees/EMP-1/attestations", "test-hr-token", map[string]any{
		"status": "passed", "score": 91, "comment": "", "expectedVersion": 1,
	})
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, wrongRole)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("wrong-role status = %d, body = %s", recorder.Code, recorder.Body.String())
	}

	unknownField := employeeWriteRequest(t, "/api/v1/employees/EMP-1/attestations", "test-master-token", map[string]any{
		"status": "passed", "score": 91, "comment": "", "expectedVersion": 1, "actorId": "SPOOFED",
	})
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, unknownField)
	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("unknown-field status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}
