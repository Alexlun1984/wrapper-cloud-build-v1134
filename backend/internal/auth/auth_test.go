package auth

import (
	"errors"
	"net/http/httptest"
	"testing"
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
