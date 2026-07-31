// Package auth resolves a trusted application actor from request credentials.
package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const SessionCookieName = "wrapper_session"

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
	Email       string
}

// Authenticator verifies an opaque bearer token and resolves its actor.
type Authenticator interface {
	Authenticate(token string) (Actor, bool)
}

type sessionClaims struct {
	Version     int    `json:"v"`
	TenantID    string `json:"tenantId"`
	SessionID   string `json:"sessionId"`
	ActorID     string `json:"actorId"`
	Role        string `json:"role"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email,omitempty"`
	IssuedAt    int64  `json:"issuedAt"`
	ExpiresAt   int64  `json:"expiresAt"`
}

// SessionManager issues and verifies short-lived, HMAC-signed application sessions.
// The token is transported in an HttpOnly cookie and never needs to be exposed to
// frontend JavaScript.
type SessionManager struct {
	secret   []byte
	tenantID string
	ttl      time.Duration
	now      func() time.Time
}

func NewSessionManager(secret, tenantID string, ttl time.Duration) (*SessionManager, error) {
	if len(secret) < 32 {
		return nil, fmt.Errorf("session signing secret must contain at least 32 characters")
	}
	if strings.TrimSpace(tenantID) == "" {
		return nil, fmt.Errorf("session tenant id must not be empty")
	}
	if ttl < 15*time.Minute || ttl > 7*24*time.Hour {
		return nil, fmt.Errorf("session ttl must be between 15m and 168h")
	}
	return &SessionManager{
		secret: []byte(secret), tenantID: strings.TrimSpace(tenantID), ttl: ttl,
		now: time.Now,
	}, nil
}

func (m *SessionManager) Issue(actor Actor) (string, time.Time, error) {
	if m == nil || strings.TrimSpace(actor.ID) == "" || strings.TrimSpace(actor.Role) == "" {
		return "", time.Time{}, ErrInvalidCredentials
	}
	nonce := make([]byte, 18)
	if _, err := rand.Read(nonce); err != nil {
		return "", time.Time{}, fmt.Errorf("generate session id: %w", err)
	}
	now := m.now().UTC()
	expiresAt := now.Add(m.ttl)
	claims := sessionClaims{
		Version: 1, TenantID: m.tenantID,
		SessionID: base64.RawURLEncoding.EncodeToString(nonce),
		ActorID:   actor.ID, Role: actor.Role, DisplayName: actor.DisplayName,
		Email: strings.ToLower(strings.TrimSpace(actor.Email)),
		IssuedAt: now.Unix(), ExpiresAt: expiresAt.Unix(),
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("encode session: %w", err)
	}
	encodedPayload := base64.RawURLEncoding.EncodeToString(payload)
	signature := m.sign(encodedPayload)
	return "v1." + encodedPayload + "." + base64.RawURLEncoding.EncodeToString(signature), expiresAt, nil
}

func (m *SessionManager) Authenticate(token string) (Actor, bool) {
	if m == nil || len(token) < 32 || len(token) > 4096 {
		return Actor{}, false
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[0] != "v1" {
		return Actor{}, false
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(signature, m.sign(parts[1])) {
		return Actor{}, false
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Actor{}, false
	}
	var claims sessionClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return Actor{}, false
	}
	now := m.now().UTC().Unix()
	if claims.Version != 1 ||
		claims.TenantID != m.tenantID ||
		claims.SessionID == "" ||
		strings.TrimSpace(claims.ActorID) == "" ||
		strings.TrimSpace(claims.Role) == "" ||
		claims.IssuedAt > now+60 ||
		claims.ExpiresAt <= now {
		return Actor{}, false
	}
	return Actor{
		ID: claims.ActorID, Role: claims.Role, DisplayName: claims.DisplayName,
		Email: strings.ToLower(strings.TrimSpace(claims.Email)),
	}, true
}

func (m *SessionManager) sign(payload string) []byte {
	mac := hmac.New(sha256.New, m.secret)
	_, _ = mac.Write([]byte("v1." + payload))
	return mac.Sum(nil)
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
	token := ""
	if header != "" {
		parts := strings.Fields(header)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
			return Actor{}, ErrInvalidCredentials
		}
		token = parts[1]
	} else if cookie, err := r.Cookie(SessionCookieName); err == nil {
		token = strings.TrimSpace(cookie.Value)
	}
	if token == "" {
		return Actor{}, ErrMissingCredentials
	}
	if authenticator == nil {
		return Actor{}, ErrInvalidCredentials
	}
	actor, ok := authenticator.Authenticate(token)
	if !ok {
		return Actor{}, ErrInvalidCredentials
	}
	return actor, nil
}
