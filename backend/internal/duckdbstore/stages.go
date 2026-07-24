package duckdbstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func (store *Store) ListStages(includeArchived bool) ([]fixture.DevelopmentStage, error) {
	query := `SELECT payload::VARCHAR FROM development_stages WHERE tenant_id = ?`
	args := []any{store.tenantID}
	if !includeArchived {
		query += " AND status <> 'archived'"
	}
	query += " ORDER BY position, id"
	rows, err := store.db.QueryContext(context.Background(), query, args...)
	if err != nil {
		return nil, fmt.Errorf("list development stages: %w", err)
	}
	defer rows.Close()
	items := make([]fixture.DevelopmentStage, 0)
	for rows.Next() {
		var payload string
		var stage fixture.DevelopmentStage
		if err := rows.Scan(&payload); err != nil {
			return nil, fmt.Errorf("scan development stage: %w", err)
		}
		if err := json.Unmarshal([]byte(payload), &stage); err != nil {
			return nil, fmt.Errorf("decode development stage: %w", err)
		}
		items = append(items, stage)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate development stages: %w", err)
	}
	return items, nil
}

func (store *Store) GetStage(id string) (fixture.DevelopmentStage, bool, error) {
	var payload string
	err := store.db.QueryRowContext(context.Background(), `
		SELECT payload::VARCHAR FROM development_stages WHERE tenant_id = ? AND id = ?`,
		store.tenantID, id).Scan(&payload)
	if err == sql.ErrNoRows {
		return fixture.DevelopmentStage{}, false, nil
	}
	if err != nil {
		return fixture.DevelopmentStage{}, false, fmt.Errorf("get development stage: %w", err)
	}
	var stage fixture.DevelopmentStage
	if err := json.Unmarshal([]byte(payload), &stage); err != nil {
		return fixture.DevelopmentStage{}, false, fmt.Errorf("decode development stage: %w", err)
	}
	return stage, true, nil
}

func (store *Store) CreateStage(input fixture.StageCreateInput, actor fixture.ReviewActor, now time.Time) (fixture.StageOperationResult, error) {
	return store.runStageOperation("", "stage_creation", "stage_created", actor, now, func(view *fixture.StageStore) (fixture.StageOperationResult, error) {
		return view.CreateStage(input, actor, now)
	}, input.Reason, false)
}

func (store *Store) UpdateStage(id string, input fixture.StageUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.StageOperationResult, error) {
	return store.runStageOperation(id, "stage_update", "stage_updated", actor, now, func(view *fixture.StageStore) (fixture.StageOperationResult, error) {
		return view.UpdateStage(id, input, actor, now)
	}, input.Reason, false)
}

func (store *Store) ArchiveStage(id string, input fixture.StageArchiveInput, actor fixture.ReviewActor, now time.Time) (fixture.StageOperationResult, error) {
	return store.runStageOperation(id, "stage_archive", "stage_archived", actor, now, func(view *fixture.StageStore) (fixture.StageOperationResult, error) {
		return view.ArchiveStage(id, input, actor, now)
	}, input.Reason, true)
}

type stageMutation func(*fixture.StageStore) (fixture.StageOperationResult, error)

func (store *Store) runStageOperation(id, operationType, action string, actor fixture.ReviewActor, now time.Time, mutate stageMutation, reason string, checkUsage bool) (fixture.StageOperationResult, error) {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()
	ctx := context.Background()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fixture.StageOperationResult{}, fmt.Errorf("begin stage operation: %w", err)
	}
	defer tx.Rollback()
	items, err := loadStagesForWrite(ctx, tx, store.tenantID)
	if err != nil {
		return fixture.StageOperationResult{}, err
	}
	view := fixture.NewStageStoreWithItems(items)
	var before *fixture.DevelopmentStage
	if id != "" {
		stage, ok, err := view.GetStage(id)
		if err != nil {
			return fixture.StageOperationResult{}, err
		}
		if ok {
			before = &stage
		}
	}
	if checkUsage && before != nil {
		var used int
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM employees
			WHERE tenant_id = ? AND (
			  json_extract_string(payload, '$.stage.id') = ?
			  OR json_extract_string(payload, '$.stage.title') = ?
			)`, store.tenantID, before.ID, before.Title).Scan(&used); err != nil {
			return fixture.StageOperationResult{}, fmt.Errorf("check stage usage: %w", err)
		}
		if used > 0 {
			return fixture.StageOperationResult{}, &fixture.PracticeError{Code: "stage_in_use", Message: "Этап используется в карточках сотрудников и не может быть архивирован."}
		}
	}
	result, err := mutate(view)
	if err != nil {
		return fixture.StageOperationResult{}, err
	}
	after, ok, err := view.GetStage(result.EntityID)
	if err != nil || !ok {
		return fixture.StageOperationResult{}, fmt.Errorf("mutated stage %q disappeared", result.EntityID)
	}
	payload, err := json.Marshal(after)
	if err != nil {
		return fixture.StageOperationResult{}, fmt.Errorf("encode development stage: %w", err)
	}
	if err := insertOperation(ctx, tx, store.tenantID, result.OperationID, operationType, "development_stage", result.EntityID, actor, now); err != nil {
		return fixture.StageOperationResult{}, err
	}
	if before == nil {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO development_stages(tenant_id, id, code, position, status, version, payload, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, CAST(? AS JSON), ?, ?)`,
			store.tenantID, after.ID, after.Code, after.Position, after.Status, after.Version, string(payload), now.UTC(), now.UTC()); err != nil {
			return fixture.StageOperationResult{}, fmt.Errorf("insert development stage: %w", err)
		}
	} else {
		update, err := tx.ExecContext(ctx, `
			UPDATE development_stages SET position = ?, status = ?, version = ?, payload = CAST(? AS JSON), updated_at = ?
			WHERE tenant_id = ? AND id = ? AND version = ?`,
			after.Position, after.Status, after.Version, string(payload), now.UTC(), store.tenantID, after.ID, before.Version)
		if err != nil {
			return fixture.StageOperationResult{}, fmt.Errorf("update development stage: %w", err)
		}
		affected, _ := update.RowsAffected()
		if affected != 1 {
			return fixture.StageOperationResult{}, &fixture.PracticeError{Code: "version_conflict", Message: "Этап был изменён. Обновите данные и повторите действие."}
		}
	}
	var beforePayload json.RawMessage
	if before != nil {
		beforePayload, _ = json.Marshal(before)
	}
	if err := insertAuditEvent(ctx, tx, auditEvent{
		EventID: result.OperationID + "-stage", OperationID: result.OperationID,
		TenantID: store.tenantID, EntityType: "development_stage", EntityID: result.EntityID,
		Action: action, Actor: actor, Before: beforePayload, After: payload,
		Metadata: map[string]any{"reason": reason}, OccurredAt: now,
	}); err != nil {
		return fixture.StageOperationResult{}, err
	}
	if err := completeEmployeeOperation(ctx, tx, store.tenantID, result.OperationID, now); err != nil {
		return fixture.StageOperationResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return fixture.StageOperationResult{}, fmt.Errorf("commit stage operation: %w", err)
	}
	return result, nil
}

func loadStagesForWrite(ctx context.Context, tx *sql.Tx, tenantID string) ([]fixture.DevelopmentStage, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT payload::VARCHAR FROM development_stages WHERE tenant_id = ? ORDER BY position, id`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("load development stages: %w", err)
	}
	defer rows.Close()
	items := make([]fixture.DevelopmentStage, 0)
	for rows.Next() {
		var payload string
		var stage fixture.DevelopmentStage
		if err := rows.Scan(&payload); err != nil {
			return nil, fmt.Errorf("scan development stage: %w", err)
		}
		if err := json.Unmarshal([]byte(payload), &stage); err != nil {
			return nil, fmt.Errorf("decode development stage: %w", err)
		}
		items = append(items, stage)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate development stages: %w", err)
	}
	return items, nil
}
