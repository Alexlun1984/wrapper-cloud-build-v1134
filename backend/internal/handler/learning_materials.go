package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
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
type learningMaterialOperationResponse struct {
	Data fixture.LearningMaterialOperationResult `json:"data"`
	Meta responseMeta                            `json:"meta"`
}

type LearningMaterialsHandler struct {
	Store           LearningMaterialRepository
	Workflow        LearningMaterialWorkflow
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *LearningMaterialsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		includeArchived, _ := strconv.ParseBool(r.URL.Query().Get("includeArchived"))
		items, err := h.Store.ListLearningMaterials(fixture.LearningMaterialFilter{
			Query: r.URL.Query().Get("query"), CourseID: r.URL.Query().Get("courseId"),
			Category: r.URL.Query().Get("category"), MaterialType: r.URL.Query().Get("materialType"),
			IncludeArchived: includeArchived,
		})
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusOK, learningMaterialListResponse{
			Data: learningMaterialListData{Items: items, Total: len(items)},
			Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
		})
	case http.MethodPost:
		actor, err := authenticatedReviewActor(r, h.Authenticator)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		var input fixture.LearningMaterialCreateInput
		if err := decodeWriteBody(w, r, &input); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
			return
		}
		result, err := h.Workflow.CreateLearningMaterial(input, actor, currentTime(h.Now))
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusCreated, learningMaterialOperationResponse{Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

type LearningMaterialHandler struct {
	Store           LearningMaterialRepository
	Workflow        LearningMaterialWorkflow
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *LearningMaterialHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	switch r.Method {
	case http.MethodGet:
		item, ok, err := h.Store.GetLearningMaterial(id)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		if !ok {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "not_found", Message: "Учебный материал не найден."})
			return
		}
		writeJSON(w, http.StatusOK, learningMaterialResponse{Data: item, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	case http.MethodPatch:
		actor, err := authenticatedReviewActor(r, h.Authenticator)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		var input fixture.LearningMaterialUpdateInput
		if err := decodeWriteBody(w, r, &input); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
			return
		}
		result, err := h.Workflow.UpdateLearningMaterial(id, input, actor, currentTime(h.Now))
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusOK, learningMaterialOperationResponse{Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	case http.MethodDelete:
		actor, err := authenticatedReviewActor(r, h.Authenticator)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		var input fixture.LearningMaterialArchiveInput
		if err := decodeWriteBody(w, r, &input); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
			return
		}
		result, err := h.Workflow.ArchiveLearningMaterial(id, input, actor, currentTime(h.Now))
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusOK, learningMaterialOperationResponse{Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPatch+", "+http.MethodDelete)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
