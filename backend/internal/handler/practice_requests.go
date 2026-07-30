package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

type practiceRequestListData struct {
	Items   []json.RawMessage              `json:"items"`
	Total   int                            `json:"total"`
	Summary fixture.PracticeRequestSummary `json:"summary"`
}

type practiceRequestsResponse struct {
	Data practiceRequestListData `json:"data"`
	Meta responseMeta            `json:"meta"`
}

type practiceRequestResponse struct {
	Data json.RawMessage `json:"data"`
	Meta responseMeta    `json:"meta"`
}

type practiceRequestOperationResponse struct {
	Data fixture.PracticeRequestOperationResult `json:"data"`
	Meta responseMeta                           `json:"meta"`
}

// PracticeRequestsHandler serves the practice-request board for masters and HR.
type PracticeRequestsHandler struct {
	Store           PracticeRequestRepository
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *PracticeRequestsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowGet(w, r) {
		return
	}
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	filter := fixture.PracticeRequestFilter{
		Status:     r.URL.Query().Get("status"),
		EmployeeID: r.URL.Query().Get("employeeId"),
	}
	switch actor.Role {
	case "master", "employee":
		filter.RequestedByID = actor.ID
	case "hr", "admin":
		// HR and admin review requests from every master on one shared board.
	default:
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
			Code: "forbidden", Message: "Роль пользователя не имеет доступа к доске запросов практики.",
		})
		return
	}
	items, summary, err := h.Store.ListPracticeRequests(filter)
	meta := newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{
			Error: errorBody{Code: "internal_error", Message: "cannot load practice requests"},
			Meta:  meta,
		})
		return
	}
	writeJSON(w, http.StatusOK, practiceRequestsResponse{
		Data: practiceRequestListData{Items: items, Total: len(items), Summary: summary},
		Meta: meta,
	})
}

// PracticeRequestHandler serves one practice request by id.
type PracticeRequestHandler struct {
	Store           PracticeRequestRepository
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *PracticeRequestHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowGet(w, r) {
		return
	}
	if _, err := authenticatedReviewActor(r, h.Authenticator); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	meta := newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)
	payload, ok, err := h.Store.GetPracticeRequest(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{
			Error: errorBody{Code: "internal_error", Message: "cannot load practice request"}, Meta: meta,
		})
		return
	}
	if !ok {
		writeJSON(w, http.StatusNotFound, errorResponse{
			Error: errorBody{Code: "not_found", Message: "practice request not found"}, Meta: meta,
		})
		return
	}
	writeJSON(w, http.StatusOK, practiceRequestResponse{Data: payload, Meta: meta})
}

// PracticeRequestCreateHandler lets a master ask HR to schedule a practice slot.
type PracticeRequestCreateHandler struct {
	Workflow        PracticeRequestWorkflow
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *PracticeRequestCreateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowPost(w, r) {
		return
	}
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	var input fixture.PracticeRequestInput
	if err := decodeWriteBody(w, r, &input); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
		return
	}
	result, err := h.Workflow.CreatePracticeRequest(r.PathValue("id"), input, actor, currentTime(h.Now))
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	writeJSON(w, http.StatusCreated, practiceRequestOperationResponse{
		Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
	})
}

// PracticeRequestFulfillHandler lets HR turn an open request into a real assignment.
type PracticeRequestFulfillHandler struct {
	Workflow        PracticeRequestWorkflow
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *PracticeRequestFulfillHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowPost(w, r) {
		return
	}
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	var input fixture.PracticalTaskAssignmentInput
	if err := decodeWriteBody(w, r, &input); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
		return
	}
	result, err := h.Workflow.FulfillPracticeRequest(r.PathValue("id"), input, actor, currentTime(h.Now))
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	writeJSON(w, http.StatusCreated, practiceOperationResponse{
		Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
	})
}

// PracticeRequestDeclineHandler lets HR or the requesting master close a request without a task.
type PracticeRequestDeclineHandler struct {
	Workflow        PracticeRequestWorkflow
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *PracticeRequestDeclineHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowPost(w, r) {
		return
	}
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	var input fixture.PracticeRequestDeclineInput
	if err := decodeWriteBody(w, r, &input); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
		return
	}
	result, err := h.Workflow.DeclinePracticeRequest(r.PathValue("id"), input, actor, currentTime(h.Now))
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	writeJSON(w, http.StatusCreated, practiceRequestOperationResponse{
		Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
	})
}
