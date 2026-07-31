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

func TestGoogleAuthAutoApprovesAllowlistedEmail(t *testing.T) {
	students := fixture.NewStudentStore(nil)
	registrations := fixture.NewRegistrationStore(students, nil)
	tokens := auth.NewMemoryTokenStore()
	handler := &GoogleAuthHandler{
		Registrations:  registrations,
		ApproverEmails: []string{fixture.DefaultRegistrationApproverEmail},
		Tokens:         tokens,
		Env:            "development",
		ContractVersion: "test",
		Source:         "fixture",
		Now:            func() time.Time { return time.Date(2026, 7, 31, 21, 0, 0, 0, time.UTC) },
	}

	body := `{"devProfile":{"email":"marsianinp6@gmail.com","fullName":"Pavel"}}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/google", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var payload googleAuthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Data.Status != fixture.RegistrationStatusApproved || payload.Data.AccessToken == "" {
		t.Fatalf("expected approved approver session, got %+v", payload.Data)
	}
	if payload.Data.User == nil || !payload.Data.User.IsApprover {
		t.Fatalf("expected isApprover user, got %+v", payload.Data.User)
	}
	actor, ok := tokens.Authenticate(payload.Data.AccessToken)
	if !ok || actor.Email != fixture.DefaultRegistrationApproverEmail {
		t.Fatalf("token actor: %+v ok=%v", actor, ok)
	}

	stranger := `{"devProfile":{"email":"stranger@gmail.com","fullName":"Other"}}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/google", strings.NewReader(stranger))
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)
	var pending googleAuthResponse
	_ = json.Unmarshal(rec2.Body.Bytes(), &pending)
	if pending.Data.Status != fixture.RegistrationStatusPending || pending.Data.AccessToken != "" {
		t.Fatalf("stranger must stay pending, got %+v", pending.Data)
	}
}
