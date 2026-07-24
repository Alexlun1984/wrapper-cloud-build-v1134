package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func TestCoefficientHandlersExposeSeedAndHRLabelUpdate(t *testing.T) {
	store := fixture.NewCoefficientStore(nil)
	now := time.Date(2026, 7, 24, 18, 0, 0, 0, time.UTC)
	list := &CoefficientsHandler{Store: store, ContractVersion: "v13", Source: "fixture", Now: func() time.Time { return now }}
	recorder := httptest.NewRecorder()
	list.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/coefficients", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var response struct {
		Data struct {
			Total int `json:"total"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil || response.Data.Total != 6 {
		t.Fatalf("list response=%s err=%v", recorder.Body.String(), err)
	}

	authenticator := auth.NewStaticTokenAuthenticator("hr-token", auth.Actor{ID: "HR-01", Role: "hr", DisplayName: "HR-01"})
	detail := &CoefficientHandler{
		Store: store, Workflow: store, Authenticator: authenticator,
		ContractVersion: "v13", Source: "fixture", Now: func() time.Time { return now },
	}
	body := []byte(`{"label":"Специалист","reason":"Название согласовано заказчиком","expectedVersion":1}`)
	request := httptest.NewRequest(http.MethodPatch, "/api/v1/coefficients/COEFF-105", bytes.NewReader(body))
	request.SetPathValue("id", "COEFF-105")
	request.Header.Set("Authorization", "Bearer hr-token")
	recorder = httptest.NewRecorder()
	detail.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("patch status=%d body=%s", recorder.Code, recorder.Body.String())
	}

	request = httptest.NewRequest(http.MethodPatch, "/api/v1/coefficients/COEFF-105", bytes.NewReader(body))
	request.SetPathValue("id", "COEFF-105")
	recorder = httptest.NewRecorder()
	detail.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}
