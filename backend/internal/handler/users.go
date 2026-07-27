package handler

import (
	"net/http"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

type userListData struct {
	Items []fixture.UserAccount `json:"items"`
	Total int                   `json:"total"`
}

type userListResponse struct {
	Data userListData `json:"data"`
	Meta responseMeta `json:"meta"`
}

type userResponse struct {
	Data fixture.UserAccount `json:"data"`
	Meta responseMeta        `json:"meta"`
}

type userOperationResponse struct {
	Data fixture.UserOperationResult `json:"data"`
	Meta responseMeta                `json:"meta"`
}

type UsersHandler struct {
	Store           UserRepository
	Workflow        UserWorkflow
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *UsersHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		actor, err := authenticatedReviewActor(r, h.Authenticator)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		if !fixture.CanActAsAdmin(actor.Role) {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "forbidden", Message: "Список учётных записей доступен только администратору."})
			return
		}
		items, err := h.Store.ListUsers(fixture.UserListFilter{
			Query:  r.URL.Query().Get("query"),
			Status: r.URL.Query().Get("status"),
			Role:   r.URL.Query().Get("role"),
		})
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusOK, userListResponse{Data: userListData{Items: items, Total: len(items)}, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	case http.MethodPost:
		actor, err := authenticatedReviewActor(r, h.Authenticator)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		var input fixture.UserCreateInput
		if err := decodeWriteBody(w, r, &input); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
			return
		}
		result, err := h.Workflow.CreateUser(input, actor, currentTime(h.Now))
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusCreated, userOperationResponse{Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

type UserHandler struct {
	Store           UserRepository
	Workflow        UserWorkflow
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *UserHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	switch r.Method {
	case http.MethodGet:
		actor, err := authenticatedReviewActor(r, h.Authenticator)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		if !fixture.CanActAsAdmin(actor.Role) {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "forbidden", Message: "Учётные записи доступны только администратору."})
			return
		}
		item, ok, err := h.Store.GetUser(id)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		if !ok {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "not_found", Message: "Учётная запись не найдена."})
			return
		}
		writeJSON(w, http.StatusOK, userResponse{Data: item, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	case http.MethodPatch:
		actor, err := authenticatedReviewActor(r, h.Authenticator)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		var input fixture.UserUpdateInput
		if err := decodeWriteBody(w, r, &input); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
			return
		}
		result, err := h.Workflow.UpdateUser(id, input, actor, currentTime(h.Now))
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusOK, userOperationResponse{Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPatch)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
