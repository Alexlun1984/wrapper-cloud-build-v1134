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

func TestAuditHandlerScopesAdminEventsAwayFromHR(t *testing.T) {
	store, err := fixture.NewPracticalTaskStore([]byte(`[
	  {"id":"PT-1","employee":{"id":"EMP-1"},"attemptNumber":1,"status":"closed","auditTrail":[
	    {"type":"review_created","actorId":"MASTER-1","actorRole":"master","at":"2026-07-22T11:00:00Z"}
	  ]}
	]`))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	store.AppendAuditEvent(fixture.AuditEvent{
		EventID: "evt-user", EntityType: "user_account", EntityID: "USER-1",
		Action: "user_created", Actor: fixture.AuditActor{ID: "ADMIN-1", Role: "admin"},
		OccurredAt: "2026-07-22T12:00:00Z", Metadata: map[string]any{},
	})
	store.AppendAuditEvent(fixture.AuditEvent{
		EventID: "evt-news", EntityType: "news_item", EntityID: "NEWS-1",
		Action: "news_item_created", Actor: fixture.AuditActor{ID: "ADMIN-1", Role: "admin"},
		OccurredAt: "2026-07-22T12:30:00Z", Metadata: map[string]any{},
	})
	const adminToken = "test-admin-token"
	authenticator := auth.MultiAuthenticator{
		auth.NewStaticTokenAuthenticator(testHRToken, auth.Actor{ID: "HR-1", Role: "hr", DisplayName: "HR-01"}),
		auth.NewStaticTokenAuthenticator(adminToken, auth.Actor{ID: "ADMIN-1", Role: "admin", DisplayName: "Админ"}),
	}
	h := &AuditHandler{Store: store, Authenticator: authenticator, ContractVersion: "test"}

	hrRequest := httptest.NewRequest(http.MethodGet, "/api/v1/audit-events?limit=50", nil)
	hrRequest.Header.Set("Authorization", "Bearer "+testHRToken)
	hrResponse := httptest.NewRecorder()
	h.ServeHTTP(hrResponse, hrRequest)
	if hrResponse.Code != http.StatusOK {
		t.Fatalf("HR status = %d body=%s", hrResponse.Code, hrResponse.Body.String())
	}
	var hrBody auditResponse
	if err := json.NewDecoder(hrResponse.Body).Decode(&hrBody); err != nil {
		t.Fatalf("decode HR: %v", err)
	}
	if hrBody.Data.Total != 1 || hrBody.Data.Items[0].Action != "review_created" {
		t.Fatalf("HR should see only operational events, got %+v", hrBody.Data)
	}

	adminRequest := httptest.NewRequest(http.MethodGet, "/api/v1/audit-events?limit=50", nil)
	adminRequest.Header.Set("Authorization", "Bearer "+adminToken)
	adminResponse := httptest.NewRecorder()
	h.ServeHTTP(adminResponse, adminRequest)
	if adminResponse.Code != http.StatusOK {
		t.Fatalf("admin status = %d", adminResponse.Code)
	}
	var adminBody auditResponse
	if err := json.NewDecoder(adminResponse.Body).Decode(&adminBody); err != nil {
		t.Fatalf("decode admin: %v", err)
	}
	if adminBody.Data.Total != 3 {
		t.Fatalf("admin should see full journal, got %+v", adminBody.Data)
	}
}

