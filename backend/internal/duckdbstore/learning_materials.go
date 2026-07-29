package duckdbstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func (store *Store) ListLearningMaterials(filter fixture.LearningMaterialFilter) ([]fixture.LearningMaterial, error) {
	rows, err := store.db.QueryContext(context.Background(), `
		SELECT payload::VARCHAR
		FROM learning_material_catalog
		WHERE tenant_id = ?
		ORDER BY position, id`, store.tenantID)
	if err != nil {
		return nil, fmt.Errorf("list learning materials: %w", err)
	}
	defer rows.Close()
	view := fixture.NewLearningMaterialStoreWithItems(nil)
	items := make([]fixture.LearningMaterial, 0)
	for rows.Next() {
		var payload string
		var item fixture.LearningMaterial
		if err := rows.Scan(&payload); err != nil {
			return nil, fmt.Errorf("scan learning material: %w", err)
		}
		if err := json.Unmarshal([]byte(payload), &item); err != nil {
			return nil, fmt.Errorf("decode learning material: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate learning materials: %w", err)
	}
	view = fixture.NewLearningMaterialStoreWithItems(items)
	return view.ListLearningMaterials(filter)
}

func (store *Store) CreateLearningMaterial(input fixture.LearningMaterialCreateInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningMaterialOperationResult, error) {
	return store.runLearningMaterialOperation("", "learning_material_creation", "learning_material_created", actor, now, input.Reason,
		func(view *fixture.LearningMaterialStore) (fixture.LearningMaterialOperationResult, error) {
			return view.CreateLearningMaterial(input, actor, now)
		})
}

func (store *Store) UpdateLearningMaterial(id string, input fixture.LearningMaterialUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningMaterialOperationResult, error) {
	return store.runLearningMaterialOperation(id, "learning_material_update", "learning_material_updated", actor, now, input.Reason,
		func(view *fixture.LearningMaterialStore) (fixture.LearningMaterialOperationResult, error) {
			return view.UpdateLearningMaterial(id, input, actor, now)
		})
}

func (store *Store) ArchiveLearningMaterial(id string, input fixture.LearningMaterialArchiveInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningMaterialOperationResult, error) {
	return store.runLearningMaterialOperation(id, "learning_material_archive", "learning_material_archived", actor, now, input.Reason,
		func(view *fixture.LearningMaterialStore) (fixture.LearningMaterialOperationResult, error) {
			return view.ArchiveLearningMaterial(id, input, actor, now)
		})
}

func (store *Store) PublishLearningMaterial(id string, input fixture.LearningMaterialPublishInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningMaterialOperationResult, error) {
	return store.runLearningMaterialOperation(id, "learning_material_publish", "learning_material_published", actor, now, input.Reason,
		func(view *fixture.LearningMaterialStore) (fixture.LearningMaterialOperationResult, error) {
			return view.PublishLearningMaterial(id, input, actor, now)
		})
}

func (store *Store) SetLearningMaterialMedia(id string, input fixture.LearningMaterialMediaInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningMaterialOperationResult, error) {
	return store.runLearningMaterialOperation(id, "learning_material_media_update", "learning_material_media_updated", actor, now, input.Reason,
		func(view *fixture.LearningMaterialStore) (fixture.LearningMaterialOperationResult, error) {
			return view.SetLearningMaterialMedia(id, input, actor, now)
		})
}

func (store *Store) ClearLearningMaterialMedia(id string, input fixture.LearningMaterialArchiveInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningMaterialOperationResult, error) {
	return store.runLearningMaterialOperation(id, "learning_material_media_clear", "learning_material_media_cleared", actor, now, input.Reason,
		func(view *fixture.LearningMaterialStore) (fixture.LearningMaterialOperationResult, error) {
			return view.ClearLearningMaterialMedia(id, input, actor, now)
		})
}

type learningMaterialMutation func(*fixture.LearningMaterialStore) (fixture.LearningMaterialOperationResult, error)

func (store *Store) runLearningMaterialOperation(id, operationType, action string, actor fixture.ReviewActor, now time.Time, reason string, mutate learningMaterialMutation) (fixture.LearningMaterialOperationResult, error) {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()
	ctx := context.Background()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fixture.LearningMaterialOperationResult{}, fmt.Errorf("begin learning material operation: %w", err)
	}
	defer tx.Rollback()
	items, err := loadLearningMaterialsForWrite(ctx, tx, store.tenantID)
	if err != nil {
		return fixture.LearningMaterialOperationResult{}, err
	}
	view := fixture.NewLearningMaterialStoreWithItems(items)
	var before *fixture.LearningMaterial
	if id != "" {
		item, ok, getErr := view.GetLearningMaterial(id)
		if getErr != nil {
			return fixture.LearningMaterialOperationResult{}, getErr
		}
		if ok {
			before = &item
		}
	}
	result, err := mutate(view)
	if err != nil {
		return fixture.LearningMaterialOperationResult{}, err
	}
	after, ok, err := view.GetLearningMaterial(result.EntityID)
	if err != nil || !ok {
		return fixture.LearningMaterialOperationResult{}, fmt.Errorf("mutated learning material %q disappeared", result.EntityID)
	}
	payload, err := json.Marshal(after)
	if err != nil {
		return fixture.LearningMaterialOperationResult{}, fmt.Errorf("encode learning material: %w", err)
	}
	if err := insertOperation(ctx, tx, store.tenantID, result.OperationID, operationType, "learning_material", result.EntityID, actor, now); err != nil {
		return fixture.LearningMaterialOperationResult{}, err
	}
	if before == nil {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO learning_material_catalog(tenant_id, id, course_id, position, status, version, payload, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, CAST(? AS JSON), ?, ?)`,
			store.tenantID, after.ID, after.CourseID, after.Position, after.Status, after.Version, string(payload), now.UTC(), now.UTC()); err != nil {
			return fixture.LearningMaterialOperationResult{}, fmt.Errorf("insert learning material: %w", err)
		}
	} else {
		update, err := tx.ExecContext(ctx, `
			UPDATE learning_material_catalog SET course_id = ?, position = ?, status = ?, version = ?, payload = CAST(? AS JSON), updated_at = ?
			WHERE tenant_id = ? AND id = ? AND version = ?`,
			after.CourseID, after.Position, after.Status, after.Version, string(payload), now.UTC(), store.tenantID, after.ID, before.Version)
		if err != nil {
			return fixture.LearningMaterialOperationResult{}, fmt.Errorf("update learning material: %w", err)
		}
		affected, _ := update.RowsAffected()
		if affected != 1 {
			return fixture.LearningMaterialOperationResult{}, &fixture.PracticeError{Code: "version_conflict", Message: "Материал уже изменён. Обновите данные и повторите действие."}
		}
	}
	var beforePayload json.RawMessage
	if before != nil {
		beforePayload, _ = json.Marshal(before)
	}
	if err := insertAuditEvent(ctx, tx, auditEvent{
		EventID: result.OperationID + "-learning-material", OperationID: result.OperationID,
		TenantID: store.tenantID, EntityType: "learning_material", EntityID: result.EntityID,
		Action: action, Actor: actor, Before: beforePayload, After: payload,
		Metadata: map[string]any{"reason": strings.TrimSpace(reason)}, OccurredAt: now,
	}); err != nil {
		return fixture.LearningMaterialOperationResult{}, err
	}
	if err := completeEmployeeOperation(ctx, tx, store.tenantID, result.OperationID, now); err != nil {
		return fixture.LearningMaterialOperationResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return fixture.LearningMaterialOperationResult{}, fmt.Errorf("commit learning material operation: %w", err)
	}
	return result, nil
}

func loadLearningMaterialsForWrite(ctx context.Context, tx *sql.Tx, tenantID string) ([]fixture.LearningMaterial, error) {
	rows, err := tx.QueryContext(ctx, `SELECT payload::VARCHAR FROM learning_material_catalog WHERE tenant_id = ? ORDER BY position, id`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("load learning materials: %w", err)
	}
	defer rows.Close()
	items := make([]fixture.LearningMaterial, 0)
	for rows.Next() {
		var payload string
		var item fixture.LearningMaterial
		if err := rows.Scan(&payload); err != nil {
			return nil, fmt.Errorf("scan learning material: %w", err)
		}
		if err := json.Unmarshal([]byte(payload), &item); err != nil {
			return nil, fmt.Errorf("decode learning material: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate learning materials: %w", err)
	}
	return items, nil
}

func (store *Store) GetLearningMaterial(id string) (fixture.LearningMaterial, bool, error) {
	var payload string
	err := store.db.QueryRowContext(context.Background(), `
		SELECT payload::VARCHAR
		FROM learning_material_catalog
		WHERE tenant_id = ? AND id = ?`, store.tenantID, strings.TrimSpace(id)).Scan(&payload)
	if err == sql.ErrNoRows {
		return fixture.LearningMaterial{}, false, nil
	}
	if err != nil {
		return fixture.LearningMaterial{}, false, fmt.Errorf("get learning material: %w", err)
	}
	var item fixture.LearningMaterial
	if err := json.Unmarshal([]byte(payload), &item); err != nil {
		return fixture.LearningMaterial{}, false, fmt.Errorf("decode learning material: %w", err)
	}
	return item, true, nil
}
