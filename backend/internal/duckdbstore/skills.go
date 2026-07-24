package duckdbstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func (store *Store) ListSkills(includeArchived bool) ([]fixture.Skill, error) {
	query := `SELECT payload::VARCHAR FROM skill_catalog WHERE tenant_id = ?`
	args := []any{store.tenantID}
	if !includeArchived {
		query += " AND status <> 'archived'"
	}
	query += " ORDER BY position, id"
	rows, err := store.db.QueryContext(context.Background(), query, args...)
	if err != nil {
		return nil, fmt.Errorf("list skills: %w", err)
	}
	defer rows.Close()
	items := make([]fixture.Skill, 0)
	for rows.Next() {
		var payload string
		var skill fixture.Skill
		if err := rows.Scan(&payload); err != nil {
			return nil, fmt.Errorf("scan skill: %w", err)
		}
		if err := json.Unmarshal([]byte(payload), &skill); err != nil {
			return nil, fmt.Errorf("decode skill: %w", err)
		}
		items = append(items, skill)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate skills: %w", err)
	}
	return items, nil
}

func (store *Store) GetSkill(id string) (fixture.Skill, bool, error) {
	var payload string
	err := store.db.QueryRowContext(context.Background(), `
		SELECT payload::VARCHAR FROM skill_catalog WHERE tenant_id = ? AND id = ?`,
		store.tenantID, id).Scan(&payload)
	if err == sql.ErrNoRows {
		return fixture.Skill{}, false, nil
	}
	if err != nil {
		return fixture.Skill{}, false, fmt.Errorf("get skill: %w", err)
	}
	var skill fixture.Skill
	if err := json.Unmarshal([]byte(payload), &skill); err != nil {
		return fixture.Skill{}, false, fmt.Errorf("decode skill: %w", err)
	}
	return skill, true, nil
}

func (store *Store) ListSkillKits() ([]fixture.SkillKit, error) {
	rows, err := store.db.QueryContext(context.Background(), `
		SELECT payload::VARCHAR FROM skill_kits WHERE tenant_id = ? ORDER BY position, id`, store.tenantID)
	if err != nil {
		return nil, fmt.Errorf("list skill kits: %w", err)
	}
	defer rows.Close()
	items := make([]fixture.SkillKit, 0)
	for rows.Next() {
		var payload string
		var kit fixture.SkillKit
		if err := rows.Scan(&payload); err != nil {
			return nil, fmt.Errorf("scan skill kit: %w", err)
		}
		if err := json.Unmarshal([]byte(payload), &kit); err != nil {
			return nil, fmt.Errorf("decode skill kit: %w", err)
		}
		items = append(items, kit)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate skill kits: %w", err)
	}
	return items, nil
}

func (store *Store) GetSkillKit(id string) (fixture.SkillKit, bool, error) {
	var payload string
	err := store.db.QueryRowContext(context.Background(), `
		SELECT payload::VARCHAR FROM skill_kits WHERE tenant_id = ? AND id = ?`,
		store.tenantID, id).Scan(&payload)
	if err == sql.ErrNoRows {
		return fixture.SkillKit{}, false, nil
	}
	if err != nil {
		return fixture.SkillKit{}, false, fmt.Errorf("get skill kit: %w", err)
	}
	var kit fixture.SkillKit
	if err := json.Unmarshal([]byte(payload), &kit); err != nil {
		return fixture.SkillKit{}, false, fmt.Errorf("decode skill kit: %w", err)
	}
	return kit, true, nil
}

func (store *Store) CreateSkill(input fixture.SkillCreateInput, actor fixture.ReviewActor, now time.Time) (fixture.SkillOperationResult, error) {
	return store.runSkillOperation("", "skill_creation", "skill_created", actor, now, func(view *fixture.SkillStore) (fixture.SkillOperationResult, error) {
		return view.CreateSkill(input, actor, now)
	}, input.Reason, false)
}

func (store *Store) UpdateSkill(id string, input fixture.SkillUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.SkillOperationResult, error) {
	return store.runSkillOperation(id, "skill_update", "skill_updated", actor, now, func(view *fixture.SkillStore) (fixture.SkillOperationResult, error) {
		return view.UpdateSkill(id, input, actor, now)
	}, input.Reason, false)
}

func (store *Store) ArchiveSkill(id string, input fixture.SkillArchiveInput, actor fixture.ReviewActor, now time.Time) (fixture.SkillOperationResult, error) {
	return store.runSkillOperation(id, "skill_archive", "skill_archived", actor, now, func(view *fixture.SkillStore) (fixture.SkillOperationResult, error) {
		return view.ArchiveSkill(id, input, actor, now)
	}, input.Reason, true)
}

type skillMutation func(*fixture.SkillStore) (fixture.SkillOperationResult, error)

func (store *Store) runSkillOperation(id, operationType, action string, actor fixture.ReviewActor, now time.Time, mutate skillMutation, reason string, checkUsage bool) (fixture.SkillOperationResult, error) {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()
	ctx := context.Background()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fixture.SkillOperationResult{}, fmt.Errorf("begin skill operation: %w", err)
	}
	defer tx.Rollback()
	skills, err := loadSkillsForWrite(ctx, tx, store.tenantID)
	if err != nil {
		return fixture.SkillOperationResult{}, err
	}
	kits, err := loadSkillKitsForWrite(ctx, tx, store.tenantID)
	if err != nil {
		return fixture.SkillOperationResult{}, err
	}
	view := fixture.NewSkillStoreWithItems(skills, kits)
	var before *fixture.Skill
	if id != "" {
		skill, ok, err := view.GetSkill(id)
		if err != nil {
			return fixture.SkillOperationResult{}, err
		}
		if ok {
			before = &skill
		}
	}
	if checkUsage && before != nil {
		used, err := skillUsedByEmployee(ctx, tx, store.tenantID, before.ID)
		if err != nil {
			return fixture.SkillOperationResult{}, err
		}
		if used {
			return fixture.SkillOperationResult{}, &fixture.PracticeError{Code: "skill_in_use", Message: "Навык связан с комплектом или карточкой сотрудника и не может быть архивирован."}
		}
	}
	result, err := mutate(view)
	if err != nil {
		return fixture.SkillOperationResult{}, err
	}
	after, ok, err := view.GetSkill(result.EntityID)
	if err != nil || !ok {
		return fixture.SkillOperationResult{}, fmt.Errorf("mutated skill %q disappeared", result.EntityID)
	}
	payload, err := json.Marshal(after)
	if err != nil {
		return fixture.SkillOperationResult{}, fmt.Errorf("encode skill: %w", err)
	}
	if err := insertOperation(ctx, tx, store.tenantID, result.OperationID, operationType, "skill", result.EntityID, actor, now); err != nil {
		return fixture.SkillOperationResult{}, err
	}
	if before == nil {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO skill_catalog(tenant_id, id, code, position, status, version, payload, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, CAST(? AS JSON), ?, ?)`,
			store.tenantID, after.ID, after.Code, after.Position, after.Status, after.Version, string(payload), now.UTC(), now.UTC()); err != nil {
			return fixture.SkillOperationResult{}, fmt.Errorf("insert skill: %w", err)
		}
	} else {
		update, err := tx.ExecContext(ctx, `
			UPDATE skill_catalog SET position = ?, status = ?, version = ?, payload = CAST(? AS JSON), updated_at = ?
			WHERE tenant_id = ? AND id = ? AND version = ?`,
			after.Position, after.Status, after.Version, string(payload), now.UTC(), store.tenantID, after.ID, before.Version)
		if err != nil {
			return fixture.SkillOperationResult{}, fmt.Errorf("update skill: %w", err)
		}
		affected, _ := update.RowsAffected()
		if affected != 1 {
			return fixture.SkillOperationResult{}, &fixture.PracticeError{Code: "version_conflict", Message: "Навык был изменён. Обновите данные и повторите действие."}
		}
	}
	var beforePayload json.RawMessage
	if before != nil {
		beforePayload, _ = json.Marshal(before)
	}
	if err := insertAuditEvent(ctx, tx, auditEvent{
		EventID: result.OperationID + "-skill", OperationID: result.OperationID,
		TenantID: store.tenantID, EntityType: "skill", EntityID: result.EntityID,
		Action: action, Actor: actor, Before: beforePayload, After: payload,
		Metadata: map[string]any{"reason": reason}, OccurredAt: now,
	}); err != nil {
		return fixture.SkillOperationResult{}, err
	}
	if err := completeEmployeeOperation(ctx, tx, store.tenantID, result.OperationID, now); err != nil {
		return fixture.SkillOperationResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return fixture.SkillOperationResult{}, fmt.Errorf("commit skill operation: %w", err)
	}
	return result, nil
}

func loadSkillsForWrite(ctx context.Context, tx *sql.Tx, tenantID string) ([]fixture.Skill, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT payload::VARCHAR FROM skill_catalog WHERE tenant_id = ? ORDER BY position, id`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("load skills: %w", err)
	}
	defer rows.Close()
	items := make([]fixture.Skill, 0)
	for rows.Next() {
		var payload string
		var skill fixture.Skill
		if err := rows.Scan(&payload); err != nil {
			return nil, fmt.Errorf("scan skill: %w", err)
		}
		if err := json.Unmarshal([]byte(payload), &skill); err != nil {
			return nil, fmt.Errorf("decode skill: %w", err)
		}
		items = append(items, skill)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate skills: %w", err)
	}
	return items, nil
}

func loadSkillKitsForWrite(ctx context.Context, tx *sql.Tx, tenantID string) ([]fixture.SkillKit, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT payload::VARCHAR FROM skill_kits WHERE tenant_id = ? ORDER BY position, id`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("load skill kits: %w", err)
	}
	defer rows.Close()
	items := make([]fixture.SkillKit, 0)
	for rows.Next() {
		var payload string
		var kit fixture.SkillKit
		if err := rows.Scan(&payload); err != nil {
			return nil, fmt.Errorf("scan skill kit: %w", err)
		}
		if err := json.Unmarshal([]byte(payload), &kit); err != nil {
			return nil, fmt.Errorf("decode skill kit: %w", err)
		}
		items = append(items, kit)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate skill kits: %w", err)
	}
	return items, nil
}

func skillUsedByEmployee(ctx context.Context, tx *sql.Tx, tenantID, skillID string) (bool, error) {
	rows, err := tx.QueryContext(ctx, `SELECT payload::VARCHAR FROM employees WHERE tenant_id = ?`, tenantID)
	if err != nil {
		return false, fmt.Errorf("load employees for skill usage: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var payload string
		var document struct {
			Skills []struct {
				ID string `json:"id"`
			} `json:"skills"`
		}
		if err := rows.Scan(&payload); err != nil {
			return false, fmt.Errorf("scan employee for skill usage: %w", err)
		}
		if json.Unmarshal([]byte(payload), &document) != nil {
			continue
		}
		for _, item := range document.Skills {
			if item.ID == skillID {
				return true, nil
			}
		}
	}
	if err := rows.Err(); err != nil {
		return false, fmt.Errorf("iterate employees for skill usage: %w", err)
	}
	return false, nil
}
