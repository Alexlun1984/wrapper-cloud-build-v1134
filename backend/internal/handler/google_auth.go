package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
	"github.com/wearminsk-collab/wrapper/backend/internal/ratelimit"
)

type googleAuthInput struct {
	Credential string `json:"credential"`
	// DevProfile is accepted only in development when Google client id is unset,
	// so local smoke tests can exercise the approve queue without a real OAuth client.
	DevProfile *googleDevProfile `json:"devProfile"`
}

type googleDevProfile struct {
	Email    string `json:"email"`
	FullName string `json:"fullName"`
	Subject  string `json:"subject"`
}

type googleAuthUser struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	DisplayName string `json:"displayName"`
	TestMode    bool   `json:"testMode"`
	IsApprover  bool   `json:"isApprover"`
}

type googleAuthData struct {
	Status         string          `json:"status"`
	RegistrationID string          `json:"registrationId,omitempty"`
	Message        string          `json:"message"`
	AccessToken    string          `json:"accessToken,omitempty"`
	User           *googleAuthUser `json:"user,omitempty"`
}

type googleAuthResponse struct {
	Data googleAuthData `json:"data"`
	Meta responseMeta   `json:"meta"`
}

// GoogleRegistrationService upserts Google identities into the registration queue.
type GoogleRegistrationService interface {
	SignInWithGoogle(email, fullName, googleSub string, now time.Time) (fixture.GoogleSignInResult, error)
	ApproveRegistration(id string, input fixture.RegistrationDecisionInput, actor fixture.ReviewActor, now time.Time) (fixture.RegistrationOperationResult, error)
}

// ApproverTokenIssuer issues opaque bearer tokens for allowlisted approver emails.
type ApproverTokenIssuer interface {
	Issue(actor auth.Actor) (string, error)
}

// GoogleAuthHandler accepts a Google Identity Services ID token and routes the
// applicant into the approval queue unless already approved (or allowlisted).
type GoogleAuthHandler struct {
	Registrations   GoogleRegistrationService
	ApproverEmails  []string
	Tokens          ApproverTokenIssuer
	ClientID        string
	Env             string
	Limiter         *ratelimit.Limiter
	HTTPClient      *http.Client
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *GoogleAuthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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
	var input googleAuthInput
	if err := decodeWriteBody(w, r, &input); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
			Code: "validation_error", Message: err.Error(),
		})
		return
	}

	identity, err := h.resolveIdentity(input)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}

	now := currentTime(h.Now)
	result, err := h.Registrations.SignInWithGoogle(identity.Email, identity.Name, identity.Subject, now)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}

	isApprover := fixture.EmailInAllowlist(identity.Email, h.ApproverEmails)
	if isApprover && result.Status == fixture.RegistrationStatusPending && result.RegistrationID != "" {
		actor := fixture.ReviewActor{
			ID: "APPROVER-" + identity.Email, Role: fixture.RoleApprover,
			DisplayName: identity.Name, Email: identity.Email,
		}
		if _, err := h.Registrations.ApproveRegistration(result.RegistrationID, fixture.RegistrationDecisionInput{
			CuratorID: "EMP-036", CuratorName: "Козлов Денис Васильевич",
		}, actor, now); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		result, err = h.Registrations.SignInWithGoogle(identity.Email, identity.Name, identity.Subject, now)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		result.Message = "Вы апрувер доступа. Можно одобрять заявки других пользователей."
	}

	payload := googleAuthData{
		Status: result.Status, RegistrationID: result.RegistrationID, Message: result.Message,
	}
	if result.Status == fixture.RegistrationStatusApproved {
		payload.User = &googleAuthUser{
			ID: result.StudentID, Email: result.Email, Role: fixture.RoleStudent,
			DisplayName: result.FullName, TestMode: true, IsApprover: isApprover,
		}
		if isApprover && h.Tokens != nil {
			token, tokenErr := h.Tokens.Issue(auth.Actor{
				ID: result.StudentID, Role: fixture.RoleApprover,
				DisplayName: result.FullName, Email: result.Email,
			})
			if tokenErr != nil {
				writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
					Code: "internal_error", Message: "Не удалось выдать сессию апрувера.",
				})
				return
			}
			payload.AccessToken = token
		}
	}
	writeJSON(w, http.StatusOK, googleAuthResponse{
		Data: payload,
		Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
	})
}

func (h *GoogleAuthHandler) resolveIdentity(input googleAuthInput) (auth.GoogleIdentity, error) {
	clientID := strings.TrimSpace(h.ClientID)
	if strings.TrimSpace(input.Credential) != "" {
		if clientID == "" {
			return auth.GoogleIdentity{}, &fixture.PracticeError{
				Code: "forbidden", Message: "Вход через Google пока не настроен.",
			}
		}
		identity, err := auth.VerifyGoogleIDToken(clientID, input.Credential, h.HTTPClient)
		if err != nil {
			return auth.GoogleIdentity{}, &fixture.PracticeError{
				Code: "unauthorized", Message: "Не удалось проверить Google-аккаунт.",
			}
		}
		return identity, nil
	}

	if input.DevProfile == nil || !strings.EqualFold(h.Env, "development") || clientID != "" {
		return auth.GoogleIdentity{}, &fixture.PracticeError{
			Code: "validation_error", Message: "Нужен credential от Google Identity Services.",
		}
	}
	email := strings.ToLower(strings.TrimSpace(input.DevProfile.Email))
	name := strings.TrimSpace(input.DevProfile.FullName)
	sub := strings.TrimSpace(input.DevProfile.Subject)
	if sub == "" {
		sub = "dev-google:" + email
	}
	if email == "" {
		return auth.GoogleIdentity{}, &fixture.PracticeError{
			Code: "validation_error", Message: "Укажите email для локального Google-smoke.",
		}
	}
	return auth.GoogleIdentity{Subject: sub, Email: email, EmailVerified: true, Name: name}, nil
}
