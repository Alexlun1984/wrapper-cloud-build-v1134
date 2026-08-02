package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
	"github.com/wearminsk-collab/wrapper/backend/internal/ratelimit"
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
	ApproverEmails  []string
	InviteCode      string
	Env             string
	Limiter         *ratelimit.Limiter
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
		setNoStore(w)
		if h.Limiter != nil && !h.Limiter.Allow(ratelimit.ClientIP(r)) {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
				Code: "rate_limited", Message: "Слишком много попыток. Подождите минуту и повторите.",
			})
			return
		}
		var input fixture.RegistrationCreateInput
		if err := decodeWriteBody(w, r, &input); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
			return
		}
		if err := validateRegistrationInvite(input.InviteCode, h.InviteCode, h.Env); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		input.InviteCode = ""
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
	if !fixture.CanApproveRegistrations(actor, h.ApproverEmails) {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
			Code: "forbidden", Message: "Очередь регистраций доступна только email из фиксированного списка апруверов.",
		})
		return
	}
	items, err := h.Service.ListRegistrations(strings.TrimSpace(r.URL.Query().Get("status")))
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	writeJSON(w, http.StatusOK, registrationListResponse{Data: registrationListData{Items: items, Total: len(items)}, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
}

func validateRegistrationInvite(provided, expected, env string) error {
	expected = strings.TrimSpace(expected)
	provided = strings.TrimSpace(provided)
	restricted := strings.EqualFold(env, "production") || strings.EqualFold(env, "pilot")
	if restricted && expected == "" {
		return &fixture.PracticeError{Code: "forbidden", Message: "Регистрация временно недоступна."}
	}
	if expected == "" {
		return nil
	}
	if !auth.InviteCodesEqual(provided, expected) {
		return &fixture.PracticeError{Code: "forbidden", Message: "Неверный код приглашения."}
	}
	return nil
}

type RegistrationDecisionHandler struct {
	Service         RegistrationService
	Authenticator   auth.Authenticator
	ApproverEmails  []string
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
	if !fixture.CanApproveRegistrations(actor, h.ApproverEmails) {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
			Code: "forbidden", Message: "Одобрять заявки могут только email из фиксированного списка апруверов.",
		})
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

func setNoStore(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
}

// assignedMasterID extracts assignedMaster.id from a raw employee document.
func assignedMasterID(employee json.RawMessage) string {
	var document struct {
		AssignedMaster struct {
			ID string `json:"id"`
		} `json:"assignedMaster"`
	}
	if err := json.Unmarshal(employee, &document); err != nil {
		return ""
	}
	return strings.TrimSpace(document.AssignedMaster.ID)
}

func authorizeEmployeeRead(actor fixture.ReviewActor, employeeID string, employee json.RawMessage) error {
	if fixture.CanActAsHR(actor.Role) {
		return nil
	}
	if actor.Role == fixture.RoleEmployee {
		if actor.ID == employeeID || assignedMasterID(employee) == actor.ID {
			return nil
		}
	}
	if actor.Role == fixture.RoleMaster && assignedMasterID(employee) == actor.ID {
		return nil
	}
	return &fixture.PracticeError{Code: "forbidden", Message: "Недостаточно прав для просмотра карточки сотрудника."}
}

func authorizeEmployeeDirectory(actor fixture.ReviewActor) error {
	switch actor.Role {
	case fixture.RoleHR, fixture.RoleAdmin, fixture.RoleMaster, fixture.RoleEmployee:
		return nil
	default:
		return &fixture.PracticeError{Code: "forbidden", Message: "Справочник сотрудников недоступен для вашей роли."}
	}
}
