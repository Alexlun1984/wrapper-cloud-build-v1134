package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

type responseMeta struct {
	ContractVersion string `json:"contractVersion"`
	RequestID       string `json:"requestId"`
	GeneratedAt     string `json:"generatedAt"`
	Source          string `json:"source"`
}

type employeeListData struct {
	Items   []json.RawMessage       `json:"items"`
	Total   int                     `json:"total"`
	Summary fixture.EmployeeSummary `json:"summary"`
}

type employeesResponse struct {
	Data employeeListData `json:"data"`
	Meta responseMeta     `json:"meta"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error errorBody    `json:"error"`
	Meta  responseMeta `json:"meta"`
}

// EmployeesHandler serves the HR employee list from the configured repository.
type EmployeesHandler struct {
	Store           EmployeeRepository
	Workflow        EmployeeWorkflow
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *EmployeesHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		h.createEmployee(w, r)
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
	if err := authorizeEmployeeDirectory(actor); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}

	meta := h.meta(r)
	includeArchived, _ := strconv.ParseBool(r.URL.Query().Get("includeArchived"))
	employees, summary, err := h.Store.ListEmployees(fixture.EmployeeFilter{
		Query:           r.URL.Query().Get("query"),
		Scope:           r.URL.Query().Get("scope"),
		IncludeArchived: includeArchived,
	})
	if errors.Is(err, fixture.ErrInvalidScope) {
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Error: errorBody{Code: "validation_error", Message: err.Error()},
			Meta:  meta,
		})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{
			Error: errorBody{Code: "internal_error", Message: "cannot load employees"},
			Meta:  meta,
		})
		return
	}

	employees = filterEmployeesForActor(actor, employees)
	if !fixture.CanActAsHR(actor.Role) {
		summary = fixture.EmployeeSummary{Total: len(employees)}
	}

	writeJSON(w, http.StatusOK, employeesResponse{
		Data: employeeListData{
			Items:   employees,
			Total:   len(employees),
			Summary: summary,
		},
		Meta: meta,
	})
}

func filterEmployeesForActor(actor fixture.ReviewActor, employees []json.RawMessage) []json.RawMessage {
	if fixture.CanActAsHR(actor.Role) {
		return employees
	}
	mentorEmployeeIDs := make(map[string]struct{})
	if actor.Role == fixture.RoleEmployee {
		for _, item := range employees {
			var ownDocument struct {
				ID        string   `json:"id"`
				IsMentor  bool     `json:"isMentor"`
				MenteeIDs []string `json:"menteeIds"`
			}
			if json.Unmarshal(item, &ownDocument) == nil && ownDocument.ID == actor.ID && ownDocument.IsMentor {
				for _, menteeID := range ownDocument.MenteeIDs {
					mentorEmployeeIDs[menteeID] = struct{}{}
				}
				break
			}
		}
	}
	filtered := make([]json.RawMessage, 0, len(employees))
	for _, item := range employees {
		var document struct {
			ID             string `json:"id"`
			AssignedMaster struct {
				ID string `json:"id"`
			} `json:"assignedMaster"`
		}
		if err := json.Unmarshal(item, &document); err != nil {
			continue
		}
		switch actor.Role {
		case fixture.RoleEmployee:
			_, isMentee := mentorEmployeeIDs[document.ID]
			if document.ID == actor.ID || isMentee {
				filtered = append(filtered, item)
			}
		case fixture.RoleMaster:
			if strings.TrimSpace(document.AssignedMaster.ID) == actor.ID {
				filtered = append(filtered, item)
			}
		}
	}
	return filtered
}

func (h *EmployeesHandler) createEmployee(w http.ResponseWriter, r *http.Request) {
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	var input fixture.CreateEmployeeInput
	if err := decodeWriteBody(w, r, &input); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
		return
	}
	result, err := h.Workflow.CreateEmployee(input, actor, currentTime(h.Now))
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	writeJSON(w, http.StatusCreated, employeeOperationResponse{
		Data: result,
		Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
	})
}

func (h *EmployeesHandler) meta(r *http.Request) responseMeta {
	return newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)
}

func newResponseMeta(contractVersion string, nowOverride func() time.Time, r *http.Request) responseMeta {
	return newResponseMetaWithSource(contractVersion, "fixture", nowOverride, r)
}

func newResponseMetaWithSource(contractVersion, source string, nowOverride func() time.Time, r *http.Request) responseMeta {
	now := time.Now
	if nowOverride != nil {
		now = nowOverride
	}
	timestamp := now().UTC()
	requestID := r.Header.Get("X-Request-ID")
	if requestID == "" {
		requestID = fmt.Sprintf("local-%d", timestamp.UnixNano())
	}
	if source == "" {
		source = "fixture"
	}
	return responseMeta{
		ContractVersion: contractVersion,
		RequestID:       requestID,
		GeneratedAt:     timestamp.Format(time.RFC3339Nano),
		Source:          source,
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
