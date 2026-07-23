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
	if _, err := tx.ExecContext(ctx, `
		UPDATE operations SET status = 'completed', completed_at = ?
		WHERE operation_id = ? AND tenant_id = ?`, now.UTC(), result.OperationID, store.tenantID); err != nil {
		return fixture.EmployeeOperationResult{}, fmt.Errorf("complete employee operation: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fixture.EmployeeOperationResult{}, fmt.Errorf("commit employee operation: %w", err)
	}
	return result, nil
}

func (store *Store) loadEmployeeForWrite(ctx context.Context, tx *sql.Tx, id string) (*fixture.EmployeeStore, json.RawMessage, int, error) {
	view, before, databaseVersion, err := store.loadEmployeeView(ctx, tx, id)
	if err != nil {
		return nil, nil, 0, err
	}
	return view, before, databaseVersion, nil
}
