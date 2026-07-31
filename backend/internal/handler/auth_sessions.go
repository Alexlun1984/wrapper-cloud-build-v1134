package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
	"github.com/wearminsk-collab/wrapper/backend/internal/ratelimit"
)

type loginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type sessionData struct {
	User      fixture.UserAccount `json:"user"`
	ExpiresAt string              `json:"expiresAt,omitempty"`
}

type sessionResponse struct {
	Data sessionData  `json:"data"`
	Meta responseMeta `json:"meta"`
}

type LoginHandler struct {
	Credentials     CredentialRepository
	Sessions        *auth.SessionManager
	SecureCookie    bool
	Limiter         *ratelimit.Limiter
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *LoginHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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
	var input loginInput
	if err := decodeWriteBody(w, r, &input); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
			Code: "validation_error", Message: err.Error(),
		})
		return
	}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if email == "" || input.Password == "" || len(input.Password) > 256 {
		h.writeInvalidCredentials(w, r)
		return
	}
	account, ok, err := h.Credentials.AuthenticateCredentials(email, input.Password)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	if !ok {
		h.writeInvalidCredentials(w, r)
		return
	}
	token, expiresAt, err := h.Sessions.Issue(auth.Actor{
		ID: account.ID, Role: account.Role, DisplayName: account.DisplayName,
	})
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: auth.SessionCookieName, Value: token, Path: "/",
		HttpOnly: true, Secure: h.SecureCookie, SameSite: http.SameSiteLaxMode,
		Expires: expiresAt, MaxAge: int(time.Until(expiresAt).Seconds()),
	})
	writeJSON(w, http.StatusOK, sessionResponse{
		Data: sessionData{User: account, ExpiresAt: expiresAt.UTC().Format(time.RFC3339Nano)},
		Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
	})
}

func (h *LoginHandler) writeInvalidCredentials(w http.ResponseWriter, r *http.Request) {
	writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
		Code: "unauthorized", Message: "Неверный email или пароль.",
	})
}

type SessionHandler struct {
	Users           UserRepository
	Authenticator   auth.Authenticator
	SecureCookie    bool
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *SessionHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	setNoStore(w)
	switch r.Method {
	case http.MethodGet:
		actor, err := authenticatedReviewActor(r, h.Authenticator)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		account, ok, err := h.Users.GetUser(actor.ID)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		if !ok || account.Status != fixture.UserStatusActive {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
				Code: "unauthorized", Message: "Сессия недействительна.",
			})
			return
		}
		writeJSON(w, http.StatusOK, sessionResponse{
			Data: sessionData{User: account},
			Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
		})
	case http.MethodDelete:
		http.SetCookie(w, &http.Cookie{
			Name: auth.SessionCookieName, Value: "", Path: "/",
			HttpOnly: true, Secure: h.SecureCookie, SameSite: http.SameSiteLaxMode,
			Expires: time.Unix(1, 0), MaxAge: -1,
		})
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodDelete)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
