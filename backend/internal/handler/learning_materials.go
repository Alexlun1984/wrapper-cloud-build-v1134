package handler

import (
	"net/http"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

type learningMaterialListData struct {
	Items []fixture.LearningMaterial `json:"items"`
	Total int                        `json:"total"`
}

type learningMaterialListResponse struct {
	Data learningMaterialListData `json:"data"`
	Meta responseMeta             `json:"meta"`
}

type learningMaterialResponse struct {
	Data fixture.LearningMaterial `json:"data"`
	Meta responseMeta             `json:"meta"`
}

type LearningMaterialsHandler struct {
	Store           LearningMaterialRepository
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *LearningMaterialsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowGet(w, r) {
		return
	}
	items, err := h.Store.ListLearningMaterials(fixture.LearningMaterialFilter{
		Query: r.URL.Query().Get("query"), CourseID: r.URL.Query().Get("courseId"),
		Category: r.URL.Query().Get("category"), MaterialType: r.URL.Query().Get("materialType"),
	})
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	writeJSON(w, http.StatusOK, learningMaterialListResponse{
		Data: learningMaterialListData{Items: items, Total: len(items)},
		Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
	})
}

type LearningMaterialHandler struct {
	Store           LearningMaterialRepository
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *LearningMaterialHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowGet(w, r) {
		return
	}
	item, ok, err := h.Store.GetLearningMaterial(r.PathValue("id"))
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	if !ok {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
			Code: "not_found", Message: "Учебный материал не найден.",
		})
		return
	}
	writeJSON(w, http.StatusOK, learningMaterialResponse{
		Data: item, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
	})
}
