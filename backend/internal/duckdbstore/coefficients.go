package duckdbstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func (store *Store) ListCoefficientLevels() ([]fixture.CoefficientLevel, error) {
	rows, err := store.db.QueryContext(context.Background(), `
		SELECT payload::VARCHAR
		FROM coefficient_catalog
		WHERE tenant_id = ?
		ORDER BY position, id`, store.tenantID)
	if err != nil {
		return nil, fmt.Errorf("list coefficient levels: %w", err)
	}
	defer rows.Close()
	items := make([]fixture.CoefficientLevel, 0)
	for rows.Next() {
		var payload string
		var item fixture.CoefficientLevel
		if err := rows.Scan(&payload); err != nil {
			return nil, fmt.Errorf("scan coefficient level: %w", err)
		}
		if err := json.Unmarshal([]byte(payload), &item); err != nil {
			return nil, fmt.Errorf("decode coefficient level: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate coefficient levels: %w", err)
	}
	return items, nil
}

func (store *Store) GetCoefficientLevel(id string) (fixture.CoefficientLevel, bool, error) {
	var payload string
	err := store.db.QueryRowContext(context.Background(), `
		SELECT payload::VARCHAR
		FROM coefficient_catalog
		WHERE tenant_id = ? AND id = ?`, store.tenantID, id).Scan(&payload)
	if err == sql.ErrNoRows {
		return fixture.CoefficientLevel{}, false, nil
	}
	if err != nil {
		return fixture.CoefficientLevel{}, false, fmt.Errorf("get coefficient level: %w", err)
	}
	var item fixture.CoefficientLevel
	if err := json.Unmarshal([]byte(payload), &item); err != nil {
		return fixture.CoefficientLevel{}, false, fmt.Errorf("decode coefficient level: %w", err)
	}
	return item, true, nil
}

func (store *Store) UpdateCoefficientLabel(id string, input fixture.CoefficientLabelUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.CoefficientOperationResult, error) {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()
	ctx := context.Background()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fixture.CoefficientOperationResult{}, fmt.Errorf("begin coefficient operation: %w", err)
	}
	defer tx.Rollback()
	items, err := loadCoefficientLevelsForWrite(ctx, tx, store.tenantID)
	if err != nil {
		return fixture.CoefficientOperationResult{}, err
	}
	view := fixture.NewCoefficientStoreWithItems(items, nil)
	before, ok, err := view.GetCoefficientLevel(id)
	if err != nil || !ok {
		return fixture.CoefficientOperationResult{}, &fixture.PracticeError{Code: "not_found", Message: "Коэффициент не найден."}
	}
	result, err := view.UpdateCoefficientLabel(id, input, actor, now)
	if err != nil {
		return fixture.CoefficientOperationResult{}, err
	}
	after, ok, err := view.GetCoefficientLevel(id)
	if err != nil || !ok {
		return fixture.CoefficientOperationResult{}, fmt.Errorf("mutated coefficient %q disappeared", id)
	}
	payload, err := json.Marshal(after)
	if err != nil {
		return fixture.CoefficientOperationResult{}, fmt.Errorf("encode coefficient: %w", err)
	}
	if err := insertOperation(ctx, tx, store.tenantID, result.OperationID, "coefficient_label_update", "coefficient_level", id, actor, now); err != nil {
		return fixture.CoefficientOperationResult{}, err
	}
	update, err := tx.ExecContext(ctx, `
		UPDATE coefficient_catalog
		SET version = ?, payload = CAST(? AS JSON), updated_at = ?
		WHERE tenant_id = ? AND id = ? AND version = ?`,
		after.Version, string(payload), now.UTC(), store.tenantID, id, before.Version)
	if err != nil {
		return fixture.CoefficientOperationResult{}, fmt.Errorf("update coefficient label: %w", err)
	}
	affected, _ := update.RowsAffected()
	if affected != 1 {
		return fixture.CoefficientOperationResult{}, &fixture.PracticeError{Code: "version_conflict", Message: "Коэффициент был изменён. Обновите данные и повторите действие."}
	}
	beforePayload, _ := json.Marshal(before)
	if err := insertAuditEvent(ctx, tx, auditEvent{
		EventID: result.OperationID + "-coefficient", OperationID: result.OperationID,
		TenantID: store.tenantID, EntityType: "coefficient_level", EntityID: id,
		Action: "coefficient_label_updated", Actor: actor, Before: beforePayload, After: payload,
		Metadata: map[string]any{"reason": input.Reason}, OccurredAt: now,
	}); err != nil {
		return fixture.CoefficientOperationResult{}, err
	}
	if err := completeEmployeeOperation(ctx, tx, store.tenantID, result.OperationID, now); err != nil {
		return fixture.CoefficientOperationResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return fixture.CoefficientOperationResult{}, fmt.Errorf("commit coefficient operation: %w", err)
	}
	return result, nil
}

func loadCoefficientLevelsForWrite(ctx context.Context, tx *sql.Tx, tenantID string) ([]fixture.CoefficientLevel, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT payload::VARCHAR
		FROM coefficient_catalog
		WHERE tenant_id = ?
		ORDER BY position, id`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("load coefficient levels: %w", err)
	}
	defer rows.Close()
	items := make([]fixture.CoefficientLevel, 0)
	for rows.Next() {
		var payload string
		var item fixture.CoefficientLevel
		if err := rows.Scan(&payload); err != nil {
			return nil, fmt.Errorf("scan coefficient level: %w", err)
		}
		if err := json.Unmarshal([]byte(payload), &item); err != nil {
			return nil, fmt.Errorf("decode coefficient level: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate coefficient levels: %w", err)
	}
	return items, nil
}
