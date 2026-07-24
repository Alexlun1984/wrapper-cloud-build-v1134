package handler

import (
	"net/http"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

type learningProgressResponse struct {
	Data fixture.EmployeeLearningProgress `json:"data"`
	Meta responseMeta                     `json:"meta"`
}

// EmployeeLearningProgressHandler serves the read-only lessons and tests block
// embedded in the HR employee card.
type EmployeeLearningProgressHandler struct {
	Store           LearningProgressRepository
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *EmployeeLearningProgressHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowGet(w, r) {
		return
	}
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	if actor.Role != "hr" {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
			Code: "forbidden", Message: "Учебный прогресс в карточке сотрудника доступен только HR.",
		})
		return
	}
	progress, ok, err := h.Store.EmployeeLearningProgress(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{
			Error: errorBody{Code: "internal_error", Message: "cannot load employee learning progress"},
			Meta:  newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
		})
		return
	}
	if !ok {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
			Code: "not_found", Message: "Сотрудник не найден.",
		})
		return
	}
	writeJSON(w, http.StatusOK, learningProgressResponse{
		Data: progress,
		Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
	})
}
