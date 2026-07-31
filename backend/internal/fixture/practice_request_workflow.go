package fixture

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"
)

// PracticeRequestWorkflow coordinates the request board with the practice
// assignment workflow so fulfilling a request reuses the same validated
// assignment path a master would use directly.
type PracticeRequestWorkflow struct {
	mu            sync.Mutex
	Requests      *PracticeRequestStore
	Practice      *PracticeWorkflow
	Notifications *NotificationStore
}

// NewPracticeRequestWorkflow wires a request board to the shared practice workflow.
func NewPracticeRequestWorkflow(requests *PracticeRequestStore, practice *PracticeWorkflow) *PracticeRequestWorkflow {
	return &PracticeRequestWorkflow{Requests: requests, Practice: practice}
}

// ListPracticeRequests implements the practice-request repository used by HTTP handlers.
func (workflow *PracticeRequestWorkflow) ListPracticeRequests(filter PracticeRequestFilter) ([]json.RawMessage, PracticeRequestSummary, error) {
	return workflow.Requests.ListPracticeRequests(filter)
}

// GetPracticeRequest implements the practice-request repository used by HTTP handlers.
func (workflow *PracticeRequestWorkflow) GetPracticeRequest(id string) (json.RawMessage, bool, error) {
	return workflow.Requests.GetPracticeRequest(id)
}

// CreatePracticeRequest lets a master ask HR to schedule a practice slot for one of their employees.
func (workflow *PracticeRequestWorkflow) CreatePracticeRequest(employeeID string, input PracticeRequestInput, actor ReviewActor, now time.Time) (PracticeRequestOperationResult, error) {
	workflow.mu.Lock()
	defer workflow.mu.Unlock()
	if workflow.Requests == nil || workflow.Practice == nil || workflow.Practice.Employees == nil {
		return PracticeRequestOperationResult{}, fmt.Errorf("practice request workflow is not configured")
	}
	if actor.ID == "" || actor.Role == "" {
		return PracticeRequestOperationResult{}, practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	if actor.Role != "master" && !workflow.isMentorEmployee(actor) {
		return PracticeRequestOperationResult{}, practiceError("forbidden", "Запрос практики может создать только наставник.")
	}
	raw, ok := workflow.Practice.Employees.Get(employeeID)
	if !ok || EmployeeArchived(raw) {
		return PracticeRequestOperationResult{}, practiceError("not_found", fmt.Sprintf("employee %q not found", employeeID))
	}
	var employee TaskEmployee
	if err := json.Unmarshal(raw, &employee); err != nil {
		return PracticeRequestOperationResult{}, fmt.Errorf("decode employee for practice request: %w", err)
	}

	item, err := workflow.Requests.create(employee, input, actor, now)
	if err != nil {
		return PracticeRequestOperationResult{}, err
	}
	workflow.Practice.Tasks.AppendAuditEvent(AuditEvent{
		EventID: item.ID + "-created", EntityType: "practice_request", EntityID: item.ID,
		Action:     "practice_request_created",
		Actor:      AuditActor{ID: actor.ID, Role: actor.Role, DisplayName: actor.DisplayName},
		OccurredAt: item.CreatedAt,
		Metadata: map[string]any{
			"employeeId": employeeID, "employeeDisplayName": employee.DisplayName,
			"kitCode": item.KitCode, "title": item.Title, "reason": item.Reason,
		},
	})
	return PracticeRequestOperationResult{
		OperationID: fmt.Sprintf("practice-request-%d", now.UnixNano()),
		Status:      "completed", EntityID: item.ID, Version: item.Version,
	}, nil
}

// FulfillPracticeRequest turns an open request into a real practical-task assignment.
func (workflow *PracticeRequestWorkflow) FulfillPracticeRequest(id string, input PracticalTaskAssignmentInput, actor ReviewActor, now time.Time) (PracticeOperationResult, error) {
	workflow.mu.Lock()
	defer workflow.mu.Unlock()
	if workflow.Requests == nil || workflow.Practice == nil {
		return PracticeOperationResult{}, fmt.Errorf("practice request workflow is not configured")
	}
	raw, ok := workflow.Requests.Get(id)
	if !ok {
		return PracticeOperationResult{}, practiceError("not_found", fmt.Sprintf("practice request %q not found", id))
	}
	var request PracticeRequest
	if err := json.Unmarshal(raw, &request); err != nil {
		return PracticeOperationResult{}, fmt.Errorf("decode practice request: %w", err)
	}
	if request.Status != PracticeRequestStatusOpen {
		return PracticeOperationResult{}, practiceError("version_conflict", "Запрос уже обработан.")
	}

	result, err := workflow.Practice.AssignTask(request.Employee.ID, input, actor, now)
	if err != nil {
		return PracticeOperationResult{}, err
	}
	if _, err := workflow.Requests.resolve(id, PracticeRequestStatusFulfilled, "", result.EntityID, actor, now); err != nil {
		return PracticeOperationResult{}, err
	}
	workflow.Practice.Tasks.AppendAuditEvent(AuditEvent{
		EventID: id + "-fulfilled", EntityType: "practice_request", EntityID: id,
		Action:     "practice_request_fulfilled",
		Actor:      AuditActor{ID: actor.ID, Role: actor.Role, DisplayName: actor.DisplayName},
		OccurredAt: now.UTC().Format(time.RFC3339Nano),
		Metadata:   map[string]any{"taskId": result.EntityID},
	})
	workflow.notifyRequester(request.RequestedBy.ID, fmt.Sprintf("HR назначил практику по запросу «%s» для %s.", request.Title, request.Employee.DisplayName), actor, now)
	return result, nil
}

// DeclinePracticeRequest closes an open request without creating a task.
func (workflow *PracticeRequestWorkflow) DeclinePracticeRequest(id string, input PracticeRequestDeclineInput, actor ReviewActor, now time.Time) (PracticeRequestOperationResult, error) {
	workflow.mu.Lock()
	defer workflow.mu.Unlock()
	if workflow.Requests == nil || workflow.Practice == nil {
		return PracticeRequestOperationResult{}, fmt.Errorf("practice request workflow is not configured")
	}
	if actor.ID == "" || actor.Role == "" {
		return PracticeRequestOperationResult{}, practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	if !CanActAsHR(actor.Role) && actor.Role != "master" {
		return PracticeRequestOperationResult{}, practiceError("forbidden", "Отклонить запрос может HR или наставник.")
	}
	reason := strings.TrimSpace(input.Reason)
	if reason == "" {
		return PracticeRequestOperationResult{}, practiceError("validation_error", "Укажите причину отклонения.")
	}

	item, err := workflow.Requests.resolve(id, PracticeRequestStatusDeclined, reason, "", actor, now)
	if err != nil {
		return PracticeRequestOperationResult{}, err
	}
	workflow.Practice.Tasks.AppendAuditEvent(AuditEvent{
		EventID: id + "-declined", EntityType: "practice_request", EntityID: id,
		Action:     "practice_request_declined",
		Actor:      AuditActor{ID: actor.ID, Role: actor.Role, DisplayName: actor.DisplayName},
		OccurredAt: item.UpdatedAt,
		Metadata:   map[string]any{"reason": reason},
	})
	workflow.notifyRequester(item.RequestedBy.ID, fmt.Sprintf("HR отклонил запрос практики «%s» для %s: %s", item.Title, item.Employee.DisplayName, reason), actor, now)
	return PracticeRequestOperationResult{
		OperationID: fmt.Sprintf("practice-request-decline-%d", now.UnixNano()),
		Status:      "completed", EntityID: item.ID, Version: item.Version,
	}, nil
}

// isMentorEmployee reports whether actor is an "employee" role actor who has
// been marked as a mentor (наставник) on their own employee card, letting
// them request practice slots for their mentees the same way a master would.
func (workflow *PracticeRequestWorkflow) isMentorEmployee(actor ReviewActor) bool {
	if actor.Role != "employee" || workflow.Practice == nil || workflow.Practice.Employees == nil {
		return false
	}
	raw, ok := workflow.Practice.Employees.Get(actor.ID)
	if !ok {
		return false
	}
	var record struct {
		IsMentor bool `json:"isMentor"`
	}
	if err := json.Unmarshal(raw, &record); err != nil {
		return false
	}
	return record.IsMentor
}

// notifyRequester lets the employee who asked for the practice slot see HR's
// decision on their notification bell. CreateNotification only accepts HR/admin
// authors, so a master resolving their own request (self-service) stays silent.
func (workflow *PracticeRequestWorkflow) notifyRequester(requesterID, text string, actor ReviewActor, now time.Time) {
	if workflow.Notifications == nil || requesterID == "" || (actor.Role != "hr" && actor.Role != "admin") {
		return
	}
	_, _ = workflow.Notifications.CreateNotification(requesterID, NotificationCreateInput{Text: text}, actor, now)
}
