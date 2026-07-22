package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

const maximumWriteBodyBytes = 64 << 10

type practiceOperationResponse struct {
	Data fixture.PracticeOperationResult `json:"data"`
	Meta responseMeta                    `json:"meta"`
}

// PracticeReviewHandler creates or revises a practical-task assessment.
type PracticeReviewHandler struct {
	Tasks           *fixture.PracticalTaskStore
	Employees       *fixture.EmployeeStore
	Authenticator   auth.Authenticator
	ContractVersion string
	Now             func() time.Time
}

func (h *PracticeReviewHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowPost(w, r) {
		return
	}
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	var input fixture.PracticeReviewInput
	if err := decodeWriteBody(w, r, &input); err != nil {
		h.writeError(w, r, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
		return
	}
	now := currentTime(h.Now)
	result, err := h.Tasks.SubmitReview(r.PathValue("id"), input, actor, now)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	if err := h.Employees.ApplyPracticeReview(result.EmployeeID, result.PreviousStatus, result.EffectiveDecision); err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, practiceOperationResponse{
		Data: result,
		Meta: newResponseMeta(h.ContractVersion, h.Now, r),
	})
}

func (h *PracticeReviewHandler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	writePracticeError(w, r, h.ContractVersion, h.Now, err)
}

// PracticeCancellationHandler cancels an active confirmation and records the reason.
type PracticeCancellationHandler struct {
	Tasks           *fixture.PracticalTaskStore
	Employees       *fixture.EmployeeStore
	Authenticator   auth.Authenticator
	ContractVersion string
	Now             func() time.Time
}

func (h *PracticeCancellationHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowPost(w, r) {
		return
	}
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Now, err)
		return
	}
	var input fixture.ConfirmationCancellationInput
	if err := decodeWriteBody(w, r, &input); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
		return
	}
	result, err := h.Tasks.CancelConfirmation(r.PathValue("id"), input, actor, currentTime(h.Now))
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Now, err)
		return
	}
	if err := h.Employees.ApplyPracticeCancellation(result.EmployeeID); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Now, err)
		return
	}
	writeJSON(w, http.StatusCreated, practiceOperationResponse{
		Data: result,
		Meta: newResponseMeta(h.ContractVersion, h.Now, r),
	})
}

func authenticatedReviewActor(r *http.Request, authenticator auth.Authenticator) (fixture.ReviewActor, error) {
	actor, err := auth.AuthenticateRequest(r, authenticator)
	if err != nil {
		return fixture.ReviewActor{}, &fixture.PracticeError{
			Code: "unauthorized", Message: "Нужен действующий Bearer-токен.",
		}
	}
	return fixture.ReviewActor{ID: actor.ID, Role: actor.Role, DisplayName: actor.DisplayName}, nil
}

func currentTime(nowOverride func() time.Time) time.Time {
	if nowOverride != nil {
		return nowOverride()
	}
	return time.Now()
}

func decodeWriteBody(w http.ResponseWriter, r *http.Request, target any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maximumWriteBodyBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("тело запроса должно содержать один JSON-объект")
		}
		return err
	}
	return nil
}

func writePracticeError(w http.ResponseWriter, r *http.Request, contractVersion string, now func() time.Time, err error) {
	status := http.StatusInternalServerError
	code := "internal_error"
	message := "cannot update practical task"
	var domainError *fixture.PracticeError
	if errors.As(err, &domainError) {
		code = domainError.Code
		message = domainError.Message
		switch code {
		case "unauthorized":
			status = http.StatusUnauthorized
			w.Header().Set("WWW-Authenticate", "Bearer")
		case "forbidden":
			status = http.StatusForbidden
		case "not_found":
			status = http.StatusNotFound
		case "validation_error":
			status = http.StatusUnprocessableEntity
		case "version_conflict":
			status = http.StatusConflict
		}
	}
	writeJSON(w, status, errorResponse{
		Error: errorBody{Code: code, Message: message},
		Meta:  newResponseMeta(contractVersion, now, r),
	})
}

func allowPost(w http.ResponseWriter, r *http.Request) bool {
	if r.Method == http.MethodPost {
		return true
	}
	w.Header().Set("Allow", http.MethodPost)
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	return false
}
