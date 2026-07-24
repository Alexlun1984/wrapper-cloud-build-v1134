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
