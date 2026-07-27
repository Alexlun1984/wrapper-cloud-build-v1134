package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

type auditListData struct {
	Items []fixture.AuditEvent `json:"items"`
	Total int                  `json:"total"`
}

type auditResponse struct {
	Data auditListData `json:"data"`
	Meta responseMeta  `json:"meta"`
}

type AuditHandler struct {
	Store           PracticalTaskRepository
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *AuditHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowGet(w, r) {
		return
	}
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	if !fixture.CanActAsHR(actor.Role) {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
			Code: "forbidden", Message: "Журнал действий доступен только HR и администратору.",
		})
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	events, err := h.Store.ListAuditEvents(fixture.AuditEventFilter{
		Query:      r.URL.Query().Get("query"),
		Action:     r.URL.Query().Get("action"),
		EntityType: r.URL.Query().Get("entityType"),
		ActorID:    r.URL.Query().Get("actorId"),
		ActorRole:  r.URL.Query().Get("actorRole"),
		From:       r.URL.Query().Get("from"),
		To:         r.URL.Query().Get("to"),
		Limit:      limit,
		ViewerRole: actor.Role,
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{
			Error: errorBody{Code: "internal_error", Message: "cannot load audit events"},
			Meta:  newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
		})
		return
	}
	writeJSON(w, http.StatusOK, auditResponse{
		Data: auditListData{Items: events, Total: len(events)},
		Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
	})
}
