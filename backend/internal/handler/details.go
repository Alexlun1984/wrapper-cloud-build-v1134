package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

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
	Store           *fixture.EmployeeStore
	ContractVersion string
	Now             func() time.Time
}

func (h *EmployeeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowGet(w, r) {
		return
	}
	employee, ok := h.Store.Get(r.PathValue("id"))
	if !ok {
		h.writeNotFound(w, r, "employee", r.PathValue("id"))
		return
	}
	writeJSON(w, http.StatusOK, rawResponse{Data: employee, Meta: newResponseMeta(h.ContractVersion, h.Now, r)})
}

func (h *EmployeeHandler) writeNotFound(w http.ResponseWriter, r *http.Request, entity, id string) {
	writeJSON(w, http.StatusNotFound, errorResponse{
		Error: errorBody{Code: "not_found", Message: fmt.Sprintf("%s %q not found", entity, id)},
		Meta:  newResponseMeta(h.ContractVersion, h.Now, r),
	})
}

// CurrentStageHandler serves the DTO required by the "my stage" screen.
type CurrentStageHandler struct {
	Employees       *fixture.EmployeeStore
	Tasks           *fixture.PracticalTaskStore
	ContractVersion string
	Now             func() time.Time
}

func (h *CurrentStageHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowGet(w, r) {
		return
	}
	id := r.PathValue("id")
	employee, ok := h.Employees.Get(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, errorResponse{
			Error: errorBody{Code: "not_found", Message: fmt.Sprintf("employee %q not found", id)},
			Meta:  newResponseMeta(h.ContractVersion, h.Now, r),
		})
		return
	}
	task, ok := h.Tasks.NextForEmployee(id)
	if !ok {
		task = json.RawMessage("null")
	}
	writeJSON(w, http.StatusOK, currentStageResponse{
		Data: currentStageData{Employee: employee, NextPracticeTask: task},
		Meta: newResponseMeta(h.ContractVersion, h.Now, r),
	})
}

// AssessmentHistoryHandler serves the immutable review history shown in the HR card.
type AssessmentHistoryHandler struct {
	Store           *fixture.EmployeeStore
	ContractVersion string
	Now             func() time.Time
}

func (h *AssessmentHistoryHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowGet(w, r) {
		return
	}
	id := r.PathValue("id")
	history, ok := h.Store.AssessmentHistory(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, errorResponse{
			Error: errorBody{Code: "not_found", Message: fmt.Sprintf("employee %q not found", id)},
			Meta:  newResponseMeta(h.ContractVersion, h.Now, r),
		})
		return
	}
	writeJSON(w, http.StatusOK, rawResponse{Data: history, Meta: newResponseMeta(h.ContractVersion, h.Now, r)})
}

// PracticalTaskHandler serves the confirmation screen DTO.
type PracticalTaskHandler struct {
	Store           *fixture.PracticalTaskStore
	ContractVersion string
	Now             func() time.Time
}

func (h *PracticalTaskHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowGet(w, r) {
		return
	}
	id := r.PathValue("id")
	task, ok := h.Store.Get(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, errorResponse{
			Error: errorBody{Code: "not_found", Message: fmt.Sprintf("practical task %q not found", id)},
			Meta:  newResponseMeta(h.ContractVersion, h.Now, r),
		})
		return
	}
	writeJSON(w, http.StatusOK, rawResponse{Data: task, Meta: newResponseMeta(h.ContractVersion, h.Now, r)})
}

func allowGet(w http.ResponseWriter, r *http.Request) bool {
	if r.Method == http.MethodGet {
		return true
	}
	w.Header().Set("Allow", http.MethodGet)
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	return false
}
