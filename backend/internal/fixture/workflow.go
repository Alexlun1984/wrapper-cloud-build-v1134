package fixture

import (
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
