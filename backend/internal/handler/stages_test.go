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

func TestStagesHandlersExposeCRUDToHR(t *testing.T) {
	store := fixture.NewStageStore(nil, nil)
	authenticator := auth.NewStaticTokenAuthenticator("hr-token", auth.Actor{ID: "HR-01", Role: "hr", DisplayName: "HR-01"})
	now := time.Date(2026, 7, 24, 12, 0, 0, 0, time.UTC)
	listHandler := &StagesHandler{Store: store, Workflow: store, Authenticator: authenticator, ContractVersion: "v10", Now: func() time.Time { return now }}

	listRecorder := httptest.NewRecorder()
	listHandler.ServeHTTP(listRecorder, httptest.NewRequest(http.MethodGet, "/api/v1/stages", nil))
	if listRecorder.Code != http.StatusOK {
		t.Fatalf("list status=%d", listRecorder.Code)
	}

	body, _ := json.Marshal(fixture.StageCreateInput{
		ID: "STAGE-PRO", Code: "PRO", Title: "Профессиональный уровень",
		Position: 6, DurationDays: 30, Reason: "Согласованное добавление этапа",
	})
	createRequest := httptest.NewRequest(http.MethodPost, "/api/v1/stages", bytes.NewReader(body))
	createRequest.Header.Set("Authorization", "Bearer hr-token")
	createRecorder := httptest.NewRecorder()
	listHandler.ServeHTTP(createRecorder, createRequest)
	if createRecorder.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", createRecorder.Code, createRecorder.Body.String())
	}

	detail := &StageHandler{Store: store, Workflow: store, Authenticator: authenticator, ContractVersion: "v10", Now: func() time.Time { return now }}
	getRequest := httptest.NewRequest(http.MethodGet, "/api/v1/stages/STAGE-PRO", nil)
	getRequest.SetPathValue("id", "STAGE-PRO")
	getRecorder := httptest.NewRecorder()
	detail.ServeHTTP(getRecorder, getRequest)
	if getRecorder.Code != http.StatusOK {
		t.Fatalf("get status=%d", getRecorder.Code)
	}
}
