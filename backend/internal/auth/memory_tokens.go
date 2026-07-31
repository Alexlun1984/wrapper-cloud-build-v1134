package auth

import (
	"crypto/rand"
	"encoding/base64"
	"strings"
	"sync"
)

// MemoryTokenStore issues opaque bearer tokens for short-lived actors such as
// registration approvers who signed in through Google.
type MemoryTokenStore struct {
	mu     sync.RWMutex
	tokens map[string]Actor
}

// NewMemoryTokenStore creates an empty in-memory token map.
func NewMemoryTokenStore() *MemoryTokenStore {
	return &MemoryTokenStore{tokens: make(map[string]Actor)}
}

// Issue stores actor under a new random bearer token and returns the token.
func (s *MemoryTokenStore) Issue(actor Actor) (string, error) {
	if s == nil {
		return "", ErrInvalidCredentials
	}
	if strings.TrimSpace(actor.ID) == "" || strings.TrimSpace(actor.Email) == "" {
		return "", ErrInvalidCredentials
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := "apr." + base64.RawURLEncoding.EncodeToString(raw)
	s.mu.Lock()
	s.tokens[token] = Actor{
		ID:          actor.ID,
		Role:        actor.Role,
		DisplayName: actor.DisplayName,
		Email:       strings.ToLower(strings.TrimSpace(actor.Email)),
	}
	s.mu.Unlock()
	return token, nil
}

// Authenticate resolves an opaque token previously issued by Issue.
func (s *MemoryTokenStore) Authenticate(token string) (Actor, bool) {
	if s == nil || token == "" {
		return Actor{}, false
	}
	s.mu.RLock()
	actor, ok := s.tokens[token]
	s.mu.RUnlock()
	return actor, ok
}
