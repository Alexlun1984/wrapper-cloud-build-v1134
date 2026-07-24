package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

type stageListData struct {
	Items []fixture.DevelopmentStage `json:"items"`
	Total int                        `json:"total"`
}

type stageListResponse struct {
	Data stageListData `json:"data"`
	Meta responseMeta  `json:"meta"`
}

type stageResponse struct {
	Data fixture.DevelopmentStage `json:"data"`
	Meta responseMeta             `json:"meta"`
}

type stageOperationResponse struct {
	Data fixture.StageOperationResult `json:"data"`
	Meta responseMeta                 `json:"meta"`
}

type StagesHandler struct {
	Store           StageRepository
	Workflow        StageWorkflow
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *StagesHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		includeArchived, _ := strconv.ParseBool(r.URL.Query().Get("includeArchived"))
		items, err := h.Store.ListStages(includeArchived)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusOK, stageListResponse{
			Data: stageListData{Items: items, Total: len(items)},
			Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
		})
	case http.MethodPost:
		actor, err := authenticatedReviewActor(r, h.Authenticator)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		var input fixture.StageCreateInput
		if err := decodeWriteBody(w, r, &input); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
			return
		}
		result, err := h.Workflow.CreateStage(input, actor, currentTime(h.Now))
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusCreated, stageOperationResponse{Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

type StageHandler struct {
	Store           StageRepository
	Workflow        StageWorkflow
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *StageHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	switch r.Method {
	case http.MethodGet:
		stage, ok, err := h.Store.GetStage(id)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		if !ok {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "not_found", Message: "Этап не найден."})
			return
		}
		writeJSON(w, http.StatusOK, stageResponse{Data: stage, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	case http.MethodPatch:
		actor, err := authenticatedReviewActor(r, h.Authenticator)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		var input fixture.StageUpdateInput
		if err := decodeWriteBody(w, r, &input); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
			return
		}
		result, err := h.Workflow.UpdateStage(id, input, actor, currentTime(h.Now))
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusOK, stageOperationResponse{Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	case http.MethodDelete:
		actor, err := authenticatedReviewActor(r, h.Authenticator)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		var input fixture.StageArchiveInput
		if err := decodeWriteBody(w, r, &input); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
			return
		}
		result, err := h.Workflow.ArchiveStage(id, input, actor, currentTime(h.Now))
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusOK, stageOperationResponse{Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPatch+", "+http.MethodDelete)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
