package duckdbstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func (store *Store) EmployeeLearningProgress(id string) (fixture.EmployeeLearningProgress, bool, error) {
	var payload string
	err := store.db.QueryRowContext(context.Background(), `
		SELECT payload::VARCHAR
		FROM employee_learning_progress
		WHERE tenant_id = ? AND employee_id = ?`, store.tenantID, id).Scan(&payload)
	if err == sql.ErrNoRows {
		var employeeCount int
		if countErr := store.db.QueryRowContext(context.Background(),
			"SELECT COUNT(*) FROM employees WHERE tenant_id = ? AND id = ?", store.tenantID, id,
		).Scan(&employeeCount); countErr != nil {
			return fixture.EmployeeLearningProgress{}, false, fmt.Errorf("check employee for learning progress: %w", countErr)
		}
		if employeeCount == 0 {
			return fixture.EmployeeLearningProgress{}, false, nil
		}
		return fixture.DefaultEmployeeLearningProgress(id), true, nil
	}
	if err != nil {
		return fixture.EmployeeLearningProgress{}, false, fmt.Errorf("get employee learning progress: %w", err)
	}
	var progress fixture.EmployeeLearningProgress
	if err := json.Unmarshal([]byte(payload), &progress); err != nil {
		return fixture.EmployeeLearningProgress{}, false, fmt.Errorf("decode employee learning progress: %w", err)
	}
	return progress, true, nil
}

func (store *Store) ensureDefaultLearningProgress(ctx context.Context) error {
	rows, err := store.db.QueryContext(ctx, `
		SELECT id FROM employees
		WHERE tenant_id = ?
		ORDER BY display_order, id`, store.tenantID)
	if err != nil {
		return fmt.Errorf("list employees for learning seed: %w", err)
	}
	employeeIDs := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return fmt.Errorf("scan employee for learning seed: %w", err)
		}
		employeeIDs = append(employeeIDs, id)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close employee learning seed rows: %w", err)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate employee learning seed rows: %w", err)
	}
	if len(employeeIDs) == 0 {
		return nil
	}
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin employee learning seed: %w", err)
	}
	defer tx.Rollback()
	now := time.Now().UTC()
	for _, employeeID := range employeeIDs {
		if err := insertEmployeeLearningProgress(ctx, tx, store.tenantID, employeeID, now); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit employee learning seed: %w", err)
	}
	return nil
}

func insertEmployeeLearningProgress(ctx context.Context, tx *sql.Tx, tenantID, employeeID string, now time.Time) error {
	progress := fixture.DefaultEmployeeLearningProgress(employeeID)
	payload, err := json.Marshal(progress)
	if err != nil {
		return fmt.Errorf("encode employee learning progress: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO employee_learning_progress(tenant_id, employee_id, source_version, version, payload, updated_at)
		VALUES (?, ?, ?, ?, CAST(? AS JSON), ?)
		ON CONFLICT (tenant_id, employee_id) DO NOTHING`,
		tenantID, employeeID, progress.SourceVersion, progress.Version, string(payload), now.UTC()); err != nil {
		return fmt.Errorf("seed employee learning progress %q: %w", employeeID, err)
	}
	return nil
}

func (store *Store) CompleteLearningLesson(employeeID string, input fixture.LearningCompletionInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningCompletionResult, error) {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()
	ctx := context.Background()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fixture.LearningCompletionResult{}, fmt.Errorf("begin learning completion: %w", err)
	}
	defer tx.Rollback()
	var payload string
	var currentVersion int
	err = tx.QueryRowContext(ctx, `
		SELECT payload::VARCHAR, version FROM employee_learning_progress
		WHERE tenant_id = ? AND employee_id = ?`, store.tenantID, employeeID).Scan(&payload, &currentVersion)
	if err == sql.ErrNoRows {
		return fixture.LearningCompletionResult{}, &fixture.PracticeError{Code: "not_found", Message: "Сотрудник не найден."}
	}
	if err != nil {
		return fixture.LearningCompletionResult{}, fmt.Errorf("load learning progress for completion: %w", err)
	}
	var before fixture.EmployeeLearningProgress
	if err := json.Unmarshal([]byte(payload), &before); err != nil {
		return fixture.LearningCompletionResult{}, fmt.Errorf("decode learning progress for completion: %w", err)
	}
	result, err := fixture.CompleteLearningLesson(before, input, actor, now)
	if err != nil {
		return fixture.LearningCompletionResult{}, err
	}
	if result.Version == currentVersion {
		return result, nil
	}
	afterPayload, err := json.Marshal(result.Progress)
	if err != nil {
		return fixture.LearningCompletionResult{}, fmt.Errorf("encode completed learning progress: %w", err)
	}
	if err := insertOperation(ctx, tx, store.tenantID, result.OperationID, "learning_lesson_completion", "employee_learning_progress", employeeID, actor, now); err != nil {
		return fixture.LearningCompletionResult{}, err
	}
	update, err := tx.ExecContext(ctx, `
		UPDATE employee_learning_progress
		SET version = ?, payload = CAST(? AS JSON), updated_at = ?
		WHERE tenant_id = ? AND employee_id = ? AND version = ?`,
		result.Version, string(afterPayload), now.UTC(), store.tenantID, employeeID, currentVersion)
	if err != nil {
		return fixture.LearningCompletionResult{}, fmt.Errorf("persist learning completion: %w", err)
	}
	affected, _ := update.RowsAffected()
	if affected != 1 {
		return fixture.LearningCompletionResult{}, &fixture.PracticeError{Code: "version_conflict", Message: "Прогресс обучения уже изменён. Обновите данные и повторите действие."}
	}
	beforePayload, _ := json.Marshal(before)
	if err := insertAuditEvent(ctx, tx, auditEvent{
		EventID: result.OperationID + "-lesson", OperationID: result.OperationID,
		TenantID: store.tenantID, EntityType: "learning_lesson", EntityID: result.EntityID,
		Action: "learning_lesson_completed", Actor: actor, Before: beforePayload, After: afterPayload,
		Metadata: map[string]any{"employeeId": employeeID, "lessonId": result.EntityID}, OccurredAt: now,
	}); err != nil {
		return fixture.LearningCompletionResult{}, err
	}
	if err := completeEmployeeOperation(ctx, tx, store.tenantID, result.OperationID, now); err != nil {
		return fixture.LearningCompletionResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return fixture.LearningCompletionResult{}, fmt.Errorf("commit learning completion: %w", err)
	}
	return result, nil
}
