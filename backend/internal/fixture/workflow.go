package fixture

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// PracticeWorkflow coordinates both in-memory projections for fixture-mode tests.
// Durable deployments use the DuckDB workflow, which commits both projections and
// audit events atomically.
type PracticeWorkflow struct {
	mu        sync.Mutex
	Tasks     *PracticalTaskStore
	Employees *EmployeeStore
}

func (workflow *PracticeWorkflow) CreateEmployee(input CreateEmployeeInput, actor ReviewActor, now time.Time) (EmployeeOperationResult, error) {
	return workflow.Employees.CreateEmployee(input, actor, now)
}

func (workflow *PracticeWorkflow) AssignDevelopmentPlan(id string, input AssignDevelopmentPlanInput, actor ReviewActor, now time.Time) (EmployeeOperationResult, error) {
	if blocked, exists := workflow.Employees.IsAccessBlocked(id); exists && blocked {
		return EmployeeOperationResult{}, practiceError("access_blocked", "Развитие сотрудника заблокировано его кадровым статусом.")
	}
	return workflow.Employees.AssignDevelopmentPlan(id, input, actor, now)
}

func (workflow *PracticeWorkflow) RecordAttestation(id string, input AttestationInput, actor ReviewActor, now time.Time) (EmployeeOperationResult, error) {
	if blocked, exists := workflow.Employees.IsAccessBlocked(id); exists && blocked {
		return EmployeeOperationResult{}, practiceError("access_blocked", "Аттестация сотрудника заблокирована его кадровым статусом.")
	}
	return workflow.Employees.RecordAttestation(id, input, actor, now)
}

func (workflow *PracticeWorkflow) ChangeCoefficient(id string, input CoefficientChangeInput, actor ReviewActor, now time.Time) (EmployeeOperationResult, error) {
	return workflow.Employees.ChangeCoefficient(id, input, actor, now)
}

func (workflow *PracticeWorkflow) SetMentorStatus(id string, input MentorAssignmentInput, actor ReviewActor, now time.Time) (EmployeeOperationResult, error) {
	return workflow.Employees.SetMentorStatus(id, input, actor, now)
}

func (workflow *PracticeWorkflow) SetCuratorStatus(id string, input CuratorAssignmentInput, actor ReviewActor, now time.Time) (EmployeeOperationResult, error) {
	return workflow.Employees.SetCuratorStatus(id, input, actor, now)
}

// UpdateEmployeeProfile coordinates the employee projection, open task ownership
// and fixture audit under the same in-process mutex.
func (workflow *PracticeWorkflow) UpdateEmployeeProfile(id string, input EmployeeProfileUpdateInput, actor ReviewActor, now time.Time) (EmployeeOperationResult, error) {
	workflow.mu.Lock()
	defer workflow.mu.Unlock()
	if workflow.Tasks == nil || workflow.Employees == nil {
		return EmployeeOperationResult{}, fmt.Errorf("fixture workflow is not configured")
	}
	before, ok := workflow.Employees.Get(id)
	if !ok {
		return EmployeeOperationResult{}, practiceError("not_found", fmt.Sprintf("employee %q not found", id))
	}
	result, err := workflow.Employees.UpdateEmployeeProfile(id, input, actor, now)
	if err != nil {
		return EmployeeOperationResult{}, err
	}
	after, _ := workflow.Employees.Get(id)
	master := ReviewActor{ID: result.MasterID, Role: "master"}
	if team, ok, _ := workflow.Employees.TeamByID(result.TeamID); ok {
		master = team.Master
	} else if branch, ok := EmployeeBranchByID(input.BranchID); ok {
		master = branch.Master
	}
	reassigned := workflow.Tasks.ReassignOpenTasks(id, master, actor, now)
	workflow.Tasks.AppendAuditEvent(AuditEvent{
		EventID: result.OperationID + "-employee", OperationID: result.OperationID,
		EntityType: "employee", EntityID: id, Action: "employee_profile_updated",
		Actor:      AuditActor{ID: actor.ID, Role: actor.Role, DisplayName: actor.DisplayName},
		OccurredAt: now.UTC().Format(time.RFC3339Nano),
		Metadata: map[string]any{
			"reason": input.Reason, "reassignedOpenTaskCount": reassigned,
			"piiExpiresAt":     now.UTC().AddDate(1, 0, 0).Format(time.RFC3339Nano),
			"changedFields":    changedEmployeeFields(before, after, false),
			"piiChangedFields": changedEmployeeFields(before, after, true),
		},
	})
	return result, nil
}

// ArchiveEmployee soft-deletes an employee card with an audit event.
func (workflow *PracticeWorkflow) ArchiveEmployee(id string, input EmployeeArchiveInput, actor ReviewActor, now time.Time) (EmployeeOperationResult, error) {
	workflow.mu.Lock()
	defer workflow.mu.Unlock()
	if workflow.Tasks == nil || workflow.Employees == nil {
		return EmployeeOperationResult{}, fmt.Errorf("fixture workflow is not configured")
	}
	before, ok := workflow.Employees.Get(id)
	if !ok {
		return EmployeeOperationResult{}, practiceError("not_found", fmt.Sprintf("employee %q not found", id))
	}
	result, err := workflow.Employees.ArchiveEmployee(id, input, actor, now)
	if err != nil {
		return EmployeeOperationResult{}, err
	}
	after, _ := workflow.Employees.Get(id)
	workflow.Tasks.AppendAuditEvent(AuditEvent{
		EventID: result.OperationID + "-employee", OperationID: result.OperationID,
		EntityType: "employee", EntityID: id, Action: "employee_archived",
		Actor:      AuditActor{ID: actor.ID, Role: actor.Role, DisplayName: actor.DisplayName},
		OccurredAt: now.UTC().Format(time.RFC3339Nano),
		Metadata: map[string]any{
			"reason": input.Reason, "beforeArchived": EmployeeArchived(before), "afterArchived": EmployeeArchived(after),
		},
	})
	return result, nil
}

func changedEmployeeFields(before, after json.RawMessage, pii bool) []string {
	var previous, next map[string]any
	_ = json.Unmarshal(before, &previous)
	_ = json.Unmarshal(after, &next)
	piiFields := map[string]bool{"lastName": true, "firstName": true, "patronymic": true, "displayName": true}
	fields := []string{"lastName", "firstName", "patronymic", "displayName", "branchId", "teamId", "teamTitle", "assignedMaster", "employmentStatus", "jobTitle", "access"}
	result := make([]string, 0)
	for _, field := range fields {
		if piiFields[field] != pii {
			continue
		}
		left, _ := json.Marshal(previous[field])
		right, _ := json.Marshal(next[field])
		if string(left) != string(right) {
			result = append(result, field)
		}
	}
	return result
}

// AssignTask creates a master-owned practical task and updates the employee projection.
func (workflow *PracticeWorkflow) AssignTask(employeeID string, input PracticalTaskAssignmentInput, actor ReviewActor, now time.Time) (PracticeOperationResult, error) {
	workflow.mu.Lock()
	defer workflow.mu.Unlock()
	if workflow.Tasks == nil || workflow.Employees == nil {
		return PracticeOperationResult{}, fmt.Errorf("fixture workflow is not configured")
	}
	raw, ok := workflow.Employees.Get(employeeID)
	if !ok {
		return PracticeOperationResult{}, practiceError("not_found", fmt.Sprintf("employee %q not found", employeeID))
	}
	if EmployeeAccessBlocked(raw) {
		return PracticeOperationResult{}, practiceError("access_blocked", "Практика сотрудника заблокирована его кадровым статусом.")
	}
	var employee TaskEmployee
	if err := json.Unmarshal(raw, &employee); err != nil {
		return PracticeOperationResult{}, fmt.Errorf("decode employee for task assignment: %w", err)
	}
	var employeeDocument map[string]any
	if err := json.Unmarshal(raw, &employeeDocument); err != nil {
		return PracticeOperationResult{}, fmt.Errorf("decode employee version for task assignment: %w", err)
	}
	if actor.Role != "master" && !(actor.Role == "employee" && workflow.Employees.IsMentorOf(actor.ID, employeeID)) {
		return PracticeOperationResult{}, practiceError("forbidden", "Назначать практическое задание может только наставник.")
	}
	version := jsonInteger(employeeDocument["version"])
	if version < 1 {
		version = 1
	}
	if input.ExpectedVersion != version {
		return PracticeOperationResult{}, practiceError("version_conflict", "Карточка сотрудника была изменена. Обновите данные и повторите действие.")
	}
	result, err := workflow.Tasks.AssignTask(employee, input, actor, now)
	if err != nil {
		return PracticeOperationResult{}, err
	}
	if err := workflow.Employees.ApplyPracticeAssignment(employeeID, input, actor, now); err != nil {
		return PracticeOperationResult{}, err
	}
	return result, nil
}

// SubmitAttempt stores an employee submission and updates its employee projection.
func (workflow *PracticeWorkflow) SubmitAttempt(id string, input PracticeSubmissionInput, actor ReviewActor, now time.Time) (PracticeOperationResult, error) {
	workflow.mu.Lock()
	defer workflow.mu.Unlock()
	if workflow.Tasks == nil || workflow.Employees == nil {
		return PracticeOperationResult{}, fmt.Errorf("fixture workflow is not configured")
	}
	taskRaw, ok := workflow.Tasks.Get(id)
	if !ok {
		return PracticeOperationResult{}, practiceError("not_found", fmt.Sprintf("practical task %q not found", id))
	}
	var task PracticalTask
	if err := json.Unmarshal(taskRaw, &task); err != nil {
		return PracticeOperationResult{}, fmt.Errorf("decode practical task: %w", err)
	}
	if blocked, exists := workflow.Employees.IsAccessBlocked(task.Employee.ID); exists && blocked {
		return PracticeOperationResult{}, practiceError("access_blocked", "Практика сотрудника заблокирована его кадровым статусом.")
	}
	result, err := workflow.Tasks.SubmitAttempt(id, input, actor, now)
	if err != nil {
		return PracticeOperationResult{}, err
	}
	if err := workflow.Employees.ApplyPracticeSubmission(result.EmployeeID); err != nil {
		return PracticeOperationResult{}, err
	}
	return result, nil
}

func NewPracticeWorkflow(tasks *PracticalTaskStore, employees *EmployeeStore) *PracticeWorkflow {
	return &PracticeWorkflow{Tasks: tasks, Employees: employees}
}

func (workflow *PracticeWorkflow) SubmitReview(id string, input PracticeReviewInput, actor ReviewActor, now time.Time) (PracticeOperationResult, error) {
	workflow.mu.Lock()
	defer workflow.mu.Unlock()
	if workflow.Tasks == nil || workflow.Employees == nil {
		return PracticeOperationResult{}, fmt.Errorf("fixture workflow is not configured")
	}
	taskRaw, ok := workflow.Tasks.Get(id)
	if !ok {
		return PracticeOperationResult{}, practiceError("not_found", fmt.Sprintf("practical task %q not found", id))
	}
	var task PracticalTask
	if err := json.Unmarshal(taskRaw, &task); err != nil {
		return PracticeOperationResult{}, fmt.Errorf("decode practical task: %w", err)
	}
	if blocked, exists := workflow.Employees.IsAccessBlocked(task.Employee.ID); exists && blocked {
		return PracticeOperationResult{}, practiceError("access_blocked", "Практика сотрудника заблокирована его кадровым статусом.")
	}
	result, err := workflow.Tasks.SubmitReview(id, input, actor, now)
	if err != nil {
		return PracticeOperationResult{}, err
	}
	if err := workflow.Employees.ApplyPracticeReview(result.EmployeeID, result); err != nil {
		return PracticeOperationResult{}, err
	}
	return result, nil
}

func (workflow *PracticeWorkflow) CancelConfirmation(id string, input ConfirmationCancellationInput, actor ReviewActor, now time.Time) (PracticeOperationResult, error) {
	workflow.mu.Lock()
	defer workflow.mu.Unlock()
	if workflow.Tasks == nil || workflow.Employees == nil {
		return PracticeOperationResult{}, fmt.Errorf("fixture workflow is not configured")
	}
	result, err := workflow.Tasks.CancelConfirmation(id, input, actor, now)
	if err != nil {
		return PracticeOperationResult{}, err
	}
	return result, nil
}
