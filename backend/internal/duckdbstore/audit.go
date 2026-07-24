package duckdbstore

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func (store *Store) ListAuditEvents(filter fixture.AuditEventFilter) ([]fixture.AuditEvent, error) {
	rows, err := store.db.QueryContext(context.Background(), `
		SELECT event_id, operation_id, entity_type, entity_id, action,
		       actor_id, actor_role, COALESCE(actor_name, ''),
		       metadata::VARCHAR, occurred_at::VARCHAR
		FROM audit_events
		WHERE tenant_id = ?
		ORDER BY occurred_at DESC, event_id DESC`, store.tenantID)
	if err != nil {
		return nil, fmt.Errorf("list audit events: %w", err)
	}
	defer rows.Close()
	events := make([]fixture.AuditEvent, 0)
	for rows.Next() {
		var event fixture.AuditEvent
		var metadataJSON string
		if err := rows.Scan(
			&event.EventID, &event.OperationID, &event.EntityType, &event.EntityID, &event.Action,
			&event.Actor.ID, &event.Actor.Role, &event.Actor.DisplayName, &metadataJSON, &event.OccurredAt,
		); err != nil {
			return nil, fmt.Errorf("scan audit event: %w", err)
		}
		event.Metadata = make(map[string]any)
		if err := json.Unmarshal([]byte(metadataJSON), &event.Metadata); err != nil {
			return nil, fmt.Errorf("decode audit event metadata: %w", err)
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate audit events: %w", err)
	}
	return filterAuditEventsForStore(events, filter), nil
}

func filterAuditEventsForStore(events []fixture.AuditEvent, filter fixture.AuditEventFilter) []fixture.AuditEvent {
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	action := strings.TrimSpace(filter.Action)
	entityType := strings.TrimSpace(filter.EntityType)
	actorID := strings.TrimSpace(filter.ActorID)
	filtered := make([]fixture.AuditEvent, 0, len(events))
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
		if query != "" {
			payload, _ := json.Marshal(event)
			if !strings.Contains(strings.ToLower(string(payload)), query) {
				continue
			}
		}
		filtered = append(filtered, event)
	}
	limit := filter.Limit
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	if len(filtered) > limit {
		filtered = filtered[:limit]
	}
	return filtered
}
