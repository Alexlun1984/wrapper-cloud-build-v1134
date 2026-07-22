package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealthHandlerOK(t *testing.T) {
	fixedTime := time.Date(2026, 7, 22, 9, 0, 0, 0, time.UTC)
	h := &HealthHandler{Version: "0.2.0", Env: "test", Now: func() time.Time { return fixedTime }}
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var body HealthResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Status != "ok" || body.Version != "0.2.0" || body.Timestamp != "2026-07-22T09:00:00Z" {
		t.Fatalf("unexpected body: %+v", body)
	}
}

func TestHealthHandlerMethodNotAllowed(t *testing.T) {
	h := &HealthHandler{}
	req := httptest.NewRequest(http.MethodPost, "/health", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
