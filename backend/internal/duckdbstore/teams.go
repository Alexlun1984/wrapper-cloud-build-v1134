package duckdbstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func (store *Store) ListTeams(includeArchived bool) ([]fixture.Team, error) {
	query := `SELECT payload::VARCHAR FROM teams WHERE tenant_id = ?`
	args := []any{store.tenantID}
	if !includeArchived {
		query += " AND status <> 'archived'"
	}
	query += " ORDER BY branch_id, id"
	rows, err := store.db.QueryContext(context.Background(), query, args...)
	if err != nil {
		return nil, fmt.Errorf("list teams: %w", err)
	}
	defer rows.Close()
	items := make([]fixture.Team, 0)
	for rows.Next() {
		var payload string
		var team fixture.Team
		if err := rows.Scan(&payload); err != nil {
			return nil, fmt.Errorf("scan team: %w", err)
		}
		if err := json.Unmarshal([]byte(payload), &team); err != nil {
			return nil, fmt.Errorf("decode team: %w", err)
		}
		items = append(items, team)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate teams: %w", err)
	}
	return items, nil
}

func (store *Store) GetTeam(id string) (fixture.Team, bool, error) {
	var payload string
	err := store.db.QueryRowContext(context.Background(), `
		SELECT payload::VARCHAR FROM teams WHERE tenant_id = ? AND id = ?`,
		store.tenantID, id).Scan(&payload)
	if err == sql.ErrNoRows {
		return fixture.Team{}, false, nil
	}
	if err != nil {
		return fixture.Team{}, false, fmt.Errorf("get team: %w", err)
	}
	var team fixture.Team
	if err := json.Unmarshal([]byte(payload), &team); err != nil {
		return fixture.Team{}, false, fmt.Errorf("decode team: %w", err)
	}
	return team, true, nil
}

func (store *Store) CreateTeam(input fixture.TeamCreateInput, actor fixture.ReviewActor, now time.Time) (fixture.TeamOperationResult, error) {
	return store.runTeamOperation("", "team_creation", "team_created", actor, now, func(view *fixture.TeamStore) (fixture.TeamOperationResult, error) {
		return view.CreateTeam(input, actor, now)
	}, input.Reason, false)
}

func (store *Store) UpdateTeam(id string, input fixture.TeamUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.TeamOperationResult, error) {
	return store.runTeamOperation(id, "team_update", "team_updated", actor, now, func(view *fixture.TeamStore) (fixture.TeamOperationResult, error) {
		return view.UpdateTeam(id, input, actor, now)
	}, input.Reason, false)
}

func (store *Store) ArchiveTeam(id string, input fixture.TeamArchiveInput, actor fixture.ReviewActor, now time.Time) (fixture.TeamOperationResult, error) {
	return store.runTeamOperation(id, "team_archive", "team_archived", actor, now, func(view *fixture.TeamStore) (fixture.TeamOperationResult, error) {
		return view.ArchiveTeam(id, input, actor, now)
	}, input.Reason, true)
}

type teamMutation func(*fixture.TeamStore) (fixture.TeamOperationResult, error)

func (store *Store) runTeamOperation(id, operationType, action string, actor fixture.ReviewActor, now time.Time, mutate teamMutation, reason string, checkUsage bool) (fixture.TeamOperationResult, error) {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()
	ctx := context.Background()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fixture.TeamOperationResult{}, fmt.Errorf("begin team operation: %w", err)
	}
	defer tx.Rollback()
	items, err := loadTeamsForWrite(ctx, tx, store.tenantID)
	if err != nil {
		return fixture.TeamOperationResult{}, err
	}
	view := fixture.NewTeamStoreWithItems(items)
	var before *fixture.Team
	if id != "" {
		team, ok, err := view.GetTeam(id)
		if err != nil {
			return fixture.TeamOperationResult{}, err
		}
		if ok {
			before = &team
		}
	}
	if checkUsage && before != nil {
		var used int
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM employees
			WHERE tenant_id = ? AND json_extract_string(payload, '$.teamId') = ?`,
			store.tenantID, before.ID).Scan(&used); err != nil {
			return fixture.TeamOperationResult{}, fmt.Errorf("check team usage: %w", err)
		}
		if used > 0 {
			return fixture.TeamOperationResult{}, &fixture.PracticeError{Code: "team_in_use", Message: "Команда используется в карточках сотрудников и не может быть архивирована."}
		}
	}
	result, err := mutate(view)
	if err != nil {
		return fixture.TeamOperationResult{}, err
	}
	after, ok, err := view.GetTeam(result.EntityID)
	if err != nil || !ok {
		return fixture.TeamOperationResult{}, fmt.Errorf("mutated team %q disappeared", result.EntityID)
	}
	payload, err := json.Marshal(after)
	if err != nil {
		return fixture.TeamOperationResult{}, fmt.Errorf("encode team: %w", err)
	}
	if err := insertOperation(ctx, tx, store.tenantID, result.OperationID, operationType, "team", result.EntityID, actor, now); err != nil {
		return fixture.TeamOperationResult{}, err
	}
	if before == nil {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO teams(tenant_id, id, branch_id, master_id, status, version, payload, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, CAST(? AS JSON), ?, ?)`,
			store.tenantID, after.ID, after.BranchID, after.MasterID, after.Status, after.Version, string(payload), now.UTC(), now.UTC()); err != nil {
			return fixture.TeamOperationResult{}, fmt.Errorf("insert team: %w", err)
		}
	} else {
		update, err := tx.ExecContext(ctx, `
			UPDATE teams SET branch_id = ?, master_id = ?, status = ?, version = ?, payload = CAST(? AS JSON), updated_at = ?
			WHERE tenant_id = ? AND id = ? AND version = ?`,
			after.BranchID, after.MasterID, after.Status, after.Version, string(payload), now.UTC(), store.tenantID, after.ID, before.Version)
		if err != nil {
			return fixture.TeamOperationResult{}, fmt.Errorf("update team: %w", err)
		}
		affected, _ := update.RowsAffected()
		if affected != 1 {
			return fixture.TeamOperationResult{}, &fixture.PracticeError{Code: "version_conflict", Message: "Команда была изменена. Обновите данные и повторите действие."}
		}
	}
	var beforePayload json.RawMessage
	if before != nil {
		beforePayload, _ = json.Marshal(before)
	}
	if err := insertAuditEvent(ctx, tx, auditEvent{
		EventID: result.OperationID + "-team", OperationID: result.OperationID,
		TenantID: store.tenantID, EntityType: "team", EntityID: result.EntityID,
		Action: action, Actor: actor, Before: beforePayload, After: payload,
		Metadata: map[string]any{"reason": reason}, OccurredAt: now,
	}); err != nil {
		return fixture.TeamOperationResult{}, err
	}
	if err := completeEmployeeOperation(ctx, tx, store.tenantID, result.OperationID, now); err != nil {
		return fixture.TeamOperationResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return fixture.TeamOperationResult{}, fmt.Errorf("commit team operation: %w", err)
	}
	return result, nil
}

func loadTeamsForWrite(ctx context.Context, tx *sql.Tx, tenantID string) ([]fixture.Team, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT payload::VARCHAR FROM teams WHERE tenant_id = ? ORDER BY branch_id, id`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("load teams: %w", err)
	}
	defer rows.Close()
	items := make([]fixture.Team, 0)
	for rows.Next() {
		var payload string
		var team fixture.Team
		if err := rows.Scan(&payload); err != nil {
			return nil, fmt.Errorf("scan team: %w", err)
		}
		if err := json.Unmarshal([]byte(payload), &team); err != nil {
			return nil, fmt.Errorf("decode team: %w", err)
		}
		items = append(items, team)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate teams: %w", err)
	}
	return items, nil
}
