package duckdbstore

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

// SeedFixtures imports synthetic fixtures only when both operational tables are empty.
func (store *Store) SeedFixtures(ctx context.Context, employeesPath, tasksPath string) error {
	employeesPayload, err := os.ReadFile(employeesPath)
	if err != nil {
		return fmt.Errorf("read employee seed: %w", err)
	}
	tasksPayload, err := os.ReadFile(tasksPath)
	if err != nil {
		return fmt.Errorf("read task seed: %w", err)
	}
	if _, err := fixture.NewEmployeeStore(employeesPayload); err != nil {
		return fmt.Errorf("validate employee seed: %w", err)
	}
	taskView, err := fixture.NewPracticalTaskStore(tasksPayload)
	if err != nil {
		return fmt.Errorf("validate task seed: %w", err)
	}
	var employees []json.RawMessage
	if err := json.Unmarshal(employeesPayload, &employees); err != nil {
		return fmt.Errorf("decode employee seed: %w", err)
	}
	var rawTasks []json.RawMessage
	if err := json.Unmarshal(tasksPayload, &rawTasks); err != nil {
		return fmt.Errorf("decode task seed: %w", err)
	}

	store.writeMu.Lock()
	defer store.writeMu.Unlock()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin fixture seed: %w", err)
	}
	defer tx.Rollback()
	var employeeCount, taskCount int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM employees WHERE tenant_id = ?", store.tenantID).Scan(&employeeCount); err != nil {
		return fmt.Errorf("count employees before seed: %w", err)
	}
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM practical_tasks WHERE tenant_id = ?", store.tenantID).Scan(&taskCount); err != nil {
		return fmt.Errorf("count tasks before seed: %w", err)
	}
	if employeeCount > 0 || taskCount > 0 {
		if employeeCount == 0 || taskCount == 0 {
			return fmt.Errorf("refusing partial seed: employees=%d tasks=%d", employeeCount, taskCount)
		}
		return nil
	}

	now := time.Now().UTC()
	for index, raw := range employees {
		var identity struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(raw, &identity); err != nil {
			return fmt.Errorf("decode employee identity: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO employees(id, tenant_id, display_order, version, payload, created_at, updated_at)
			VALUES (?, ?, ?, 1, CAST(? AS JSON), ?, ?)`,
			identity.ID, store.tenantID, index, string(raw), now, now); err != nil {
			return fmt.Errorf("seed employee %q: %w", identity.ID, err)
		}
		if err := insertEmployeeLearningProgress(ctx, tx, store.tenantID, identity.ID, now); err != nil {
			return err
		}
	}
	for _, raw := range rawTasks {
		var identity struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(raw, &identity); err != nil {
			return fmt.Errorf("decode task identity: %w", err)
		}
		normalized, ok := taskView.Get(identity.ID)
		if !ok {
			return fmt.Errorf("normalized task %q not found", identity.ID)
		}
		if err := insertTask(ctx, tx, store.tenantID, normalized, now, false); err != nil {
			return fmt.Errorf("seed task %q: %w", identity.ID, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit fixture seed: %w", err)
	}
	return nil
}
