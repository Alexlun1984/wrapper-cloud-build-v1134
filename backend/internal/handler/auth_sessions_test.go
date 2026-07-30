package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

type credentialStub struct {
	account fixture.UserAccount
	ok      bool
}

func (stub credentialStub) AuthenticateCredentials(email, password string) (fixture.UserAccount, bool, error) {
	if !stub.ok || email != stub.account.Email || password != "StrongPilot2026!" {
		return fixture.UserAccount{}, false, nil
	}
	return stub.account, true, nil
}

func TestLoginAndSessionHandlersUseHttpOnlyCookie(t *testing.T) {
	account := fixture.UserAccount{
		ID: "ADMIN-1", Email: "admin@example.test", Role: fixture.RoleAdmin,
		DisplayName: "Администратор", Status: fixture.UserStatusActive, Version: 1,
	}
	sessions, err := auth.NewSessionManager(
		"test-session-signing-secret-at-least-32-chars",
		"TENANT-TEST",
		time.Hour,
	)
	if err != nil {
		t.Fatalf("new session manager: %v", err)
	}
	login := &LoginHandler{
		Credentials: credentialStub{account: account, ok: true},
		Sessions:    sessions, ContractVersion: "contract-test", Source: "duckdb",
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
		bytes.NewBufferString(`{"email":"admin@example.test","password":"StrongPilot2026!"}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	login.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("login status = %d, body=%s", recorder.Code, recorder.Body.String())
	}
	response := recorder.Result()
	cookies := response.Cookies()
	if len(cookies) != 1 || cookies[0].Name != auth.SessionCookieName || !cookies[0].HttpOnly {
		t.Fatalf("unexpected session cookies: %+v", cookies)
	}
	if bytes.Contains(recorder.Body.Bytes(), []byte(cookies[0].Value)) {
		t.Fatal("session token must not be exposed in the response body")
	}

	users := fixture.NewUserStoreWithAccounts([]fixture.UserAccount{account}, nil)
	session := &SessionHandler{
		Users: users, Authenticator: sessions,
		ContractVersion: "contract-test", Source: "duckdb",
	}
	sessionRequest := httptest.NewRequest(http.MethodGet, "/api/v1/auth/session", nil)
	sessionRequest.AddCookie(cookies[0])
	sessionRecorder := httptest.NewRecorder()
	session.ServeHTTP(sessionRecorder, sessionRequest)
	if sessionRecorder.Code != http.StatusOK {
		t.Fatalf("session status = %d, body=%s", sessionRecorder.Code, sessionRecorder.Body.String())
	}
}

func TestLoginHandlerDoesNotRevealUnknownAccount(t *testing.T) {
	sessions, err := auth.NewSessionManager(
		"test-session-signing-secret-at-least-32-chars",
		"TENANT-TEST",
		time.Hour,
	)
	if err != nil {
		t.Fatalf("new session manager: %v", err)
	}
	login := &LoginHandler{
		Credentials: credentialStub{}, Sessions: sessions,
		ContractVersion: "contract-test", Source: "duckdb",
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
		bytes.NewBufferString(`{"email":"missing@example.test","password":"WrongPassword1!"}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	login.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("login status = %d, want 401; body=%s", recorder.Code, recorder.Body.String())
	}
}
