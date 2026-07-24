package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func TestLearningMaterialHandlersExposeFilteredListAndDetail(t *testing.T) {
	store := fixture.NewLearningMaterialStore()
	list := &LearningMaterialsHandler{Store: store, ContractVersion: "v14", Source: "fixture"}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/learning-materials?courseId=COURSE-SAFETY&query=алгоритм", nil)
	list.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"total":1`) {
		t.Fatalf("list status=%d body=%s", recorder.Code, recorder.Body.String())
	}

	detail := &LearningMaterialHandler{Store: store, ContractVersion: "v14", Source: "fixture"}
	recorder = httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodGet, "/api/v1/learning-materials/COURSE-SAFETY-MAT-02", nil)
	request.SetPathValue("id", "COURSE-SAFETY-MAT-02")
	detail.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"sourceMaterialKey":"04-safety:002"`) {
		t.Fatalf("detail status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}
