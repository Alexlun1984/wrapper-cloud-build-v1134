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
	employeeID := r.PathValue("id")
	if !fixture.CanActAsHR(actor.Role) && !(actor.Role == "employee" && actor.ID == employeeID) {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
			Code: "forbidden", Message: "Учебный прогресс доступен сотруднику и HR.",
		})
		return
	}
	progress, ok, err := h.Store.EmployeeLearningProgress(employeeID)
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

type LearningCompletionHandler struct {
	Workflow        LearningProgressWorkflow
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *LearningCompletionHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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
	var input fixture.LearningCompletionInput
	if err := decodeWriteBody(w, r, &input); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
		return
	}
	result, err := h.Workflow.CompleteLearningLesson(r.PathValue("id"), input, actor, currentTime(h.Now))
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Data fixture.LearningCompletionResult `json:"data"`
		Meta responseMeta                     `json:"meta"`
	}{Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
}
