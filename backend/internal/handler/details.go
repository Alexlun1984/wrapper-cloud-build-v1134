package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

type rawResponse struct {
	Data json.RawMessage `json:"data"`
	Meta responseMeta    `json:"meta"`
}

type currentStageData struct {
	Employee         json.RawMessage `json:"employee"`
	NextPracticeTask json.RawMessage `json:"nextPracticeTask"`
}

type currentStageResponse struct {
	Data currentStageData `json:"data"`
	Meta responseMeta     `json:"meta"`
}

// EmployeeHandler serves a full HR employee card DTO.
type EmployeeHandler struct {
	Store           EmployeeRepository
	Workflow        EmployeeWorkflow
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *EmployeeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPatch:
		h.updateProfile(w, r)
	case http.MethodDelete:
		h.archiveEmployee(w, r)
	case http.MethodGet:
		actor, err := authenticatedReviewActor(r, h.Authenticator)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		employeeID := r.PathValue("id")
		employee, ok, err := h.Store.GetEmployee(employeeID)
		if err != nil {
			h.writeInternalError(w, r)
			return
		}
		if !ok {
			h.writeNotFound(w, r, "employee", employeeID)
			return
		}
		if err := authorizeEmployeeRead(actor, employeeID, employee); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusOK, rawResponse{Data: employee, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPatch+", "+http.MethodDelete)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *EmployeeHandler) updateProfile(w http.ResponseWriter, r *http.Request) {
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	var input fixture.EmployeeProfileUpdateInput
	if err := decodeWriteBody(w, r, &input); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
			Code: "validation_error", Message: err.Error(),
		})
		return
	}
	result, err := h.Workflow.UpdateEmployeeProfile(r.PathValue("id"), input, actor, currentTime(h.Now))
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	writeJSON(w, http.StatusOK, employeeOperationResponse{
		Data: result,
		Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
	})
}

func (h *EmployeeHandler) archiveEmployee(w http.ResponseWriter, r *http.Request) {
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	var input fixture.EmployeeArchiveInput
	if err := decodeWriteBody(w, r, &input); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
			Code: "validation_error", Message: err.Error(),
		})
		return
	}
	result, err := h.Workflow.ArchiveEmployee(r.PathValue("id"), input, actor, currentTime(h.Now))
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	writeJSON(w, http.StatusOK, employeeOperationResponse{
		Data: result,
		Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
	})
}

func (h *EmployeeHandler) writeInternalError(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusInternalServerError, errorResponse{
		Error: errorBody{Code: "internal_error", Message: "cannot load employee"},
		Meta:  newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
	})
}

func (h *EmployeeHandler) writeNotFound(w http.ResponseWriter, r *http.Request, entity, id string) {
	writeJSON(w, http.StatusNotFound, errorResponse{
		Error: errorBody{Code: "not_found", Message: fmt.Sprintf("%s %q not found", entity, id)},
		Meta:  newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
	})
}

// CurrentStageHandler serves the DTO required by the "my stage" screen.
type CurrentStageHandler struct {
	Employees       EmployeeRepository
	Tasks           PracticalTaskRepository
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *CurrentStageHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowGet(w, r) {
		return
	}
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	id := r.PathValue("id")
	employee, ok, err := h.Employees.GetEmployee(id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{
			Error: errorBody{Code: "internal_error", Message: "cannot load current stage"},
			Meta:  newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
		})
		return
	}
	if !ok {
		writeJSON(w, http.StatusNotFound, errorResponse{
			Error: errorBody{Code: "not_found", Message: fmt.Sprintf("employee %q not found", id)},
			Meta:  newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
		})
		return
	}
	if err := authorizeEmployeeRead(actor, id, employee); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	task, ok, err := h.Tasks.NextPracticalTaskForEmployee(id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{
			Error: errorBody{Code: "internal_error", Message: "cannot load next practical task"},
			Meta:  newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
		})
		return
	}
	if !ok {
		task = json.RawMessage("null")
	}
	writeJSON(w, http.StatusOK, currentStageResponse{
		Data: currentStageData{Employee: employee, NextPracticeTask: task},
		Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
	})
}

// AssessmentHistoryHandler serves the immutable review history shown in the HR card.
type AssessmentHistoryHandler struct {
	Store           EmployeeRepository
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *AssessmentHistoryHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowGet(w, r) {
		return
	}
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	id := r.PathValue("id")
	employee, ok, err := h.Store.GetEmployee(id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{
			Error: errorBody{Code: "internal_error", Message: "cannot load assessment history"},
			Meta:  newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
		})
		return
	}
	if !ok {
		writeJSON(w, http.StatusNotFound, errorResponse{
			Error: errorBody{Code: "not_found", Message: fmt.Sprintf("employee %q not found", id)},
			Meta:  newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
		})
		return
	}
	if err := authorizeEmployeeRead(actor, id, employee); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	history, ok, err := h.Store.EmployeeAssessmentHistory(id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{
			Error: errorBody{Code: "internal_error", Message: "cannot load assessment history"},
			Meta:  newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
		})
		return
	}
	if !ok {
		writeJSON(w, http.StatusNotFound, errorResponse{
			Error: errorBody{Code: "not_found", Message: fmt.Sprintf("employee %q not found", id)},
			Meta:  newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
		})
		return
	}
	writeJSON(w, http.StatusOK, rawResponse{Data: history, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
}

// PracticalTaskHandler serves the confirmation screen DTO.
type PracticalTaskHandler struct {
	Store           PracticalTaskRepository
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *PracticalTaskHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowGet(w, r) {
		return
	}
	id := r.PathValue("id")
	task, ok, err := h.Store.GetPracticalTask(id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{
			Error: errorBody{Code: "internal_error", Message: "cannot load practical task"},
			Meta:  newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
		})
		return
	}
	if !ok {
		writeJSON(w, http.StatusNotFound, errorResponse{
			Error: errorBody{Code: "not_found", Message: fmt.Sprintf("practical task %q not found", id)},
			Meta:  newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
		})
		return
	}
	writeJSON(w, http.StatusOK, rawResponse{Data: task, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
}

func allowGet(w http.ResponseWriter, r *http.Request) bool {
	if r.Method == http.MethodGet {
		return true
	}
	w.Header().Set("Allow", http.MethodGet)
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	return false
}
