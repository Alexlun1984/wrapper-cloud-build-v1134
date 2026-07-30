package auth

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAuthenticateRequestResolvesConfiguredActor(t *testing.T) {
	authenticator := NewStaticTokenAuthenticator("test-master-token", Actor{
		ID: "MASTER-1", Role: "master", DisplayName: "Мастер-01",
	})
	request := httptest.NewRequest("POST", "/practice", nil)
	request.Header.Set("Authorization", "Bearer test-master-token")

	actor, err := AuthenticateRequest(request, authenticator)
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	if actor.ID != "MASTER-1" || actor.Role != "master" || actor.DisplayName != "Мастер-01" {
		t.Fatalf("unexpected actor: %+v", actor)
	}
}

func TestAuthenticateRequestRejectsMissingMalformedAndUnknownCredentials(t *testing.T) {
	authenticator := NewStaticTokenAuthenticator("test-master-token", Actor{ID: "MASTER-1", Role: "master"})
	tests := []struct {
		name   string
		header string
		want   error
	}{
		{name: "missing", want: ErrMissingCredentials},
		{name: "wrong scheme", header: "Basic test-master-token", want: ErrInvalidCredentials},
		{name: "missing value", header: "Bearer", want: ErrInvalidCredentials},
		{name: "extra value", header: "Bearer test-master-token extra", want: ErrInvalidCredentials},
		{name: "unknown token", header: "Bearer another-token", want: ErrInvalidCredentials},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest("POST", "/practice", nil)
			request.Header.Set("Authorization", test.header)
			_, err := AuthenticateRequest(request, authenticator)
			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestMultiAuthenticatorResolvesMasterAndHR(t *testing.T) {
	authenticator := MultiAuthenticator{
		NewStaticTokenAuthenticator("test-master-token", Actor{ID: "MASTER-1", Role: "master"}),
		NewStaticTokenAuthenticator("test-hr-token", Actor{ID: "HR-1", Role: "hr"}),
	}
	for token, want := range map[string]Actor{
		"test-master-token": {ID: "MASTER-1", Role: "master"},
		"test-hr-token":     {ID: "HR-1", Role: "hr"},
	} {
		actor, ok := authenticator.Authenticate(token)
		if !ok || actor.ID != want.ID || actor.Role != want.Role {
			t.Fatalf("token %q resolved to %+v, ok=%v", token, actor, ok)
		}
	}
	if _, ok := authenticator.Authenticate("unknown-token"); ok {
		t.Fatal("unknown token must not authenticate")
	}
}

func TestSessionManagerIssuesAndAuthenticatesCookieSession(t *testing.T) {
	manager, err := NewSessionManager(
		"test-session-signing-secret-at-least-32-chars",
		"TENANT-TEST",
		12*time.Hour,
	)
	if err != nil {
		t.Fatalf("new session manager: %v", err)
	}
	now := time.Date(2026, 7, 29, 12, 0, 0, 0, time.UTC)
	manager.now = func() time.Time { return now }
	token, expiresAt, err := manager.Issue(Actor{
		ID: "USER-1", Role: "employee", DisplayName: "Пользователь",
	})
	if err != nil {
		t.Fatalf("issue session: %v", err)
	}
	if !expiresAt.Equal(now.Add(12 * time.Hour)) {
		t.Fatalf("expires at = %s", expiresAt)
	}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/auth/session", nil)
	request.AddCookie(&http.Cookie{Name: SessionCookieName, Value: token})
	actor, err := AuthenticateRequest(request, manager)
	if err != nil {
		t.Fatalf("authenticate cookie: %v", err)
	}
	if actor.ID != "USER-1" || actor.Role != "employee" || actor.DisplayName != "Пользователь" {
		t.Fatalf("unexpected actor: %+v", actor)
	}
}

func TestSessionManagerRejectsTamperedAndExpiredSessions(t *testing.T) {
	manager, err := NewSessionManager(
		"test-session-signing-secret-at-least-32-chars",
		"TENANT-TEST",
		time.Hour,
	)
	if err != nil {
		t.Fatalf("new session manager: %v", err)
	}
	now := time.Date(2026, 7, 29, 12, 0, 0, 0, time.UTC)
	manager.now = func() time.Time { return now }
	token, _, err := manager.Issue(Actor{ID: "ADMIN-1", Role: "admin"})
	if err != nil {
		t.Fatalf("issue session: %v", err)
	}
	if _, ok := manager.Authenticate(token + "x"); ok {
		t.Fatal("tampered token must not authenticate")
	}
	manager.now = func() time.Time { return now.Add(2 * time.Hour) }
	if _, ok := manager.Authenticate(token); ok {
		t.Fatal("expired token must not authenticate")
	}
}
