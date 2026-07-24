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

func TestSkillHandlersExposeCRUDAndSeedKits(t *testing.T) {
	store := fixture.NewSkillStore(nil, nil)
	authenticator := auth.NewStaticTokenAuthenticator("hr-token", auth.Actor{ID: "HR-01", Role: "hr", DisplayName: "HR-01"})
	now := time.Date(2026, 7, 24, 16, 0, 0, 0, time.UTC)
	listHandler := &SkillsHandler{Store: store, Workflow: store, Authenticator: authenticator, ContractVersion: "v11", Now: func() time.Time { return now }}

	listRecorder := httptest.NewRecorder()
	listHandler.ServeHTTP(listRecorder, httptest.NewRequest(http.MethodGet, "/api/v1/skills", nil))
	if listRecorder.Code != http.StatusOK {
		t.Fatalf("list status=%d", listRecorder.Code)
	}

	body, _ := json.Marshal(fixture.SkillCreateInput{
		ID: "SKILL-TEST", Code: "TEST_SKILL", Title: "Тестовый навык",
		Category: "quality", Level: "basic", Criteria: []string{"Критерий"},
		EvidenceTypes: []string{"checklist"}, Position: 20, Reason: "Согласованное добавление навыка",
	})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/skills", bytes.NewReader(body))
	request.Header.Set("Authorization", "Bearer hr-token")
	recorder := httptest.NewRecorder()
	listHandler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", recorder.Code, recorder.Body.String())
	}

	detail := &SkillHandler{Store: store, Workflow: store, Authenticator: authenticator, ContractVersion: "v11", Now: func() time.Time { return now }}
	getRequest := httptest.NewRequest(http.MethodGet, "/api/v1/skills/SKILL-TEST", nil)
	getRequest.SetPathValue("id", "SKILL-TEST")
	getRecorder := httptest.NewRecorder()
	detail.ServeHTTP(getRecorder, getRequest)
	if getRecorder.Code != http.StatusOK {
		t.Fatalf("get status=%d", getRecorder.Code)
	}

	kits := &SkillKitsHandler{Store: store, ContractVersion: "v11", Now: func() time.Time { return now }}
	kitRecorder := httptest.NewRecorder()
	kits.ServeHTTP(kitRecorder, httptest.NewRequest(http.MethodGet, "/api/v1/skill-kits", nil))
	if kitRecorder.Code != http.StatusOK {
		t.Fatalf("kits status=%d", kitRecorder.Code)
	}
	var response struct {
		Data struct {
			Total int `json:"total"`
		} `json:"data"`
	}
	if err := json.Unmarshal(kitRecorder.Body.Bytes(), &response); err != nil || response.Data.Total != 5 {
		t.Fatalf("kits response=%s err=%v", kitRecorder.Body.String(), err)
	}

	archiveBody, _ := json.Marshal(fixture.SkillArchiveInput{
		Reason: "Проверка защиты связанного навыка", ExpectedVersion: 1,
	})
	archiveRequest := httptest.NewRequest(http.MethodDelete, "/api/v1/skills/SKILL-SURFACE-PREP", bytes.NewReader(archiveBody))
	archiveRequest.SetPathValue("id", "SKILL-SURFACE-PREP")
	archiveRequest.Header.Set("Authorization", "Bearer hr-token")
	archiveRecorder := httptest.NewRecorder()
	detail.ServeHTTP(archiveRecorder, archiveRequest)
	if archiveRecorder.Code != http.StatusConflict {
		t.Fatalf("archive linked skill status=%d body=%s", archiveRecorder.Code, archiveRecorder.Body.String())
	}
}
