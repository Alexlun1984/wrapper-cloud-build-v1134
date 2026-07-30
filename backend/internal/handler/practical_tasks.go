package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

type practicalTaskListData struct {
	Items   []json.RawMessage            `json:"items"`
	Total   int                          `json:"total"`
	Summary fixture.PracticalTaskSummary `json:"summary"`
}

type practicalTasksResponse struct {
	Data practicalTaskListData `json:"data"`
	Meta responseMeta          `json:"meta"`
}

// PracticalTasksHandler serves the employee journal and review queues.
type PracticalTasksHandler struct {
	Store           PracticalTaskRepository
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *PracticalTasksHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowGet(w, r) {
		return
	}
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	employeeID := r.URL.Query().Get("employeeId")
	reviewerID := r.URL.Query().Get("reviewerId")
	switch actor.Role {
	case "employee":
		// A mentor is still an "employee" actor, so let them query their own
		// review queue (reviewerId=self) without exposing anyone else's.
		if reviewerID != "" && reviewerID == actor.ID {
			employeeID = ""
		} else {
			employeeID = actor.ID
			reviewerID = ""
		}
	case "master":
		employeeID = ""
		reviewerID = actor.ID
	case "hr", "admin":
		// HR and admin may inspect either context but the UI keeps its primary work in /hr.
	default:
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
			Code: "forbidden", Message: "Роль пользователя не имеет доступа к журналу практики.",
		})
		return
	}
	items, summary, err := h.Store.ListPracticalTasks(fixture.PracticalTaskFilter{
		Query:      r.URL.Query().Get("query"),
		Status:     r.URL.Query().Get("status"),
		EmployeeID: employeeID,
		ReviewerID: reviewerID,
	})
	meta := newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)
	if errors.Is(err, fixture.ErrInvalidPracticeStatus) {
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Error: errorBody{Code: "validation_error", Message: err.Error()},
			Meta:  meta,
		})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{
			Error: errorBody{Code: "internal_error", Message: "cannot load practical tasks"},
			Meta:  meta,
		})
		return
	}
	writeJSON(w, http.StatusOK, practicalTasksResponse{
		Data: practicalTaskListData{Items: items, Total: len(items), Summary: summary},
		Meta: meta,
	})
}
