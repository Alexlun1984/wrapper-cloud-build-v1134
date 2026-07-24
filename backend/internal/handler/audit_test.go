package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func TestAuditHandlerAllowsOnlyHR(t *testing.T) {
	store, err := fixture.NewPracticalTaskStore([]byte(`[
	  {"id":"PT-1","employee":{"id":"EMP-1"},"attemptNumber":1,"status":"closed","auditTrail":[
	    {"type":"review_created","actorId":"MASTER-1","actorRole":"master","at":"2026-07-22T11:00:00Z"}
	  ]}
	]`))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	authenticator := auth.MultiAuthenticator{
		auth.NewStaticTokenAuthenticator(testHRToken, auth.Actor{ID: "HR-1", Role: "hr", DisplayName: "HR-01"}),
		auth.NewStaticTokenAuthenticator(testMasterToken, auth.Actor{ID: "MASTER-1", Role: "master", DisplayName: "Мастер-01"}),
	}
	h := &AuditHandler{Store: store, Authenticator: authenticator, ContractVersion: "test"}

	hrRequest := httptest.NewRequest(http.MethodGet, "/api/v1/audit-events", nil)
	hrRequest.Header.Set("Authorization", "Bearer "+testHRToken)
	hrResponse := httptest.NewRecorder()
	h.ServeHTTP(hrResponse, hrRequest)
	if hrResponse.Code != http.StatusOK {
		t.Fatalf("HR status = %d", hrResponse.Code)
	}
	var body auditResponse
	if err := json.NewDecoder(hrResponse.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Data.Total != 1 {
		t.Fatalf("unexpected audit data: %+v", body.Data)
	}

	masterRequest := httptest.NewRequest(http.MethodGet, "/api/v1/audit-events", nil)
	masterRequest.Header.Set("Authorization", "Bearer "+testMasterToken)
	masterResponse := httptest.NewRecorder()
	h.ServeHTTP(masterResponse, masterRequest)
	if masterResponse.Code != http.StatusForbidden {
		t.Fatalf("master status = %d, want %d", masterResponse.Code, http.StatusForbidden)
	}
}
