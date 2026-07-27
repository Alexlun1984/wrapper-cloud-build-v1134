package fixture

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

type AuditEventFilter struct {
	Query      string
	Action     string
	EntityType string
	ActorID    string
	ActorRole  string
	From       string
	To         string
	Limit      int
	// ViewerRole scopes the result: HR sees only operational events,
	// admin sees the full platform journal.
	ViewerRole string
}

// IsAdminScopedAuditEvent reports events that belong to the admin contour
// and must stay hidden from the HR operational journal.
func IsAdminScopedAuditEvent(event AuditEvent) bool {
	switch event.EntityType {
	case "user_account", "news_item", "tenant_settings":
		return true
	}
	switch event.Action {
	case "learning_material_published", "learning_course_published":
		return true
	}
	return false
}

// VisibleAuditEventForRole returns true when the viewer may see the event.
func VisibleAuditEventForRole(event AuditEvent, role string) bool {
	if CanActAsAdmin(role) {
		return true
	}
	return !IsAdminScopedAuditEvent(event)
}

type AuditRecorder interface {
	AppendAuditEvent(event AuditEvent)
}

type AuditActor struct {
	ID          string `json:"id"`
	Role        string `json:"role,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
}

type AuditEvent struct {
	EventID     string         `json:"eventId"`
	OperationID string         `json:"operationId,omitempty"`
	EntityType  string         `json:"entityType"`
	EntityID    string         `json:"entityId"`
	Action      string         `json:"action"`
	Actor       AuditActor     `json:"actor"`
	OccurredAt  string         `json:"occurredAt"`
	Metadata    map[string]any `json:"metadata"`
}

// ListAuditEvents exposes fixture task events through the same read contract as
// the persistent audit table. It never mutates or reconstructs domain state.
func (store *PracticalTaskStore) ListAuditEvents(filter AuditEventFilter) ([]AuditEvent, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()

	events := append([]AuditEvent(nil), store.auditEvents...)
	for _, task := range store.tasks {
		for index, rawEvent := range task.AuditTrail {
			action, _ := rawEvent["type"].(string)
			actorID, _ := rawEvent["actorId"].(string)
			actorRole, _ := rawEvent["actorRole"].(string)
			occurredAt, _ := rawEvent["at"].(string)
			metadata := make(map[string]any)
			for key, value := range rawEvent {
				if key != "type" && key != "actorId" && key != "actorRole" && key != "at" {
					metadata[key] = value
				}
			}
			events = append(events, AuditEvent{
				EventID:     fmt.Sprintf("%s-event-%d", task.ID, index+1),
				OperationID: fmt.Sprintf("%s-operation-%d", task.ID, index+1),
				EntityType:  "practical_task",
				EntityID:    task.ID,
				Action:      action,
				Actor:       AuditActor{ID: actorID, Role: actorRole},
				OccurredAt:  occurredAt,
				Metadata:    metadata,
			})
		}
	}
	return filterAuditEvents(events, filter), nil
}

// AppendAuditEvent records a non-task event in fixture mode.
func (store *PracticalTaskStore) AppendAuditEvent(event AuditEvent) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if event.OccurredAt == "" {
		event.OccurredAt = time.Now().UTC().Format(time.RFC3339Nano)
	}
	if event.Metadata == nil {
		event.Metadata = map[string]any{}
	}
	store.auditEvents = append(store.auditEvents, event)
}

func filterAuditEvents(events []AuditEvent, filter AuditEventFilter) []AuditEvent {
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	action := strings.TrimSpace(filter.Action)
	entityType := strings.TrimSpace(filter.EntityType)
	actorID := strings.TrimSpace(filter.ActorID)
	sort.SliceStable(events, func(left, right int) bool {
		return events[left].OccurredAt > events[right].OccurredAt
	})
	result := make([]AuditEvent, 0, len(events))
	for _, event := range events {
		if action != "" && event.Action != action {
			continue
		}
		if entityType != "" && event.EntityType != entityType {
			continue
		}
		if actorID != "" && event.Actor.ID != actorID {
			continue
		}
		if actorRole := strings.TrimSpace(filter.ActorRole); actorRole != "" && event.Actor.Role != actorRole {
			continue
		}
		if viewerRole := strings.TrimSpace(filter.ViewerRole); viewerRole != "" && !VisibleAuditEventForRole(event, viewerRole) {
			continue
		}
		if from := strings.TrimSpace(filter.From); from != "" && event.OccurredAt < from {
			continue
		}
		if to := strings.TrimSpace(filter.To); to != "" && event.OccurredAt > to {
			continue
		}
		if query != "" {
			metadata, _ := json.Marshal(event.Metadata)
			searchable := strings.ToLower(strings.Join([]string{
				event.EventID, event.OperationID, event.EntityType, event.EntityID,
				event.Action, event.Actor.ID, event.Actor.Role, event.Actor.DisplayName, string(metadata),
			}, " "))
			if !strings.Contains(searchable, query) {
				continue
			}
		}
		result = append(result, event)
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}
	if len(result) > limit {
		result = result[:limit]
	}
	return result
}
