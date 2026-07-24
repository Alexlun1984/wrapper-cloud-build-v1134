package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

type teamListData struct {
	Items []fixture.Team `json:"items"`
	Total int            `json:"total"`
}

type teamListResponse struct {
	Data teamListData `json:"data"`
	Meta responseMeta `json:"meta"`
}

type teamResponse struct {
	Data fixture.Team `json:"data"`
	Meta responseMeta `json:"meta"`
}

type teamOperationResponse struct {
	Data fixture.TeamOperationResult `json:"data"`
	Meta responseMeta                `json:"meta"`
}

type TeamsHandler struct {
	Store           TeamRepository
	Workflow        TeamWorkflow
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *TeamsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		includeArchived, _ := strconv.ParseBool(r.URL.Query().Get("includeArchived"))
		items, err := h.Store.ListTeams(includeArchived)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusOK, teamListResponse{
			Data: teamListData{Items: items, Total: len(items)},
			Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
		})
	case http.MethodPost:
		actor, err := authenticatedReviewActor(r, h.Authenticator)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		var input fixture.TeamCreateInput
		if err := decodeWriteBody(w, r, &input); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
			return
		}
		result, err := h.Workflow.CreateTeam(input, actor, currentTime(h.Now))
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusCreated, teamOperationResponse{Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

type TeamHandler struct {
	Store           TeamRepository
	Workflow        TeamWorkflow
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *TeamHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	switch r.Method {
	case http.MethodGet:
		team, ok, err := h.Store.GetTeam(id)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		if !ok {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "not_found", Message: "Команда не найдена."})
			return
		}
		writeJSON(w, http.StatusOK, teamResponse{Data: team, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	case http.MethodPatch:
		actor, err := authenticatedReviewActor(r, h.Authenticator)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		var input fixture.TeamUpdateInput
		if err := decodeWriteBody(w, r, &input); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
			return
		}
		result, err := h.Workflow.UpdateTeam(id, input, actor, currentTime(h.Now))
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusOK, teamOperationResponse{Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	case http.MethodDelete:
		actor, err := authenticatedReviewActor(r, h.Authenticator)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		var input fixture.TeamArchiveInput
		if err := decodeWriteBody(w, r, &input); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
			return
		}
		result, err := h.Workflow.ArchiveTeam(id, input, actor, currentTime(h.Now))
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusOK, teamOperationResponse{Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPatch+", "+http.MethodDelete)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
