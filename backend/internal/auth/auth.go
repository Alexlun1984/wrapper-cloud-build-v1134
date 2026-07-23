// Package auth resolves a trusted application actor from request credentials.
package auth

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"
)

var (
	// ErrMissingCredentials means that the request did not contain an Authorization header.
	ErrMissingCredentials = errors.New("authorization credentials are missing")
	// ErrInvalidCredentials intentionally covers every malformed or unknown credential.
	ErrInvalidCredentials = errors.New("authorization credentials are invalid")
)

// Actor is the server-verified identity used by authorization and audit records.
type Actor struct {
	ID          string
	Role        string
	DisplayName string
}

// Authenticator verifies an opaque bearer token and resolves its actor.
type Authenticator interface {
	Authenticate(token string) (Actor, bool)
}

// MultiAuthenticator resolves a token against a small set of trusted adapters.
// It is used only by the development static-token mode; production uses one IdP adapter.
type MultiAuthenticator []Authenticator

func (authenticators MultiAuthenticator) Authenticate(token string) (Actor, bool) {
	for _, authenticator := range authenticators {
		if authenticator == nil {
			continue
		}
		if actor, ok := authenticator.Authenticate(token); ok {
			return actor, true
		}
	}
	return Actor{}, false
}

// StaticTokenAuthenticator is a development adapter for one configured master.
// Production deployments must replace it with a trusted identity provider.
type StaticTokenAuthenticator struct {
	tokenHash [sha256.Size]byte
	actor     Actor
}

// NewStaticTokenAuthenticator creates a development token verifier.
func NewStaticTokenAuthenticator(token string, actor Actor) *StaticTokenAuthenticator {
	return &StaticTokenAuthenticator{
		tokenHash: sha256.Sum256([]byte(token)),
		actor:     actor,
	}
}

// Authenticate compares fixed-size hashes to avoid leaking the configured token length.
func (a *StaticTokenAuthenticator) Authenticate(token string) (Actor, bool) {
	if a == nil || token == "" {
		return Actor{}, false
	}
	candidateHash := sha256.Sum256([]byte(token))
	if subtle.ConstantTimeCompare(candidateHash[:], a.tokenHash[:]) != 1 {
		return Actor{}, false
	}
	return a.actor, true
}

// AuthenticateRequest parses RFC 6750-style Bearer credentials and verifies the token.
func AuthenticateRequest(r *http.Request, authenticator Authenticator) (Actor, error) {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if header == "" {
		return Actor{}, ErrMissingCredentials
	}
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" || authenticator == nil {
		return Actor{}, ErrInvalidCredentials
	}
	actor, ok := authenticator.Authenticate(parts[1])
	if !ok {
		return Actor{}, ErrInvalidCredentials
	}
	return actor, nil
}
