// Package ratelimit provides a tiny in-memory per-key sliding window limiter.
package ratelimit

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Limiter tracks request timestamps per key within a fixed window.
type Limiter struct {
	mu       sync.Mutex
	window   time.Duration
	maxHits  int
	hits     map[string][]time.Time
	now      func() time.Time
}

func New(window time.Duration, maxHits int) *Limiter {
	if window <= 0 {
		window = time.Minute
	}
	if maxHits <= 0 {
		maxHits = 10
	}
	return &Limiter{
		window:  window,
		maxHits: maxHits,
		hits:    map[string][]time.Time{},
		now:     time.Now,
	}
}

// Allow records a hit for key and reports whether it is within the budget.
func (l *Limiter) Allow(key string) bool {
	if l == nil {
		return true
	}
	key = strings.TrimSpace(key)
	if key == "" {
		key = "unknown"
	}
	now := l.now().UTC()
	cutoff := now.Add(-l.window)
	l.mu.Lock()
	defer l.mu.Unlock()
	current := l.hits[key]
	kept := current[:0]
	for _, stamp := range current {
		if stamp.After(cutoff) {
			kept = append(kept, stamp)
		}
	}
	if len(kept) >= l.maxHits {
		l.hits[key] = kept
		return false
	}
	l.hits[key] = append(kept, now)
	return true
}

// ClientIP extracts a best-effort client address for rate limiting.
func ClientIP(r *http.Request) string {
	if r == nil {
		return "unknown"
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	if addr := strings.TrimSpace(r.RemoteAddr); addr != "" {
		return addr
	}
	return "unknown"
}
