package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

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

// EmployeesHandler serves the HR employee list from synthetic fixtures.
type EmployeesHandler struct {
	Store           *fixture.EmployeeStore
	ContractVersion string
	Now             func() time.Time
}

func (h *EmployeesHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	meta := h.meta(r)
	employees, err := h.Store.List(fixture.EmployeeFilter{
		Query: r.URL.Query().Get("query"),
		Scope: r.URL.Query().Get("scope"),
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

	writeJSON(w, http.StatusOK, employeesResponse{
		Data: employeeListData{
			Items:   employees,
			Total:   len(employees),
			Summary: h.Store.Summary(),
		},
		Meta: meta,
	})
}

func (h *EmployeesHandler) meta(r *http.Request) responseMeta {
	return newResponseMeta(h.ContractVersion, h.Now, r)
}

func newResponseMeta(contractVersion string, nowOverride func() time.Time, r *http.Request) responseMeta {
	now := time.Now
	if nowOverride != nil {
		now = nowOverride
	}
	timestamp := now().UTC()
	requestID := r.Header.Get("X-Request-ID")
	if requestID == "" {
		requestID = fmt.Sprintf("local-%d", timestamp.UnixNano())
	}
	return responseMeta{
		ContractVersion: contractVersion,
		RequestID:       requestID,
		GeneratedAt:     timestamp.Format(time.RFC3339Nano),
		Source:          "fixture",
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
