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

type taskRow struct {
	ID                 string
	EmployeeID         string
	RootTaskID         string
	AttemptNumber      int
	Status             string
	AssignedReviewerID string
	Version            int
}

type taskDocument struct {
	ID         string `json:"id"`
	RootTaskID string `json:"rootTaskId"`
	Employee   struct {
		ID string `json:"id"`
	} `json:"employee"`
	AttemptNumber    int    `json:"attemptNumber"`
	Status           string `json:"status"`
	AssignedReviewer struct {
		ID string `json:"id"`
	} `json:"assignedReviewer"`
	Version       int `json:"version"`
	CurrentReview *struct {
		ReviewerID string `json:"reviewerId"`
	} `json:"currentReview"`
}

// SubmitReview persists the task mutation, employee projection and immutable
// audit events in one transaction.
func (store *Store) SubmitReview(id string, input fixture.PracticeReviewInput, actor fixture.ReviewActor, now time.Time) (fixture.PracticeOperationResult, error) {
	return store.runPracticeOperation(id, "practice_review", actor, now, func(tasks *fixture.PracticalTaskStore) (fixture.PracticeOperationResult, error) {
		return tasks.SubmitReview(id, input, actor, now)
	}, func(employees *fixture.EmployeeStore, result fixture.PracticeOperationResult) error {
		return employees.ApplyPracticeReview(result.EmployeeID, result)
	}, func(_ taskDocument, result fixture.PracticeOperationResult) (string, map[string]any) {
		return "review_created", map[string]any{
			"effectiveDecision": result.EffectiveDecision,
			"effectiveScore":    result.EffectiveScore,
		}
	})
}

// CancelConfirmation keeps the legacy method surface, but the domain rejects
// cancellation before any transaction is committed.
func (store *Store) CancelConfirmation(id string, input fixture.ConfirmationCancellationInput, actor fixture.ReviewActor, now time.Time) (fixture.PracticeOperationResult, error) {
	return store.runPracticeOperation(id, "confirmation_cancellation", actor, now, func(tasks *fixture.PracticalTaskStore) (fixture.PracticeOperationResult, error) {
		return tasks.CancelConfirmation(id, input, actor, now)
	}, func(_ *fixture.EmployeeStore, _ fixture.PracticeOperationResult) error {
		return nil
	}, func(_ taskDocument, _ fixture.PracticeOperationResult) (string, map[string]any) {
		return "confirmation_cancelled", map[string]any{"reason": strings.TrimSpace(input.Reason)}
	})
}

// SubmitAttempt persists employee evidence metadata, employee projection and audit atomically.
func (store *Store) SubmitAttempt(id string, input fixture.PracticeSubmissionInput, actor fixture.ReviewActor, now time.Time) (fixture.PracticeOperationResult, error) {
	return store.runPracticeOperation(id, "practice_submission", actor, now, func(tasks *fixture.PracticalTaskStore) (fixture.PracticeOperationResult, error) {
		return tasks.SubmitAttempt(id, input, actor, now)
	}, func(employees *fixture.EmployeeStore, result fixture.PracticeOperationResult) error {
		return employees.ApplyPracticeSubmission(result.EmployeeID)
	}, func(_ taskDocument, _ fixture.PracticeOperationResult) (string, map[string]any) {
		return "submission_created", map[string]any{"evidenceCount": len(input.Evidence)}
	})
}

// AssignTask creates a new task, updates the employee projection and records both audit events.
func (store *Store) AssignTask(employeeID string, input fixture.PracticalTaskAssignmentInput, actor fixture.ReviewActor, now time.Time) (fixture.PracticeOperationResult, error) {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()

	ctx := context.Background()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fixture.PracticeOperationResult{}, fmt.Errorf("begin practice assignment: %w", err)
	}
	defer tx.Rollback()

	employeeView, beforeEmployee, employeeVersion, err := store.loadEmployeeView(ctx, tx, employeeID)
	if err != nil {
		return fixture.PracticeOperationResult{}, err
	}
	if fixture.EmployeeAccessBlocked(beforeEmployee) {
		return fixture.PracticeOperationResult{}, &fixture.PracticeError{Code: "access_blocked", Message: "Практика сотрудника заблокирована его кадровым статусом."}
	}
	if actor.Role == fixture.RoleEmployee {
		assigned, err := store.employeeMentorOwns(ctx, tx, actor.ID, employeeID)
		if err != nil {
			return fixture.PracticeOperationResult{}, err
		}
		if !assigned {
			return fixture.PracticeOperationResult{}, &fixture.PracticeError{Code: "forbidden", Message: "Назначать практику можно только закреплённому за наставником сотруднику."}
		}
	} else if actor.Role != fixture.RoleMaster {
		return fixture.PracticeOperationResult{}, &fixture.PracticeError{Code: "forbidden", Message: "Назначать практическое задание может только наставник."}
	}
	var employee fixture.TaskEmployee
	if err := json.Unmarshal(beforeEmployee, &employee); err != nil {
		return fixture.PracticeOperationResult{}, fmt.Errorf("decode assignment employee: %w", err)
	}
	if err := employeeView.ApplyPracticeAssignment(employeeID, input, actor, now); err != nil {
		return fixture.PracticeOperationResult{}, err
	}
	var openTasks int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM practical_tasks
		WHERE tenant_id = ? AND employee_id = ? AND status <> 'closed'`,
		store.tenantID, employeeID).Scan(&openTasks); err != nil {
		return fixture.PracticeOperationResult{}, fmt.Errorf("check open practical tasks: %w", err)
	}
	if openTasks > 0 {
		return fixture.PracticeOperationResult{}, &fixture.PracticeError{Code: "already_exists", Message: "У сотрудника уже есть незавершённое практическое задание."}
	}
	taskView := fixture.NewEmptyPracticalTaskStore()
	result, err := taskView.AssignTask(employee, input, actor, now)
	if err != nil {
		return fixture.PracticeOperationResult{}, err
	}
	afterTask, ok := taskView.Get(result.EntityID)
	if !ok {
		return fixture.PracticeOperationResult{}, fmt.Errorf("assigned practical task %q disappeared", result.EntityID)
	}
	afterEmployee, ok := employeeView.Get(employeeID)
	if !ok {
		return fixture.PracticeOperationResult{}, fmt.Errorf("assignment employee %q disappeared", employeeID)
	}

	if err := insertOperation(ctx, tx, store.tenantID, result.OperationID, "practice_assignment", "practical_task", result.EntityID, actor, now); err != nil {
		return fixture.PracticeOperationResult{}, err
	}
	if err := insertTask(ctx, tx, store.tenantID, afterTask, now, false); err != nil {
		return fixture.PracticeOperationResult{}, fmt.Errorf("persist practical assignment: %w", err)
	}
	if err := updateEmployee(ctx, tx, store.tenantID, employeeID, employeeVersion, afterEmployee, now); err != nil {
		return fixture.PracticeOperationResult{}, err
	}
	if err := insertAuditEvent(ctx, tx, auditEvent{
		EventID: result.OperationID + "-task", OperationID: result.OperationID,
		TenantID: store.tenantID, EntityType: "practical_task", EntityID: result.EntityID,
		Action: "practice_task_assigned", Actor: actor, Before: json.RawMessage("null"), After: afterTask,
		Metadata: map[string]any{"employeeId": employeeID}, OccurredAt: now,
	}); err != nil {
		return fixture.PracticeOperationResult{}, err
	}
	if err := insertAuditEvent(ctx, tx, auditEvent{
		EventID: result.OperationID + "-employee", OperationID: result.OperationID,
		TenantID: store.tenantID, EntityType: "employee", EntityID: employeeID,
		Action: "practice_projection_updated", Actor: actor, Before: beforeEmployee, After: afterEmployee,
		Metadata: map[string]any{"sourceTaskId": result.EntityID}, OccurredAt: now,
	}); err != nil {
		return fixture.PracticeOperationResult{}, err
	}
	if err := completeOperation(ctx, tx, store.tenantID, result.OperationID, now); err != nil {
		return fixture.PracticeOperationResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return fixture.PracticeOperationResult{}, fmt.Errorf("commit practice assignment: %w", err)
	}
	return result, nil
}

func (store *Store) employeeMentorOwns(ctx context.Context, tx *sql.Tx, mentorID, employeeID string) (bool, error) {
	var payload string
	if err := tx.QueryRowContext(ctx, `
		SELECT payload::VARCHAR FROM employees
		WHERE tenant_id = ? AND id = ?`, store.tenantID, mentorID).Scan(&payload); err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, fmt.Errorf("load mentor assignment: %w", err)
	}
	var mentor struct {
		IsMentor  bool     `json:"isMentor"`
		Archived  bool     `json:"archived"`
		MenteeIDs []string `json:"menteeIds"`
	}
	if err := json.Unmarshal([]byte(payload), &mentor); err != nil {
		return false, fmt.Errorf("decode mentor assignment: %w", err)
	}
	if !mentor.IsMentor || mentor.Archived {
		return false, nil
	}
	for _, menteeID := range mentor.MenteeIDs {
		if menteeID == employeeID {
			return true, nil
		}
	}
	return false, nil
}

type taskMutation func(*fixture.PracticalTaskStore) (fixture.PracticeOperationResult, error)
type employeeMutation func(*fixture.EmployeeStore, fixture.PracticeOperationResult) error
type auditDescription func(taskDocument, fixture.PracticeOperationResult) (string, map[string]any)

func (store *Store) runPracticeOperation(id, operationType string, actor fixture.ReviewActor, now time.Time, mutateTask taskMutation, mutateEmployee employeeMutation, describe auditDescription) (fixture.PracticeOperationResult, error) {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()

	ctx := context.Background()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fixture.PracticeOperationResult{}, fmt.Errorf("begin practice operation: %w", err)
	}
	defer tx.Rollback()

	taskView, beforeTask, beforeTaskDocument, err := store.loadTaskView(ctx, tx, id)
	if err != nil {
		return fixture.PracticeOperationResult{}, err
	}
	employeeView, beforeEmployee, employeeVersion, err := store.loadEmployeeView(ctx, tx, beforeTaskDocument.Employee.ID)
	if err != nil {
		return fixture.PracticeOperationResult{}, err
	}
	if fixture.EmployeeAccessBlocked(beforeEmployee) {
		return fixture.PracticeOperationResult{}, &fixture.PracticeError{Code: "access_blocked", Message: "Практика сотрудника заблокирована его кадровым статусом."}
	}
	result, err := mutateTask(taskView)
	if err != nil {
		return fixture.PracticeOperationResult{}, err
	}
	afterTask, ok := taskView.Get(result.EntityID)
	if !ok {
		return fixture.PracticeOperationResult{}, fmt.Errorf("mutated practical task %q disappeared", result.EntityID)
	}

	if err := mutateEmployee(employeeView, result); err != nil {
		return fixture.PracticeOperationResult{}, fmt.Errorf("update employee projection: %w", err)
	}
	afterEmployee, ok := employeeView.Get(result.EmployeeID)
	if !ok {
		return fixture.PracticeOperationResult{}, fmt.Errorf("mutated employee %q disappeared", result.EmployeeID)
	}

	if err := insertOperation(ctx, tx, store.tenantID, result.OperationID, operationType, "practical_task", result.EntityID, actor, now); err != nil {
		return fixture.PracticeOperationResult{}, err
	}
	if err := updateTask(ctx, tx, store.tenantID, beforeTaskDocument.Version, afterTask, now); err != nil {
		return fixture.PracticeOperationResult{}, err
	}
	if err := updateEmployee(ctx, tx, store.tenantID, result.EmployeeID, employeeVersion, afterEmployee, now); err != nil {
		return fixture.PracticeOperationResult{}, err
	}

	action, metadata := describe(beforeTaskDocument, result)
	if err := insertAuditEvent(ctx, tx, auditEvent{
		EventID: result.OperationID + "-task", OperationID: result.OperationID,
		TenantID: store.tenantID, EntityType: "practical_task", EntityID: result.EntityID,
		Action: action, Actor: actor, Before: beforeTask, After: afterTask,
		Metadata: metadata, OccurredAt: now,
	}); err != nil {
		return fixture.PracticeOperationResult{}, err
	}
	if err := insertAuditEvent(ctx, tx, auditEvent{
		EventID: result.OperationID + "-employee", OperationID: result.OperationID,
		TenantID: store.tenantID, EntityType: "employee", EntityID: result.EmployeeID,
		Action: "practice_projection_updated", Actor: actor, Before: beforeEmployee, After: afterEmployee,
		Metadata: map[string]any{"sourceTaskId": result.EntityID}, OccurredAt: now,
	}); err != nil {
		return fixture.PracticeOperationResult{}, err
	}

	if err := completeOperation(ctx, tx, store.tenantID, result.OperationID, now); err != nil {
		return fixture.PracticeOperationResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return fixture.PracticeOperationResult{}, fmt.Errorf("commit practice operation: %w", err)
	}
	return result, nil
}

func completeOperation(ctx context.Context, tx *sql.Tx, tenantID, operationID string, now time.Time) error {
	if _, err := tx.ExecContext(ctx, `
		UPDATE operations SET status = 'completed', completed_at = ?
		WHERE operation_id = ? AND tenant_id = ?`, now.UTC(), operationID, tenantID); err != nil {
		return fmt.Errorf("complete operation: %w", err)
	}
	return nil
}

func (store *Store) loadTaskView(ctx context.Context, tx *sql.Tx, id string) (*fixture.PracticalTaskStore, json.RawMessage, taskDocument, error) {
	var employeeID, beforePayload string
	if err := tx.QueryRowContext(ctx, `
		SELECT employee_id, payload::VARCHAR FROM practical_tasks
		WHERE tenant_id = ? AND id = ?`, store.tenantID, id).Scan(&employeeID, &beforePayload); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil, taskDocument{}, &fixture.PracticeError{Code: "not_found", Message: fmt.Sprintf("practical task %q not found", id)}
		}
		return nil, nil, taskDocument{}, fmt.Errorf("load practical task: %w", err)
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT payload::VARCHAR FROM practical_tasks
		WHERE tenant_id = ? AND employee_id = ? ORDER BY attempt_number, id`, store.tenantID, employeeID)
	if err != nil {
		return nil, nil, taskDocument{}, fmt.Errorf("load employee practical tasks: %w", err)
	}
	defer rows.Close()
	var documents []json.RawMessage
	for rows.Next() {
		var payload string
		if err := rows.Scan(&payload); err != nil {
			return nil, nil, taskDocument{}, fmt.Errorf("scan practical task: %w", err)
		}
		documents = append(documents, json.RawMessage(payload))
	}
	if err := rows.Err(); err != nil {
		return nil, nil, taskDocument{}, fmt.Errorf("iterate practical tasks: %w", err)
	}
	payload, err := json.Marshal(documents)
	if err != nil {
		return nil, nil, taskDocument{}, fmt.Errorf("encode practical-task view: %w", err)
	}
	view, err := fixture.NewPracticalTaskStore(payload)
	if err != nil {
		return nil, nil, taskDocument{}, fmt.Errorf("build practical-task view: %w", err)
	}
	var before taskDocument
	if err := json.Unmarshal([]byte(beforePayload), &before); err != nil {
		return nil, nil, taskDocument{}, fmt.Errorf("decode practical task: %w", err)
	}
	return view, json.RawMessage(beforePayload), before, nil
}

func (store *Store) loadEmployeeView(ctx context.Context, tx *sql.Tx, id string) (*fixture.EmployeeStore, json.RawMessage, int, error) {
	var payload string
	var version int
	if err := tx.QueryRowContext(ctx, `
		SELECT payload::VARCHAR, version FROM employees
		WHERE tenant_id = ? AND id = ?`, store.tenantID, id).Scan(&payload, &version); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil, 0, &fixture.PracticeError{Code: "not_found", Message: fmt.Sprintf("employee %q not found", id)}
		}
		return nil, nil, 0, fmt.Errorf("load employee projection: %w", err)
	}
	viewPayload, err := json.Marshal([]json.RawMessage{json.RawMessage(payload)})
	if err != nil {
		return nil, nil, 0, fmt.Errorf("encode employee view: %w", err)
	}
	view, err := fixture.NewEmployeeStore(viewPayload)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("build employee view: %w", err)
	}
	return view, json.RawMessage(payload), version, nil
}

func insertTask(ctx context.Context, tx *sql.Tx, tenantID string, raw json.RawMessage, now time.Time, ignoreConflict bool) error {
	row, err := parseTaskRow(raw)
	if err != nil {
		return err
	}
	query := `
		INSERT INTO practical_tasks(
			id, tenant_id, employee_id, root_task_id, attempt_number, status,
			assigned_reviewer_id, version, payload, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, CAST(? AS JSON), ?, ?)`
	if ignoreConflict {
		query += " ON CONFLICT DO NOTHING"
	}
	_, err = tx.ExecContext(ctx, query, row.ID, tenantID, row.EmployeeID, row.RootTaskID,
		row.AttemptNumber, row.Status, row.AssignedReviewerID, row.Version, string(raw), now.UTC(), now.UTC())
	return err
}

func updateTask(ctx context.Context, tx *sql.Tx, tenantID string, expectedVersion int, raw json.RawMessage, now time.Time) error {
	row, err := parseTaskRow(raw)
	if err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE practical_tasks
		SET employee_id = ?, root_task_id = ?, attempt_number = ?, status = ?,
		    assigned_reviewer_id = ?, version = ?, payload = CAST(? AS JSON), updated_at = ?
		WHERE tenant_id = ? AND id = ? AND version = ?`,
		row.EmployeeID, row.RootTaskID, row.AttemptNumber, row.Status, row.AssignedReviewerID,
		row.Version, string(raw), now.UTC(), tenantID, row.ID, expectedVersion)
	if err != nil {
		return fmt.Errorf("update practical task: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read practical-task update count: %w", err)
	}
	if affected != 1 {
		return &fixture.PracticeError{Code: "version_conflict", Message: "Карточка была изменена. Обновите данные и повторите действие."}
	}
	return nil
}

func updateEmployee(ctx context.Context, tx *sql.Tx, tenantID, id string, expectedVersion int, raw json.RawMessage, now time.Time) error {
	result, err := tx.ExecContext(ctx, `
		UPDATE employees SET version = version + 1, payload = CAST(? AS JSON), updated_at = ?
		WHERE tenant_id = ? AND id = ? AND version = ?`, string(raw), now.UTC(), tenantID, id, expectedVersion)
	if err != nil {
		return fmt.Errorf("update employee: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read employee update count: %w", err)
	}
	if affected != 1 {
		return &fixture.PracticeError{Code: "version_conflict", Message: "Карточка сотрудника была изменена. Обновите данные и повторите действие."}
	}
	return nil
}

func parseTaskRow(raw json.RawMessage) (taskRow, error) {
	var document taskDocument
	if err := json.Unmarshal(raw, &document); err != nil {
		return taskRow{}, fmt.Errorf("decode practical-task document: %w", err)
	}
	if document.ID == "" || document.Employee.ID == "" {
		return taskRow{}, fmt.Errorf("practical-task document requires id and employee.id")
	}
	if document.RootTaskID == "" {
		document.RootTaskID = document.ID
	}
	if document.AttemptNumber < 1 {
		document.AttemptNumber = 1
	}
	if document.Version < 1 {
		document.Version = 1
	}
	return taskRow{
		ID: document.ID, EmployeeID: document.Employee.ID, RootTaskID: document.RootTaskID,
		AttemptNumber: document.AttemptNumber, Status: document.Status,
		AssignedReviewerID: document.AssignedReviewer.ID, Version: document.Version,
	}, nil
}

func insertOperation(ctx context.Context, tx *sql.Tx, tenantID, operationID, operationType, entityType, entityID string, actor fixture.ReviewActor, now time.Time) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO operations(operation_id, tenant_id, operation_type, entity_type, entity_id, actor_id, status, started_at)
		VALUES (?, ?, ?, ?, ?, ?, 'pending', ?)`,
		operationID, tenantID, operationType, entityType, entityID, actor.ID, now.UTC())
	if err != nil {
		return fmt.Errorf("record operation: %w", err)
	}
	return nil
}

type auditEvent struct {
	EventID, OperationID, TenantID string
	EntityType, EntityID, Action   string
	Actor                          fixture.ReviewActor
	Before, After                  json.RawMessage
	Metadata                       map[string]any
	OccurredAt                     time.Time
}

func insertAuditEvent(ctx context.Context, tx *sql.Tx, event auditEvent) error {
	metadata, err := json.Marshal(event.Metadata)
	if err != nil {
		return fmt.Errorf("encode audit metadata: %w", err)
	}
	before := event.Before
	if len(before) == 0 {
		before = json.RawMessage("null")
	}
	after := event.After
	if len(after) == 0 {
		after = json.RawMessage("null")
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO audit_events(
			event_id, operation_id, tenant_id, entity_type, entity_id, action,
			actor_id, actor_role, actor_name, before_payload, after_payload, metadata, occurred_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, CAST(? AS JSON), CAST(? AS JSON), CAST(? AS JSON), ?)`,
		event.EventID, event.OperationID, event.TenantID, event.EntityType, event.EntityID,
		event.Action, event.Actor.ID, event.Actor.Role, event.Actor.DisplayName,
		string(before), string(after), string(metadata), event.OccurredAt.UTC())
	if err != nil {
		return fmt.Errorf("record audit event: %w", err)
	}
	return nil
}
