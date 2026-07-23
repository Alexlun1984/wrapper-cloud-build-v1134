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
	var employee TaskEmployee
	if err := json.Unmarshal(raw, &employee); err != nil {
		return PracticeOperationResult{}, fmt.Errorf("decode employee for task assignment: %w", err)
	}
	var employeeDocument map[string]any
	if err := json.Unmarshal(raw, &employeeDocument); err != nil {
		return PracticeOperationResult{}, fmt.Errorf("decode employee version for task assignment: %w", err)
	}
	if actor.Role != "master" {
		return PracticeOperationResult{}, practiceError("forbidden", "Назначать практическое задание может только мастер.")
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
	result, err := workflow.Tasks.SubmitReview(id, input, actor, now)
	if err != nil {
		return PracticeOperationResult{}, err
	}
	if err := workflow.Employees.ApplyPracticeReview(result.EmployeeID, result.PreviousStatus, result.EffectiveDecision); err != nil {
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
	if err := workflow.Employees.ApplyPracticeCancellation(result.EmployeeID); err != nil {
		return PracticeOperationResult{}, err
	}
	return result, nil
}
