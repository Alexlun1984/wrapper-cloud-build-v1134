package fixture

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	PracticeDecisionConfirmed   = "confirmed"
	PracticeDecisionCheckFailed = "check_failed"
	minimumReasonLength         = 10
	defaultNextAttemptWindow    = 72 * time.Hour
)

// PracticeError is a domain error that can be mapped to a stable API error.
type PracticeError struct {
	Code    string
	Message string
}

func (err *PracticeError) Error() string { return err.Message }

func practiceError(code, message string) error {
	return &PracticeError{Code: code, Message: message}
}

type TaskEmployee struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName,omitempty"`
}

type ReviewActor struct {
	ID          string `json:"id"`
	Role        string `json:"role"`
	DisplayName string `json:"displayName"`
}

type PracticeEvidence struct {
	ID       string `json:"id,omitempty"`
	Type     string `json:"type,omitempty"`
	Label    string `json:"label,omitempty"`
	MimeType string `json:"mimeType,omitempty"`
}

type PracticeCriterion struct {
	ID       string `json:"id"`
	Label    string `json:"label,omitempty"`
	Required bool   `json:"required,omitempty"`
	Passed   bool   `json:"passed"`
}

type PracticeCriterionInput struct {
	ID     string `json:"id"`
	Passed bool   `json:"passed"`
}

type PracticeAssessment struct {
	ID           string                   `json:"id"`
	ReviewerID   string                   `json:"reviewerId"`
	ReviewerRole string                   `json:"reviewerRole"`
	ReviewerName string                   `json:"reviewerName"`
	Decision     string                   `json:"decision"`
	Score        int                      `json:"score"`
	Comment      string                   `json:"comment"`
	Criteria     []PracticeCriterionInput `json:"criteria"`
	UpdatedAt    string                   `json:"updatedAt"`
}

type PracticalTask struct {
	ID               string               `json:"id"`
	RootTaskID       string               `json:"rootTaskId,omitempty"`
	Employee         TaskEmployee         `json:"employee"`
	KitCode          string               `json:"kitCode,omitempty"`
	Title            string               `json:"title,omitempty"`
	AttemptNumber    int                  `json:"attemptNumber"`
	Status           string               `json:"status"`
	StatusLabel      string               `json:"statusLabel,omitempty"`
	AssignedAt       string               `json:"assignedAt,omitempty"`
	DueAt            string               `json:"dueAt,omitempty"`
	CriteriaVersion  string               `json:"criteriaVersion,omitempty"`
	Evidence         []PracticeEvidence   `json:"evidence"`
	Criteria         []PracticeCriterion  `json:"criteria"`
	DraftComment     string               `json:"draftComment,omitempty"`
	AssignedReviewer ReviewActor          `json:"assignedReviewer,omitempty"`
	Assessments      []PracticeAssessment `json:"assessments"`
	ReviewHistory    []map[string]any     `json:"reviewHistory"`
	AuditTrail       []map[string]any     `json:"auditTrail"`
	CurrentReview    *PracticeAssessment  `json:"currentReview"`
	Version          int                  `json:"version"`
	NextAttemptID    string               `json:"nextAttemptId,omitempty"`
}

type PracticeReviewInput struct {
	Decision        string                   `json:"decision"`
	Criteria        []PracticeCriterionInput `json:"criteria"`
	Score           int                      `json:"score"`
	Comment         string                   `json:"comment"`
	RevisionReason  string                   `json:"revisionReason,omitempty"`
	ExpectedVersion int                      `json:"expectedVersion"`
}

type ConfirmationCancellationInput struct {
	Reason          string `json:"reason"`
	ExpectedVersion int    `json:"expectedVersion"`
}

type NextAttempt struct {
	ID            string `json:"id"`
	AttemptNumber int    `json:"attemptNumber"`
	Status        string `json:"status"`
}

type PracticeOperationResult struct {
	OperationID       string       `json:"operationId"`
	Status            string       `json:"status"`
	EntityID          string       `json:"entityId"`
	Version           int          `json:"version"`
	EffectiveScore    int          `json:"effectiveScore,omitempty"`
	EffectiveDecision string       `json:"effectiveDecision,omitempty"`
	NextAttempt       *NextAttempt `json:"nextAttempt,omitempty"`
	Cancelled         bool         `json:"cancelled,omitempty"`
	EmployeeID        string       `json:"-"`
	PreviousStatus    string       `json:"-"`
}

// PracticalTaskStore is a concurrency-safe in-memory domain view. Fixture mode
// keeps it in memory; the DuckDB workflow uses a short-lived instance to apply
// the same validated mutation before committing the result transactionally.
type PracticalTaskStore struct {
	mu         sync.RWMutex
	tasks      []*PracticalTask
	byID       map[string]int
	byEmployee map[string][]int
}

// LoadPracticalTasks reads and validates practical-task fixtures from disk.
func LoadPracticalTasks(path string) (*PracticalTaskStore, error) {
	payload, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return NewPracticalTaskStore(payload)
}

// NewPracticalTaskStore validates a practical-task JSON array.
func NewPracticalTaskStore(payload []byte) (*PracticalTaskStore, error) {
	var tasks []*PracticalTask
	if err := json.Unmarshal(payload, &tasks); err != nil {
		return nil, fmt.Errorf("decode practical tasks fixture: %w", err)
	}
	if len(tasks) == 0 {
		return nil, errors.New("practical tasks fixture must not be empty")
	}

	store := &PracticalTaskStore{
		tasks:      make([]*PracticalTask, 0, len(tasks)),
		byID:       make(map[string]int, len(tasks)),
		byEmployee: make(map[string][]int),
	}
	for index, task := range tasks {
		if task == nil || task.ID == "" || task.Employee.ID == "" {
			return nil, fmt.Errorf("practical task at index %d requires id and employee.id", index)
		}
		if _, exists := store.byID[task.ID]; exists {
			return nil, fmt.Errorf("duplicate practical task id %q", task.ID)
		}
		if task.AttemptNumber < 1 {
			task.AttemptNumber = 1
		}
		if task.Version < 1 {
			task.Version = 1
		}
		if task.RootTaskID == "" {
			task.RootTaskID = task.ID
		}
		store.appendLocked(task)
	}
	return store, nil
}

func (store *PracticalTaskStore) appendLocked(task *PracticalTask) {
	index := len(store.tasks)
	store.tasks = append(store.tasks, task)
	store.byID[task.ID] = index
	store.byEmployee[task.Employee.ID] = append(store.byEmployee[task.Employee.ID], index)
}

// Get returns a defensive copy of a full practical-task DTO.
func (store *PracticalTaskStore) Get(id string) (json.RawMessage, bool) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	index, exists := store.byID[id]
	if !exists {
		return nil, false
	}
	payload, err := json.Marshal(store.tasks[index])
	if err != nil {
		return nil, false
	}
	return payload, true
}

// GetPracticalTask implements the practical-task repository used by HTTP handlers.
func (store *PracticalTaskStore) GetPracticalTask(id string) (json.RawMessage, bool, error) {
	payload, ok := store.Get(id)
	return payload, ok, nil
}

// NextForEmployee returns the latest open attempt, or the latest closed one when no open attempt exists.
func (store *PracticalTaskStore) NextForEmployee(employeeID string) (json.RawMessage, bool) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	indexes := store.byEmployee[employeeID]
	if len(indexes) == 0 {
		return nil, false
	}

	selected := indexes[0]
	selectedOpen := isOpenPracticeStatus(store.tasks[selected].Status)
	for _, index := range indexes[1:] {
		candidate := store.tasks[index]
		current := store.tasks[selected]
		candidateOpen := isOpenPracticeStatus(candidate.Status)
		if (candidateOpen && !selectedOpen) || (candidateOpen == selectedOpen && candidate.AttemptNumber > current.AttemptNumber) {
			selected = index
			selectedOpen = candidateOpen
		}
	}
	payload, err := json.Marshal(store.tasks[selected])
	if err != nil {
		return nil, false
	}
	return payload, true
}

// NextPracticalTaskForEmployee implements the practical-task repository used by HTTP handlers.
func (store *PracticalTaskStore) NextPracticalTaskForEmployee(employeeID string) (json.RawMessage, bool, error) {
	payload, ok := store.NextForEmployee(employeeID)
	return payload, ok, nil
}

// SubmitReview creates or revises an assessment after enforcing the agreed domain rules.
func (store *PracticalTaskStore) SubmitReview(id string, input PracticeReviewInput, actor ReviewActor, now time.Time) (PracticeOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()

	index, exists := store.byID[id]
	if !exists {
		return PracticeOperationResult{}, practiceError("not_found", fmt.Sprintf("practical task %q not found", id))
	}
	task := store.tasks[index]
	if err := validateReviewActor(task, actor); err != nil {
		return PracticeOperationResult{}, err
	}
	if input.ExpectedVersion != task.Version {
		return PracticeOperationResult{}, practiceError("version_conflict", "Карточка была изменена. Обновите данные и повторите действие.")
	}
	if task.Status != "awaiting_review" && task.Status != "confirmed" {
		return PracticeOperationResult{}, practiceError("version_conflict", "Проверить можно только завершённую попытку со статусом «На проверке».")
	}
	if len(task.Evidence) == 0 {
		return PracticeOperationResult{}, practiceError("version_conflict", "Сотрудник ещё не отправил материалы завершённой попытки.")
	}
	if input.Score < 0 || input.Score > 100 {
		return PracticeOperationResult{}, practiceError("validation_error", "Оценка должна быть целым числом от 0 до 100.")
	}
	if input.Decision != PracticeDecisionConfirmed && input.Decision != PracticeDecisionCheckFailed {
		return PracticeOperationResult{}, practiceError("validation_error", "Результат должен быть confirmed или check_failed.")
	}

	criteria, err := validateCriteria(task.Criteria, input.Criteria)
	if err != nil {
		return PracticeOperationResult{}, err
	}
	if input.Decision == PracticeDecisionConfirmed {
		for _, criterion := range criteria {
			if criterion.Required && !criterion.Passed {
				return PracticeOperationResult{}, practiceError("validation_error", "Для подтверждения отметьте все обязательные критерии.")
			}
		}
	}
	comment := strings.TrimSpace(input.Comment)
	if input.Decision == PracticeDecisionCheckFailed && utf8.RuneCountInString(comment) < minimumReasonLength {
		return PracticeOperationResult{}, practiceError("validation_error", "Для непройденной проверки нужен комментарий не короче 10 символов.")
	}

	existingIndex := -1
	for i := range task.Assessments {
		if task.Assessments[i].ReviewerID == actor.ID {
			existingIndex = i
			break
		}
	}
	var previous *PracticeAssessment
	if existingIndex >= 0 {
		copy := task.Assessments[existingIndex]
		previous = &copy
		if previous.Decision == PracticeDecisionCheckFailed {
			return PracticeOperationResult{}, practiceError("version_conflict", "Неудачная попытка уже закрыта. Используйте созданную следующую попытку.")
		}
		if utf8.RuneCountInString(strings.TrimSpace(input.RevisionReason)) < minimumReasonLength {
			return PracticeOperationResult{}, practiceError("validation_error", "Для изменения оценки укажите причину не короче 10 символов.")
		}
	}

	previousStatus := task.Status
	timestamp := now.UTC().Format(time.RFC3339Nano)
	reviewerName := actor.DisplayName
	if reviewerName == "" {
		reviewerName = task.AssignedReviewer.DisplayName
	}
	assessment := PracticeAssessment{
		ID:           fmt.Sprintf("%s-ASSESSMENT-%d", task.ID, len(task.Assessments)+1),
		ReviewerID:   actor.ID,
		ReviewerRole: actor.Role,
		ReviewerName: reviewerName,
		Decision:     input.Decision,
		Score:        input.Score,
		Comment:      comment,
		Criteria:     append([]PracticeCriterionInput(nil), input.Criteria...),
		UpdatedAt:    timestamp,
	}
	if previous != nil {
		assessment.ID = previous.ID
		history := assessmentHistory(*previous)
		history["action"] = "review_revised"
		history["revisionReason"] = strings.TrimSpace(input.RevisionReason)
		history["replacedAt"] = timestamp
		task.ReviewHistory = append(task.ReviewHistory, history)
		task.Assessments[existingIndex] = assessment
	} else {
		task.Assessments = append(task.Assessments, assessment)
	}

	task.Criteria = criteria
	task.CurrentReview = &assessment
	effectiveScore := 100
	effectiveDecision := PracticeDecisionConfirmed
	for _, item := range task.Assessments {
		if item.Score < effectiveScore {
			effectiveScore = item.Score
		}
		if item.Decision != PracticeDecisionConfirmed {
			effectiveDecision = PracticeDecisionCheckFailed
		}
	}
	if effectiveDecision == PracticeDecisionConfirmed {
		task.Status = "confirmed"
		task.StatusLabel = "Подтверждено"
	} else {
		task.Status = "check_failed"
		task.StatusLabel = "Проверка не пройдена"
	}
	task.Version++
	action := "review_created"
	if previous != nil {
		action = "review_revised"
	}
	task.AuditTrail = append(task.AuditTrail, map[string]any{
		"type": action, "actorId": actor.ID, "at": timestamp,
	})

	result := PracticeOperationResult{
		OperationID:       fmt.Sprintf("practice-review-%d", now.UnixNano()),
		Status:            "completed",
		EntityID:          task.ID,
		Version:           task.Version,
		EffectiveScore:    effectiveScore,
		EffectiveDecision: effectiveDecision,
		EmployeeID:        task.Employee.ID,
		PreviousStatus:    previousStatus,
	}
	if effectiveDecision == PracticeDecisionCheckFailed {
		result.NextAttempt = store.createNextAttemptLocked(task, now)
	}
	return result, nil
}

// CancelConfirmation cancels a current confirmation while retaining an immutable history entry.
func (store *PracticalTaskStore) CancelConfirmation(id string, input ConfirmationCancellationInput, actor ReviewActor, now time.Time) (PracticeOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	index, exists := store.byID[id]
	if !exists {
		return PracticeOperationResult{}, practiceError("not_found", fmt.Sprintf("practical task %q not found", id))
	}
	task := store.tasks[index]
	if err := validateReviewActor(task, actor); err != nil {
		return PracticeOperationResult{}, err
	}
	if input.ExpectedVersion != task.Version {
		return PracticeOperationResult{}, practiceError("version_conflict", "Карточка была изменена. Обновите данные и повторите действие.")
	}
	if task.CurrentReview == nil || task.CurrentReview.Decision != PracticeDecisionConfirmed || task.Status != "confirmed" {
		return PracticeOperationResult{}, practiceError("version_conflict", "Отменить можно только действующее подтверждение.")
	}
	reason := strings.TrimSpace(input.Reason)
	if utf8.RuneCountInString(reason) < minimumReasonLength {
		return PracticeOperationResult{}, practiceError("validation_error", "Для отмены подтверждения укажите причину не короче 10 символов.")
	}

	timestamp := now.UTC().Format(time.RFC3339Nano)
	history := assessmentHistory(*task.CurrentReview)
	history["action"] = "confirmation_cancelled"
	history["cancellationReason"] = reason
	history["cancelledAt"] = timestamp
	history["cancelledBy"] = actor.ID
	task.ReviewHistory = append(task.ReviewHistory, history)
	task.AuditTrail = append(task.AuditTrail, map[string]any{
		"type": "confirmation_cancelled", "actorId": actor.ID, "reason": reason, "at": timestamp,
	})
	task.Assessments = []PracticeAssessment{}
	task.CurrentReview = nil
	task.Status = "awaiting_review"
	task.StatusLabel = "На проверке"
	task.Version++

	return PracticeOperationResult{
		OperationID:    fmt.Sprintf("practice-cancellation-%d", now.UnixNano()),
		Status:         "completed",
		EntityID:       task.ID,
		Version:        task.Version,
		Cancelled:      true,
		EmployeeID:     task.Employee.ID,
		PreviousStatus: "confirmed",
	}, nil
}

func validateReviewActor(task *PracticalTask, actor ReviewActor) error {
	if actor.ID == "" || actor.Role == "" {
		return practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	if actor.Role != "master" {
		return practiceError("forbidden", "Проверять практику может только мастер.")
	}
	if actor.ID != task.AssignedReviewer.ID {
		return practiceError("forbidden", fmt.Sprintf("Практику может проверить только назначенный мастер %s.", task.AssignedReviewer.DisplayName))
	}
	return nil
}

func validateCriteria(existing []PracticeCriterion, submitted []PracticeCriterionInput) ([]PracticeCriterion, error) {
	if len(existing) != len(submitted) {
		return nil, practiceError("validation_error", "Переданы не все критерии проверки.")
	}
	values := make(map[string]bool, len(submitted))
	for _, item := range submitted {
		if item.ID == "" {
			return nil, practiceError("validation_error", "У каждого критерия должен быть id.")
		}
		if _, duplicate := values[item.ID]; duplicate {
			return nil, practiceError("validation_error", fmt.Sprintf("Критерий %q передан повторно.", item.ID))
		}
		values[item.ID] = item.Passed
	}
	result := append([]PracticeCriterion(nil), existing...)
	for index := range result {
		passed, ok := values[result[index].ID]
		if !ok {
			return nil, practiceError("validation_error", fmt.Sprintf("Не передан критерий %q.", result[index].ID))
		}
		result[index].Passed = passed
		delete(values, result[index].ID)
	}
	if len(values) > 0 {
		return nil, practiceError("validation_error", "Передан неизвестный критерий проверки.")
	}
	return result, nil
}

func assessmentHistory(assessment PracticeAssessment) map[string]any {
	payload, _ := json.Marshal(assessment)
	result := make(map[string]any)
	_ = json.Unmarshal(payload, &result)
	return result
}

func (store *PracticalTaskStore) createNextAttemptLocked(task *PracticalTask, now time.Time) *NextAttempt {
	if task.NextAttemptID != "" {
		if index, exists := store.byID[task.NextAttemptID]; exists {
			existing := store.tasks[index]
			return &NextAttempt{ID: existing.ID, AttemptNumber: existing.AttemptNumber, Status: existing.Status}
		}
	}
	rootID := task.RootTaskID
	if rootID == "" {
		rootID = task.ID
	}
	attemptNumber := task.AttemptNumber + 1
	id := fmt.Sprintf("%s-A%d", rootID, attemptNumber)
	for {
		if _, exists := store.byID[id]; !exists {
			break
		}
		attemptNumber++
		id = fmt.Sprintf("%s-A%d", rootID, attemptNumber)
	}
	next := &PracticalTask{
		ID:               id,
		RootTaskID:       rootID,
		Employee:         task.Employee,
		KitCode:          task.KitCode,
		Title:            task.Title,
		AttemptNumber:    attemptNumber,
		Status:           "assigned",
		StatusLabel:      "Назначено",
		AssignedAt:       now.Format("2006-01-02"),
		DueAt:            now.Add(defaultNextAttemptWindow).Format(time.RFC3339),
		CriteriaVersion:  task.CriteriaVersion,
		Evidence:         []PracticeEvidence{},
		Criteria:         append([]PracticeCriterion(nil), task.Criteria...),
		AssignedReviewer: task.AssignedReviewer,
		Assessments:      []PracticeAssessment{},
		ReviewHistory:    []map[string]any{},
		AuditTrail: []map[string]any{{
			"type": "attempt_created", "sourceAttemptId": task.ID, "createdAt": now.UTC().Format(time.RFC3339Nano),
		}},
		CurrentReview: nil,
		Version:       1,
	}
	for index := range next.Criteria {
		next.Criteria[index].Passed = false
	}
	task.NextAttemptID = next.ID
	store.appendLocked(next)
	return &NextAttempt{ID: next.ID, AttemptNumber: next.AttemptNumber, Status: next.Status}
}

func isOpenPracticeStatus(status string) bool {
	return status != "confirmed" && status != "check_failed"
}
