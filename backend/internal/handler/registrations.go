package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

type registrationListData struct {
	Items []fixture.RegistrationRequest `json:"items"`
	Total int                           `json:"total"`
}

type registrationListResponse struct {
	Data registrationListData `json:"data"`
	Meta responseMeta         `json:"meta"`
}

type registrationOperationResponse struct {
	Data fixture.RegistrationOperationResult `json:"data"`
	Meta responseMeta                        `json:"meta"`
}

type RegistrationsHandler struct {
	Service         RegistrationService
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
	PublicCreate    bool
}

func (h *RegistrationsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		if !h.PublicCreate {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var input fixture.RegistrationCreateInput
		if err := decodeWriteBody(w, r, &input); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
			return
		}
		result, err := h.Service.CreateRegistration(input, currentTime(h.Now))
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusCreated, registrationOperationResponse{Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	if !fixture.CanActAsHR(actor.Role) {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "forbidden", Message: "Очередь регистраций доступна только HR и администратору."})
		return
	}
	items, err := h.Service.ListRegistrations(strings.TrimSpace(r.URL.Query().Get("status")))
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	writeJSON(w, http.StatusOK, registrationListResponse{Data: registrationListData{Items: items, Total: len(items)}, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
}

type RegistrationDecisionHandler struct {
	Service         RegistrationService
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *RegistrationDecisionHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	var input fixture.RegistrationDecisionInput
	if err := decodeWriteBody(w, r, &input); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
		return
	}
	id, action := r.PathValue("id"), r.PathValue("action")
	var result fixture.RegistrationOperationResult
	switch action {
	case "approve":
		result, err = h.Service.ApproveRegistration(id, input, actor, currentTime(h.Now))
	case "reject":
		result, err = h.Service.RejectRegistration(id, input, actor, currentTime(h.Now))
	case "allow-retry":
		result, err = h.Service.AllowRetry(id, actor, currentTime(h.Now))
	default:
		err = &fixture.PracticeError{Code: "not_found", Message: "Операция регистрации не найдена."}
	}
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	writeJSON(w, http.StatusOK, registrationOperationResponse{Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
}
