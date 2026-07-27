package duckdbstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func (store *Store) ListAuditEvents(filter fixture.AuditEventFilter) ([]fixture.AuditEvent, error) {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()
	ctx := context.Background()
	if _, err := store.db.ExecContext(ctx, `
		DELETE FROM audit_pii_payloads WHERE tenant_id = ? AND expires_at <= current_timestamp`, store.tenantID); err != nil {
		return nil, fmt.Errorf("purge expired audit PII: %w", err)
	}
	rows, err := store.db.QueryContext(ctx, `
		SELECT event_id, operation_id, entity_type, entity_id, action,
		       actor_id, actor_role, COALESCE(actor_name, ''),
		       events.metadata::VARCHAR,
		       CASE WHEN pii.expires_at > current_timestamp THEN pii.payload::VARCHAR ELSE NULL END,
		       events.occurred_at::VARCHAR
		FROM audit_events events
		LEFT JOIN audit_pii_payloads pii
		  ON pii.event_id = events.event_id AND pii.tenant_id = events.tenant_id
		WHERE events.tenant_id = ?
		ORDER BY occurred_at DESC, event_id DESC`, store.tenantID)
	if err != nil {
		return nil, fmt.Errorf("list audit events: %w", err)
	}
	defer rows.Close()
	events := make([]fixture.AuditEvent, 0)
	for rows.Next() {
		var event fixture.AuditEvent
		var metadataJSON string
		var piiJSON sql.NullString
		if err := rows.Scan(
			&event.EventID, &event.OperationID, &event.EntityType, &event.EntityID, &event.Action,
			&event.Actor.ID, &event.Actor.Role, &event.Actor.DisplayName, &metadataJSON, &piiJSON, &event.OccurredAt,
		); err != nil {
			return nil, fmt.Errorf("scan audit event: %w", err)
		}
		event.Metadata = make(map[string]any)
		if err := json.Unmarshal([]byte(metadataJSON), &event.Metadata); err != nil {
			return nil, fmt.Errorf("decode audit event metadata: %w", err)
		}
		if piiJSON.Valid {
			var piiChanges any
			if err := json.Unmarshal([]byte(piiJSON.String), &piiChanges); err != nil {
				return nil, fmt.Errorf("decode audit PII metadata: %w", err)
			}
			event.Metadata["piiChanges"] = piiChanges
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
		if actorRole := strings.TrimSpace(filter.ActorRole); actorRole != "" && event.Actor.Role != actorRole {
			continue
		}
		if viewerRole := strings.TrimSpace(filter.ViewerRole); viewerRole != "" && !fixture.VisibleAuditEventForRole(event, viewerRole) {
			continue
		}
		if from := strings.TrimSpace(filter.From); from != "" && event.OccurredAt < from {
			continue
		}
		if to := strings.TrimSpace(filter.To); to != "" && event.OccurredAt > to {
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
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}
	if len(filtered) > limit {
		filtered = filtered[:limit]
	}
	return filtered
}
