package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

type AuditExportHandler struct {
	Store           PracticalTaskRepository
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *AuditExportHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowGet(w, r) {
		return
	}
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	if !fixture.CanActAsAdmin(actor.Role) {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
			Code: "forbidden", Message: "Экспорт журнала доступен только администратору.",
		})
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 1000 {
		limit = 1000
	}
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
			Error: errorBody{Code: "internal_error", Message: "cannot export audit events"},
			Meta:  newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
		})
		return
	}
	payload, err := json.MarshalIndent(events, "", "  ")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{
			Error: errorBody{Code: "internal_error", Message: "cannot encode audit export"},
			Meta:  newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
		})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", `attachment; filename="audit-events.json"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(payload)
}
