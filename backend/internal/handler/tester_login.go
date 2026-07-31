package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
	"github.com/wearminsk-collab/wrapper/backend/internal/ratelimit"
)

type testerLoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type testerLoginUser struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	DisplayName string `json:"displayName"`
	TestMode    bool   `json:"testMode"`
}

type testerLoginData struct {
	User testerLoginUser `json:"user"`
}

type testerLoginResponse struct {
	Data testerLoginData `json:"data"`
	Meta responseMeta    `json:"meta"`
}

// RegistrationAuthenticator verifies approved invite applicants for test-mode login.
type RegistrationAuthenticator interface {
	AuthenticateApproved(email, password string) (fixture.RegistrationRequest, string, bool, error)
}

// TesterLoginHandler lets invite-approved users enter the temporary test contour.
type TesterLoginHandler struct {
	Registrations   RegistrationAuthenticator
	Limiter         *ratelimit.Limiter
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *TesterLoginHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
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
	var input testerLoginInput
	if err := decodeWriteBody(w, r, &input); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
			Code: "validation_error", Message: err.Error(),
		})
		return
	}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if email == "" || input.Password == "" || len(input.Password) > 256 {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
			Code: "unauthorized", Message: "Неверный email или пароль, либо заявка ещё не одобрена.",
		})
		return
	}
	item, studentID, ok, err := h.Registrations.AuthenticateApproved(email, input.Password)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	if !ok {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
			Code: "unauthorized", Message: "Неверный email или пароль, либо заявка ещё не одобрена.",
		})
		return
	}
	writeJSON(w, http.StatusOK, testerLoginResponse{
		Data: testerLoginData{User: testerLoginUser{
			ID: studentID, Email: item.Email, Role: fixture.RoleStudent,
			DisplayName: item.FullName, TestMode: true,
		}},
		Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
	})
}
