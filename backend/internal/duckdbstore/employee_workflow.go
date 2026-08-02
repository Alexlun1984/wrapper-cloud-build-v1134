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
	if err := insertEmployeeLearningProgress(ctx, tx, store.tenantID, result.EntityID, now); err != nil {
		return fixture.EmployeeOperationResult{}, err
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

// UpdateEmployeeProfile persists the HR change, dependent task ownership and
// both audit layers atomically. Name values are stored separately with a
// one-year expiry, while the immutable event retains only field names.
func (store *Store) UpdateEmployeeProfile(id string, input fixture.EmployeeProfileUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.EmployeeOperationResult, error) {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()

	ctx := context.Background()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fixture.EmployeeOperationResult{}, fmt.Errorf("begin employee profile update: %w", err)
	}
	defer tx.Rollback()

	view, before, databaseVersion, err := store.loadEmployeeForWrite(ctx, tx, id)
	if err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	teamItems, err := loadTeamsForWrite(ctx, tx, store.tenantID)
	if err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	view.SetTeams(fixture.NewTeamStoreWithItems(teamItems))
	result, err := view.UpdateEmployeeProfile(id, input, actor, now)
	if err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	after, ok := view.Get(id)
	if !ok {
		return fixture.EmployeeOperationResult{}, fmt.Errorf("updated employee %q disappeared", id)
	}
	beforeDocument, err := decodeJSONDocument(before)
	if err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	afterDocument, err := decodeJSONDocument(after)
	if err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	branchChanged := jsonString(beforeDocument["branchId"]) != jsonString(afterDocument["branchId"])
	masterChanged := jsonString(beforeDocument["assignedMaster"]) != jsonString(afterDocument["assignedMaster"])
	master := fixture.ReviewActor{ID: result.MasterID, Role: "master"}
	if team, ok := fixture.MasterByID(result.MasterID); ok {
		master = team
	}
	branch := fixture.EmployeeBranch{
		ID: result.BranchID, TeamID: result.TeamID, Master: master,
	}

	if err := insertOperation(ctx, tx, store.tenantID, result.OperationID, "employee_profile_update", "employee", id, actor, now); err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	if err := updateEmployee(ctx, tx, store.tenantID, id, databaseVersion, after, now); err != nil {
		return fixture.EmployeeOperationResult{}, err
	}

	reassigned, err := store.reassignOpenTasks(ctx, tx, id, branch, actor, result.OperationID, now, branchChanged || masterChanged)
	if err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	eventID := result.OperationID + "-employee"
	piiFields, regularFields := changedProfileFields(beforeDocument, afterDocument)
	redactedBefore, err := redactEmployeePII(beforeDocument)
	if err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	redactedAfter, err := redactEmployeePII(afterDocument)
	if err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	expiresAt := now.UTC().AddDate(1, 0, 0)
	if err := insertAuditEvent(ctx, tx, auditEvent{
		EventID: eventID, OperationID: result.OperationID,
		TenantID: store.tenantID, EntityType: "employee", EntityID: id,
		Action: "employee_profile_updated", Actor: actor, Before: redactedBefore, After: redactedAfter,
		Metadata: map[string]any{
			"reason": input.Reason, "changedFields": regularFields,
			"piiChangedFields": piiFields, "piiExpiresAt": expiresAt.Format(time.RFC3339Nano),
			"reassignedOpenTaskCount": reassigned,
		}, OccurredAt: now,
	}); err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	if len(piiFields) > 0 {
		payload, err := json.Marshal(map[string]any{
			"before": selectEmployeePII(beforeDocument),
			"after":  selectEmployeePII(afterDocument),
		})
		if err != nil {
			return fixture.EmployeeOperationResult{}, fmt.Errorf("encode employee profile PII audit: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO audit_pii_payloads(event_id, tenant_id, payload, expires_at, created_at)
			VALUES (?, ?, CAST(? AS JSON), ?, ?)`,
			eventID, store.tenantID, string(payload), expiresAt, now.UTC()); err != nil {
			return fixture.EmployeeOperationResult{}, fmt.Errorf("record employee profile PII audit: %w", err)
		}
	}
	if err := completeEmployeeOperation(ctx, tx, store.tenantID, result.OperationID, now); err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return fixture.EmployeeOperationResult{}, fmt.Errorf("commit employee profile update: %w", err)
	}
	return result, nil
}

// ArchiveEmployee soft-deletes an employee card with an audit event.
func (store *Store) ArchiveEmployee(id string, input fixture.EmployeeArchiveInput, actor fixture.ReviewActor, now time.Time) (fixture.EmployeeOperationResult, error) {
	return store.runEmployeeOperation(id, "employee_archive", "employee_archived", actor, now, func(view *fixture.EmployeeStore) (fixture.EmployeeOperationResult, error) {
		return view.ArchiveEmployee(id, input, actor, now)
	}, map[string]any{"reason": input.Reason})
}

func (store *Store) reassignOpenTasks(ctx context.Context, tx *sql.Tx, employeeID string, branch fixture.EmployeeBranch, actor fixture.ReviewActor, operationID string, now time.Time, enabled bool) (int, error) {
	if !enabled {
		return 0, nil
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT id, version, payload::VARCHAR FROM practical_tasks
		WHERE tenant_id = ? AND employee_id = ? AND status <> 'closed'
		ORDER BY id`, store.tenantID, employeeID)
	if err != nil {
		return 0, fmt.Errorf("list open tasks for reassignment: %w", err)
	}
	type openTask struct {
		id, payload string
		version     int
	}
	tasks := make([]openTask, 0)
	for rows.Next() {
		var task openTask
		if err := rows.Scan(&task.id, &task.version, &task.payload); err != nil {
			rows.Close()
			return 0, fmt.Errorf("scan open task for reassignment: %w", err)
		}
		tasks = append(tasks, task)
	}
	if err := rows.Close(); err != nil {
		return 0, fmt.Errorf("close open task reassignment rows: %w", err)
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("iterate open tasks for reassignment: %w", err)
	}
	reassigned := 0
	for _, task := range tasks {
		view, err := fixture.NewPracticalTaskStore([]byte("[" + task.payload + "]"))
		if err != nil {
			return 0, fmt.Errorf("build task reassignment view: %w", err)
		}
		if view.ReassignOpenTasks(employeeID, branch.Master, actor, now) == 0 {
			continue
		}
		after, ok := view.Get(task.id)
		if !ok {
			return 0, fmt.Errorf("reassigned task %q disappeared", task.id)
		}
		if err := updateTask(ctx, tx, store.tenantID, task.version, after, now); err != nil {
			return 0, err
		}
		if err := insertAuditEvent(ctx, tx, auditEvent{
			EventID: fmt.Sprintf("%s-task-%d", operationID, reassigned+1), OperationID: operationID,
			TenantID: store.tenantID, EntityType: "practical_task", EntityID: task.id,
			Action: "practice_reviewer_reassigned", Actor: actor, Before: json.RawMessage(task.payload), After: after,
			Metadata: map[string]any{"employeeId": employeeID, "reviewerId": branch.Master.ID}, OccurredAt: now,
		}); err != nil {
			return 0, err
		}
		reassigned++
	}
	return reassigned, nil
}

func decodeJSONDocument(raw json.RawMessage) (map[string]any, error) {
	var document map[string]any
	if err := json.Unmarshal(raw, &document); err != nil {
		return nil, fmt.Errorf("decode employee profile document: %w", err)
	}
	return document, nil
}

func jsonString(value any) string {
	text, _ := value.(string)
	return text
}

func changedProfileFields(before, after map[string]any) ([]string, []string) {
	piiSet := map[string]bool{"lastName": true, "firstName": true, "patronymic": true, "displayName": true}
	fields := []string{"lastName", "firstName", "patronymic", "displayName", "branchId", "branchTitle", "teamId", "teamTitle", "assignedMaster", "employmentStatus", "employmentStatusLabel", "jobTitle", "jobTitleLabel", "access", "learningAccessBlocked"}
	piiFields := make([]string, 0)
	regularFields := make([]string, 0)
	for _, field := range fields {
		left, _ := json.Marshal(before[field])
		right, _ := json.Marshal(after[field])
		if string(left) == string(right) {
			continue
		}
		if piiSet[field] {
			piiFields = append(piiFields, field)
		} else {
			regularFields = append(regularFields, field)
		}
	}
	return piiFields, regularFields
}

func redactEmployeePII(document map[string]any) (json.RawMessage, error) {
	clone := make(map[string]any, len(document))
	for key, value := range document {
		clone[key] = value
	}
	for _, field := range []string{"lastName", "firstName", "patronymic", "displayName"} {
		delete(clone, field)
	}
	return json.Marshal(clone)
}

func selectEmployeePII(document map[string]any) map[string]any {
	result := make(map[string]any)
	for _, field := range []string{"lastName", "firstName", "patronymic", "displayName"} {
		if value, exists := document[field]; exists {
			result[field] = value
		}
	}
	return result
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

// SetMentorStatus persists the "Наставник" attribute toggle on an employee's own card.
func (store *Store) SetMentorStatus(id string, input fixture.MentorAssignmentInput, actor fixture.ReviewActor, now time.Time) (fixture.EmployeeOperationResult, error) {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()

	ctx := context.Background()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fixture.EmployeeOperationResult{}, fmt.Errorf("begin mentor assignment: %w", err)
	}
	defer tx.Rollback()

	view, records, err := store.loadAllEmployeesForWrite(ctx, tx)
	if err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	target, exists := records[id]
	if !exists {
		return fixture.EmployeeOperationResult{}, &fixture.PracticeError{Code: "not_found", Message: fmt.Sprintf("employee %q not found", id)}
	}
	result, err := view.SetMentorStatus(id, input, actor, now)
	if err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	afterMentor, ok := view.Get(id)
	if !ok {
		return fixture.EmployeeOperationResult{}, fmt.Errorf("mutated mentor %q disappeared", id)
	}

	metadata := map[string]any{
		"isMentor": input.IsMentor, "menteeIds": input.MenteeIDs,
		"mentorSupplementByn": 0, "reason": input.Reason,
	}
	if input.IsMentor {
		metadata["mentorSupplementByn"] = fixture.MentorSupplementByn
	}
	if err := insertOperation(ctx, tx, store.tenantID, result.OperationID, "mentor_assignment", "employee", id, actor, now); err != nil {
		return fixture.EmployeeOperationResult{}, err
	}

	changedMentees := 0
	for employeeID, record := range records {
		after, exists := view.Get(employeeID)
		if !exists {
			return fixture.EmployeeOperationResult{}, fmt.Errorf("employee %q disappeared during mentor assignment", employeeID)
		}
		if string(after) == string(record.payload) {
			continue
		}
		if err := updateEmployee(ctx, tx, store.tenantID, employeeID, record.version, after, now); err != nil {
			return fixture.EmployeeOperationResult{}, err
		}
		if employeeID == id {
			continue
		}
		changedMentees++
		if err := insertAuditEvent(ctx, tx, auditEvent{
			EventID: fmt.Sprintf("%s-mentee-%d", result.OperationID, changedMentees), OperationID: result.OperationID,
			TenantID: store.tenantID, EntityType: "employee", EntityID: employeeID,
			Action: "employee_mentor_changed", Actor: actor, Before: record.payload, After: after,
			Metadata: map[string]any{"mentorId": id, "isMentorActive": input.IsMentor}, OccurredAt: now,
		}); err != nil {
			return fixture.EmployeeOperationResult{}, err
		}
	}
	metadata["changedMenteeCount"] = changedMentees
	if err := insertAuditEvent(ctx, tx, auditEvent{
		EventID: result.OperationID + "-employee", OperationID: result.OperationID,
		TenantID: store.tenantID, EntityType: "employee", EntityID: id,
		Action: "mentor_status_changed", Actor: actor, Before: target.payload, After: afterMentor,
		Metadata: metadata, OccurredAt: now,
	}); err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	if err := completeEmployeeOperation(ctx, tx, store.tenantID, result.OperationID, now); err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return fixture.EmployeeOperationResult{}, fmt.Errorf("commit mentor assignment: %w", err)
	}
	return result, nil
}

func (store *Store) SetCuratorStatus(id string, input fixture.CuratorAssignmentInput, actor fixture.ReviewActor, now time.Time) (fixture.EmployeeOperationResult, error) {
	return store.runEmployeeOperation(id, "curator_assignment", "curator_status_changed", actor, now, func(view *fixture.EmployeeStore) (fixture.EmployeeOperationResult, error) {
		return view.SetCuratorStatus(id, input, actor, now)
	}, map[string]any{"isCurator": input.IsCurator, "reason": input.Reason})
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

	var view *fixture.EmployeeStore
	var before json.RawMessage
	var databaseVersion int
	if operationType == "attestation_recording" && actor.Role == fixture.RoleEmployee {
		var records map[string]employeeWriteRecord
		view, records, err = store.loadAllEmployeesForWrite(ctx, tx)
		if err == nil {
			record, exists := records[id]
			if !exists {
				err = &fixture.PracticeError{Code: "not_found", Message: fmt.Sprintf("employee %q not found", id)}
			} else {
				before = record.payload
				databaseVersion = record.version
			}
		}
	} else {
		view, before, databaseVersion, err = store.loadEmployeeForWrite(ctx, tx, id)
	}
	if err != nil {
		return fixture.EmployeeOperationResult{}, err
	}
	if (operationType == "development_plan_assignment" || operationType == "attestation_recording") && fixture.EmployeeAccessBlocked(before) {
		return fixture.EmployeeOperationResult{}, &fixture.PracticeError{Code: "access_blocked", Message: "Развитие сотрудника заблокировано его кадровым статусом."}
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

type employeeWriteRecord struct {
	version int
	payload json.RawMessage
}

// loadAllEmployeesForWrite builds the complete employee projection used by
// operations whose validation or side effects span a mentor and their mentees.
func (store *Store) loadAllEmployeesForWrite(ctx context.Context, tx *sql.Tx) (*fixture.EmployeeStore, map[string]employeeWriteRecord, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT id, version, payload::VARCHAR FROM employees
		WHERE tenant_id = ? ORDER BY display_order, id`, store.tenantID)
	if err != nil {
		return nil, nil, fmt.Errorf("load employee projections: %w", err)
	}
	records := make(map[string]employeeWriteRecord)
	payloads := make([]json.RawMessage, 0)
	for rows.Next() {
		var id, payload string
		var version int
		if err := rows.Scan(&id, &version, &payload); err != nil {
			rows.Close()
			return nil, nil, fmt.Errorf("scan employee projection: %w", err)
		}
		raw := json.RawMessage(payload)
		records[id] = employeeWriteRecord{version: version, payload: raw}
		payloads = append(payloads, raw)
	}
	if err := rows.Close(); err != nil {
		return nil, nil, fmt.Errorf("close employee projection rows: %w", err)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("iterate employee projections: %w", err)
	}
	encoded, err := json.Marshal(payloads)
	if err != nil {
		return nil, nil, fmt.Errorf("encode employee projections: %w", err)
	}
	view, err := fixture.NewEmployeeStore(encoded)
	if err != nil {
		return nil, nil, fmt.Errorf("build employee projections: %w", err)
	}
	return view, records, nil
}
