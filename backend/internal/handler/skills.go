package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

type skillListData struct {
	Items []fixture.Skill `json:"items"`
	Total int             `json:"total"`
}

type skillListResponse struct {
	Data skillListData `json:"data"`
	Meta responseMeta  `json:"meta"`
}

type skillResponse struct {
	Data fixture.Skill `json:"data"`
	Meta responseMeta  `json:"meta"`
}

type skillOperationResponse struct {
	Data fixture.SkillOperationResult `json:"data"`
	Meta responseMeta                 `json:"meta"`
}

type skillKitListData struct {
	Items []fixture.SkillKit `json:"items"`
	Total int                `json:"total"`
}

type skillKitListResponse struct {
	Data skillKitListData `json:"data"`
	Meta responseMeta     `json:"meta"`
}

type skillKitResponse struct {
	Data fixture.SkillKit `json:"data"`
	Meta responseMeta     `json:"meta"`
}

type SkillsHandler struct {
	Store           SkillRepository
	Workflow        SkillWorkflow
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *SkillsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		includeArchived, _ := strconv.ParseBool(r.URL.Query().Get("includeArchived"))
		items, err := h.Store.ListSkills(includeArchived)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusOK, skillListResponse{
			Data: skillListData{Items: items, Total: len(items)},
			Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
		})
	case http.MethodPost:
		actor, err := authenticatedReviewActor(r, h.Authenticator)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		var input fixture.SkillCreateInput
		if err := decodeWriteBody(w, r, &input); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
			return
		}
		result, err := h.Workflow.CreateSkill(input, actor, currentTime(h.Now))
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusCreated, skillOperationResponse{Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

type SkillHandler struct {
	Store           SkillRepository
	Workflow        SkillWorkflow
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *SkillHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	switch r.Method {
	case http.MethodGet:
		skill, ok, err := h.Store.GetSkill(id)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		if !ok {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "not_found", Message: "Навык не найден."})
			return
		}
		writeJSON(w, http.StatusOK, skillResponse{Data: skill, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	case http.MethodPatch:
		actor, err := authenticatedReviewActor(r, h.Authenticator)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		var input fixture.SkillUpdateInput
		if err := decodeWriteBody(w, r, &input); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
			return
		}
		result, err := h.Workflow.UpdateSkill(id, input, actor, currentTime(h.Now))
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusOK, skillOperationResponse{Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	case http.MethodDelete:
		actor, err := authenticatedReviewActor(r, h.Authenticator)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		var input fixture.SkillArchiveInput
		if err := decodeWriteBody(w, r, &input); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
			return
		}
		result, err := h.Workflow.ArchiveSkill(id, input, actor, currentTime(h.Now))
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusOK, skillOperationResponse{Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPatch+", "+http.MethodDelete)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

type SkillKitsHandler struct {
	Store           SkillKitRepository
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *SkillKitsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	items, err := h.Store.ListSkillKits()
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	writeJSON(w, http.StatusOK, skillKitListResponse{
		Data: skillKitListData{Items: items, Total: len(items)},
		Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
	})
}

type SkillKitHandler struct {
	Store           SkillKitRepository
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *SkillKitHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	kit, ok, err := h.Store.GetSkillKit(r.PathValue("id"))
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	if !ok {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "not_found", Message: "Комплект навыков не найден."})
		return
	}
	writeJSON(w, http.StatusOK, skillKitResponse{Data: kit, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
}
