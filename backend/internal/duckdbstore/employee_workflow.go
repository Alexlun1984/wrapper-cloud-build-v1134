package duckdbstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

type employeeWorkflowMutation func(*fixture.EmployeeStore) (fixture.EmployeeOperationResult, error)

// CreateEmployee persists a new employee, its operation and initial audit snapshot atomically.
func (store *Store) CreateEmployee(input fixture.CreateEmployeeInput, actor fixture.ReviewActor, now time.Time) (fixture.EmployeeOperationResult, error) {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()

	ctx := context.Background()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fixture.EmployeeOperationResult{}, fmt.Errorf("begin employee creation: %w", err)
	}
	defer tx.Rollback()

	view := fixture.NewEmptyEmployeeStore()
	result, err := view.CreateEmployee(input, actor, now)
	if err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	var exists int
	if err := tx.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM employees WHERE tenant_id = ? AND id = ?", store.tenantID, result.EntityID,
	).Scan(&exists); err != nil {
		return fixture.EmployeeOperationResult{}, fmt.Errorf("check employee identity: %w", err)
	}
	if exists > 0 {
		return fixture.EmployeeOperationResult{}, &fixture.PracticeError{Code: "already_exists", Message: fmt.Sprintf("employee %q already exists", result.EntityID)}
	}
	after, ok := view.Get(result.EntityID)
	if !ok {
		return fixture.EmployeeOperationResult{}, fmt.Errorf("created employee %q disappeared", result.EntityID)
	}
	var displayOrder int
	if err := tx.QueryRowContext(ctx,
		"SELECT COALESCE(MAX(display_order), -1) + 1 FROM employees WHERE tenant_id = ?", store.tenantID,
	).Scan(&displayOrder); err != nil {
		return fixture.EmployeeOperationResult{}, fmt.Errorf("calculate employee display order: %w", err)
	}
	if err := insertOperation(ctx, tx, store.tenantID, result.OperationID, "employee_creation", "employee", result.EntityID, actor, now); err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO employees(id, tenant_id, display_order, version, payload, created_at, updated_at)
		VALUES (?, ?, ?, 1, CAST(? AS JSON), ?, ?)`,
		result.EntityID, store.tenantID, displayOrder, string(after), now.UTC(), now.UTC()); err != nil {
		return fixture.EmployeeOperationResult{}, fmt.Errorf("insert employee: %w", err)
	}
	if err := insertAuditEvent(ctx, tx, auditEvent{
		EventID: result.OperationID + "-employee", OperationID: result.OperationID,
		TenantID: store.tenantID, EntityType: "employee", EntityID: result.EntityID,
		Action: "employee_created", Actor: actor, Before: nil, After: after,
		Metadata: map[string]any{"branchId": input.BranchID, "jobTitle": input.JobTitle}, OccurredAt: now,
	}); err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	if err := completeEmployeeOperation(ctx, tx, store.tenantID, result.OperationID, now); err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return fixture.EmployeeOperationResult{}, fmt.Errorf("commit employee creation: %w", err)
	}
	return result, nil
}

// AssignDevelopmentPlan persists the assigned stage and its recalculated risk atomically.
func (store *Store) AssignDevelopmentPlan(id string, input fixture.AssignDevelopmentPlanInput, actor fixture.ReviewActor, now time.Time) (fixture.EmployeeOperationResult, error) {
	return store.runEmployeeOperation(id, "development_plan_assignment", "development_plan_assigned", actor, now, func(view *fixture.EmployeeStore) (fixture.EmployeeOperationResult, error) {
		return view.AssignDevelopmentPlan(id, input, actor, now)
	}, map[string]any{
		"planId": input.PlanID, "stageTitle": input.StageTitle,
		"plannedEndDate": input.PlannedEndDate, "position": input.Position, "total": input.Total,
	})
}

// RecordAttestation persists the employee projection, operation and audit event atomically.
func (store *Store) RecordAttestation(id string, input fixture.AttestationInput, actor fixture.ReviewActor, now time.Time) (fixture.EmployeeOperationResult, error) {
	return store.runEmployeeOperation(id, "attestation_recording", "attestation_recorded", actor, now, func(view *fixture.EmployeeStore) (fixture.EmployeeOperationResult, error) {
		return view.RecordAttestation(id, input, actor, now)
	}, map[string]any{"status": input.Status, "score": input.Score})
}

// ChangeCoefficient persists an HR coefficient change with the same transaction boundary as its audit event.
func (store *Store) ChangeCoefficient(id string, input fixture.CoefficientChangeInput, actor fixture.ReviewActor, now time.Time) (fixture.EmployeeOperationResult, error) {
	return store.runEmployeeOperation(id, "coefficient_change", "coefficient_changed", actor, now, func(view *fixture.EmployeeStore) (fixture.EmployeeOperationResult, error) {
		return view.ChangeCoefficient(id, input, actor, now)
	}, map[string]any{"coefficient": input.Value, "reason": input.Reason})
}

func (store *Store) runEmployeeOperation(id, operationType, action string, actor fixture.ReviewActor, now time.Time, mutate employeeWorkflowMutation, metadata map[string]any) (fixture.EmployeeOperationResult, error) {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()

	ctx := context.Background()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fixture.EmployeeOperationResult{}, fmt.Errorf("begin employee operation: %w", err)
	}
	defer tx.Rollback()

	view, before, databaseVersion, err := store.loadEmployeeForWrite(ctx, tx, id)
	if err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	result, err := mutate(view)
	if err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	after, ok := view.Get(id)
	if !ok {
		return fixture.EmployeeOperationResult{}, fmt.Errorf("mutated employee %q disappeared", id)
	}
	if err := insertOperation(ctx, tx, store.tenantID, result.OperationID, operationType, "employee", id, actor, now); err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	if err := updateEmployee(ctx, tx, store.tenantID, id, databaseVersion, after, now); err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	if err := insertAuditEvent(ctx, tx, auditEvent{
		EventID: result.OperationID + "-employee", OperationID: result.OperationID,
		TenantID: store.tenantID, EntityType: "employee", EntityID: id,
		Action: action, Actor: actor, Before: before, After: after,
		Metadata: metadata, OccurredAt: now,
	}); err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	if err := completeEmployeeOperation(ctx, tx, store.tenantID, result.OperationID, now); err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return fixture.EmployeeOperationResult{}, fmt.Errorf("commit employee operation: %w", err)
	}
	return result, nil
}

func completeEmployeeOperation(ctx context.Context, tx *sql.Tx, tenantID, operationID string, now time.Time) error {
	if _, err := tx.ExecContext(ctx, `
		UPDATE operations SET status = 'completed', completed_at = ?
		WHERE operation_id = ? AND tenant_id = ?`, now.UTC(), operationID, tenantID); err != nil {
		return fmt.Errorf("complete employee operation: %w", err)
	}
	return nil
}

func (store *Store) loadEmployeeForWrite(ctx context.Context, tx *sql.Tx, id string) (*fixture.EmployeeStore, json.RawMessage, int, error) {
	view, before, databaseVersion, err := store.loadEmployeeView(ctx, tx, id)
	if err != nil {
		return nil, nil, 0, err
	}
	return view, before, databaseVersion, nil
}
