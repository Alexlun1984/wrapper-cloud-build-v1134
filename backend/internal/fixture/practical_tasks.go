package fixture

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	PracticeDecisionAccepted             = "accepted"
	PracticeDecisionAcceptedWithComments = "accepted_with_comments"
	PracticeDecisionNotAccepted          = "not_accepted"
)

var ErrInvalidPracticeStatus = errors.New("status must be one of: all, assigned, in_progress, awaiting_review, closed")

type PracticalTaskFilter struct {
	Query      string
	Status     string
	EmployeeID string
	ReviewerID string
}

type PracticalTaskSummary struct {
	Total          int `json:"total"`
	Open           int `json:"open"`
	AwaitingReview int `json:"awaitingReview"`
	Closed         int `json:"closed"`
}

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
	Email       string `json:"email,omitempty"`
}

type PracticeEvidence struct {
	ID        string `json:"id,omitempty"`
	Type      string `json:"type,omitempty"`
	Label     string `json:"label,omitempty"`
	MimeType  string `json:"mimeType,omitempty"`
	URL       string `json:"url,omitempty"`
	SizeBytes int64  `json:"sizeBytes,omitempty"`
}

type PracticeCriterionDefinition struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Required bool   `json:"required"`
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
	Version      int                      `json:"version"`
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
}

type PracticeReviewInput struct {
	Decision        string                   `json:"decision"`
	Criteria        []PracticeCriterionInput `json:"criteria"`
	Score           int                      `json:"score"`
	Comment         string                   `json:"comment"`
	ExpectedVersion int                      `json:"expectedVersion"`
}

type PracticalTaskAssignmentInput struct {
	Title           string                        `json:"title"`
	KitCode         string                        `json:"kitCode"`
	DueAt           string                        `json:"dueAt"`
	CriteriaVersion string                        `json:"criteriaVersion"`
	Criteria        []PracticeCriterionDefinition `json:"criteria"`
	ExpectedVersion int                           `json:"expectedVersion"`
}

type PracticeSubmissionInput struct {
	Comment         string             `json:"comment"`
	Evidence        []PracticeEvidence `json:"evidence"`
	ExpectedVersion int                `json:"expectedVersion"`
}

type ConfirmationCancellationInput struct {
	Reason          string `json:"reason"`
	ExpectedVersion int    `json:"expectedVersion"`
}

type PracticeOperationResult struct {
	OperationID       string `json:"operationId"`
	Status            string `json:"status"`
	EntityID          string `json:"entityId"`
	Version           int    `json:"version"`
	EffectiveScore    int    `json:"effectiveScore,omitempty"`
	EffectiveDecision string `json:"effectiveDecision,omitempty"`
	Cancelled         bool   `json:"cancelled,omitempty"`
	EmployeeID        string `json:"-"`
	PreviousStatus    string `json:"-"`
	TaskTitle         string `json:"-"`
	AssessmentID      string `json:"-"`
	ReviewerID        string `json:"-"`
	ReviewedAt        string `json:"-"`
	Comment           string `json:"-"`
}

// PracticalTaskStore is a concurrency-safe in-memory domain view. Fixture mode
// keeps it in memory; the DuckDB workflow uses a short-lived instance to apply
// the same validated mutation before committing the result transactionally.
type PracticalTaskStore struct {
	mu          sync.RWMutex
	tasks       []*PracticalTask
	byID        map[string]int
	byEmployee  map[string][]int
	auditEvents []AuditEvent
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
		tasks:       make([]*PracticalTask, 0, len(tasks)),
		byID:        make(map[string]int, len(tasks)),
		byEmployee:  make(map[string][]int),
		auditEvents: make([]AuditEvent, 0),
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

// NewEmptyPracticalTaskStore creates a mutable task collection for a new assignment.
func NewEmptyPracticalTaskStore() *PracticalTaskStore {
	return &PracticalTaskStore{
		tasks:       make([]*PracticalTask, 0),
		byID:        make(map[string]int),
		byEmployee:  make(map[string][]int),
		auditEvents: make([]AuditEvent, 0),
	}
}

// ReassignOpenTasks moves only unfinished work when HR changes an employee branch.
func (store *PracticalTaskStore) ReassignOpenTasks(employeeID string, reviewer ReviewActor, actor ReviewActor, now time.Time) int {
	store.mu.Lock()
	defer store.mu.Unlock()
	count := 0
	timestamp := now.UTC().Format(time.RFC3339Nano)
	for _, index := range store.byEmployee[employeeID] {
		task := store.tasks[index]
		if task == nil || !isOpenPracticeStatus(task.Status) || task.AssignedReviewer.ID == reviewer.ID {
			continue
		}
		previousReviewerID := task.AssignedReviewer.ID
		task.AssignedReviewer = reviewer
		task.Version++
		task.AuditTrail = append(task.AuditTrail, map[string]any{
			"type": "practice_reviewer_reassigned", "actorId": actor.ID, "actorRole": actor.Role,
			"previousReviewerId": previousReviewerID, "reviewerId": reviewer.ID,
			"version": task.Version, "at": timestamp,
		})
		count++
	}
	return count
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

// ListPracticalTasks returns task journal rows and counters within the selected
// employee/reviewer context. The status filter changes rows, not header counters.
func (store *PracticalTaskStore) ListPracticalTasks(filter PracticalTaskFilter) ([]json.RawMessage, PracticalTaskSummary, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()

	status := strings.ToLower(strings.TrimSpace(filter.Status))
	if status == "" {
		status = "all"
	}
	if status != "all" && status != "assigned" && status != "in_progress" && status != "awaiting_review" && status != "closed" {
		return nil, PracticalTaskSummary{}, ErrInvalidPracticeStatus
	}
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	employeeID := strings.TrimSpace(filter.EmployeeID)
	reviewerID := strings.TrimSpace(filter.ReviewerID)

	contextTasks := make([]*PracticalTask, 0, len(store.tasks))
	for _, task := range store.tasks {
		if employeeID != "" && task.Employee.ID != employeeID {
			continue
		}
		if reviewerID != "" && task.AssignedReviewer.ID != reviewerID {
			continue
		}
		searchable := strings.ToLower(strings.Join([]string{
			task.ID, task.KitCode, task.Title, task.Employee.ID, task.Employee.DisplayName,
		}, " "))
		if query != "" && !strings.Contains(searchable, query) {
			continue
		}
		contextTasks = append(contextTasks, task)
	}

	summary := PracticalTaskSummary{Total: len(contextTasks)}
	for _, task := range contextTasks {
		switch task.Status {
		case "closed":
			summary.Closed++
		case "awaiting_review":
			summary.AwaitingReview++
		default:
			summary.Open++
		}
	}

	sort.SliceStable(contextTasks, func(left, right int) bool {
		if contextTasks[left].AssignedAt == contextTasks[right].AssignedAt {
			return contextTasks[left].ID > contextTasks[right].ID
		}
		return contextTasks[left].AssignedAt > contextTasks[right].AssignedAt
	})

	items := make([]json.RawMessage, 0, len(contextTasks))
	for _, task := range contextTasks {
		if status != "all" && task.Status != status {
			continue
		}
		payload, err := json.Marshal(task)
		if err != nil {
			return nil, PracticalTaskSummary{}, fmt.Errorf("encode practical task %q: %w", task.ID, err)
		}
		items = append(items, payload)
	}
	return items, summary, nil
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

// AssignTask creates the first attempt and binds it to the master performing the assignment.
func (store *PracticalTaskStore) AssignTask(employee TaskEmployee, input PracticalTaskAssignmentInput, actor ReviewActor, now time.Time) (PracticeOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()

	if actor.ID == "" || actor.Role == "" {
		return PracticeOperationResult{}, practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	if actor.Role != "master" {
		return PracticeOperationResult{}, practiceError("forbidden", "Назначать практическое задание может только наставник.")
	}
	if strings.TrimSpace(employee.ID) == "" {
		return PracticeOperationResult{}, practiceError("not_found", "Сотрудник не найден.")
	}
	for _, index := range store.byEmployee[employee.ID] {
		if isOpenPracticeStatus(store.tasks[index].Status) {
			return PracticeOperationResult{}, practiceError("already_exists", "У сотрудника уже есть незавершённое практическое задание.")
		}
	}
	title := strings.TrimSpace(input.Title)
	kitCode := strings.TrimSpace(input.KitCode)
	criteriaVersion := strings.TrimSpace(input.CriteriaVersion)
	if title == "" || kitCode == "" || criteriaVersion == "" {
		return PracticeOperationResult{}, practiceError("validation_error", "Название, комплект и версия критериев обязательны.")
	}
	dueAt, err := time.Parse(time.RFC3339, input.DueAt)
	if err != nil {
		return PracticeOperationResult{}, practiceError("validation_error", "Срок задания должен быть датой и временем в формате RFC3339.")
	}
	if !dueAt.After(now) {
		return PracticeOperationResult{}, practiceError("validation_error", "Срок задания должен быть позже времени назначения.")
	}
	if len(input.Criteria) == 0 {
		return PracticeOperationResult{}, practiceError("validation_error", "Добавьте хотя бы один критерий проверки.")
	}
	seen := make(map[string]struct{}, len(input.Criteria))
	criteria := make([]PracticeCriterion, 0, len(input.Criteria))
	for _, item := range input.Criteria {
		id := strings.TrimSpace(item.ID)
		label := strings.TrimSpace(item.Label)
		if id == "" || label == "" {
			return PracticeOperationResult{}, practiceError("validation_error", "У каждого критерия должны быть id и название.")
		}
		if _, duplicate := seen[id]; duplicate {
			return PracticeOperationResult{}, practiceError("validation_error", fmt.Sprintf("Критерий %q передан повторно.", id))
		}
		seen[id] = struct{}{}
		criteria = append(criteria, PracticeCriterion{ID: id, Label: label, Required: item.Required, Passed: false})
	}

	id := fmt.Sprintf("PT-%d", now.UnixNano())
	if _, exists := store.byID[id]; exists {
		return PracticeOperationResult{}, practiceError("already_exists", "Не удалось создать уникальный идентификатор задания. Повторите действие.")
	}
	timestamp := now.UTC().Format(time.RFC3339Nano)
	task := &PracticalTask{
		ID: id, RootTaskID: id, Employee: employee, KitCode: kitCode, Title: title,
		AttemptNumber: 1, Status: "assigned", StatusLabel: "Назначено",
		AssignedAt: now.UTC().Format("2006-01-02"), DueAt: dueAt.UTC().Format(time.RFC3339),
		CriteriaVersion: criteriaVersion, Evidence: []PracticeEvidence{}, Criteria: criteria,
		AssignedReviewer: actor, Assessments: []PracticeAssessment{},
		ReviewHistory: []map[string]any{}, CurrentReview: nil, Version: 1,
		AuditTrail: []map[string]any{{
			"type": "practice_task_assigned", "actorId": actor.ID, "at": timestamp,
		}},
	}
	store.appendLocked(task)
	return PracticeOperationResult{
		OperationID: fmt.Sprintf("practice-assignment-%d", now.UnixNano()),
		Status:      "completed", EntityID: id, Version: 1, EmployeeID: employee.ID,
	}, nil
}

// SubmitAttempt accepts one immutable employee submission and moves it to master review.
func (store *PracticalTaskStore) SubmitAttempt(id string, input PracticeSubmissionInput, actor ReviewActor, now time.Time) (PracticeOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()

	index, exists := store.byID[id]
	if !exists {
		return PracticeOperationResult{}, practiceError("not_found", fmt.Sprintf("practical task %q not found", id))
	}
	task := store.tasks[index]
	if actor.ID == "" || actor.Role == "" {
		return PracticeOperationResult{}, practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	if actor.Role != "employee" || actor.ID != task.Employee.ID {
		return PracticeOperationResult{}, practiceError("forbidden", "Отправить попытку может только сотрудник, которому назначено задание.")
	}
	if input.ExpectedVersion != task.Version {
		return PracticeOperationResult{}, practiceError("version_conflict", "Задание было изменено. Обновите данные и повторите действие.")
	}
	if task.Status != "assigned" && task.Status != "in_progress" {
		return PracticeOperationResult{}, practiceError("version_conflict", "Попытка уже отправлена и не может быть изменена.")
	}
	comment := strings.TrimSpace(input.Comment)
	if comment == "" {
		return PracticeOperationResult{}, practiceError("validation_error", "Комментарий к выполненной практике обязателен.")
	}
	if len(input.Evidence) < 1 || len(input.Evidence) > 5 {
		return PracticeOperationResult{}, practiceError("validation_error", "Приложите от 1 до 5 фотографий.")
	}
	for _, evidence := range input.Evidence {
		if evidence.ID == "" || evidence.URL == "" || evidence.Type != "image" || evidence.SizeBytes < 1 {
			return PracticeOperationResult{}, practiceError("validation_error", "Некорректные данные фотографии.")
		}
		switch evidence.MimeType {
		case "image/jpeg", "image/png", "image/webp":
		default:
			return PracticeOperationResult{}, practiceError("validation_error", "Допустимы фотографии JPEG, PNG или WebP.")
		}
	}

	timestamp := now.UTC().Format(time.RFC3339Nano)
	task.Evidence = append([]PracticeEvidence(nil), input.Evidence...)
	task.DraftComment = comment
	task.Status = "awaiting_review"
	task.StatusLabel = "На проверке"
	task.Version++
	task.AuditTrail = append(task.AuditTrail, map[string]any{
		"type": "submission_created", "actorId": actor.ID, "at": timestamp,
		"evidenceCount": len(task.Evidence),
	})
	return PracticeOperationResult{
		OperationID: fmt.Sprintf("practice-submission-%d", now.UnixNano()),
		Status:      "completed", EntityID: task.ID, Version: task.Version,
		EmployeeID: task.Employee.ID, PreviousStatus: "assigned",
	}, nil
}

// SubmitReview creates one immutable final assessment after enforcing the agreed domain rules.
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
	if task.Status != "awaiting_review" {
		return PracticeOperationResult{}, practiceError("version_conflict", "Оценить можно только завершённую попытку со статусом «На проверке».")
	}
	if len(task.Evidence) == 0 {
		return PracticeOperationResult{}, practiceError("version_conflict", "Сотрудник ещё не отправил материалы завершённой попытки.")
	}
	if task.CurrentReview != nil || len(task.Assessments) > 0 {
		return PracticeOperationResult{}, practiceError("version_conflict", "Финальная оценка уже зафиксирована и не может быть изменена.")
	}
	if input.Score < 0 || input.Score > 10 {
		return PracticeOperationResult{}, practiceError("validation_error", "Оценка должна быть целым числом от 0 до 10.")
	}
	switch input.Decision {
	case PracticeDecisionAccepted, PracticeDecisionAcceptedWithComments, PracticeDecisionNotAccepted:
	default:
		return PracticeOperationResult{}, practiceError("validation_error", "Решение должно быть accepted, accepted_with_comments или not_accepted.")
	}

	criteria, err := validateCriteria(task.Criteria, input.Criteria)
	if err != nil {
		return PracticeOperationResult{}, err
	}
	if input.Decision == PracticeDecisionAccepted {
		for _, criterion := range criteria {
			if criterion.Required && !criterion.Passed {
				return PracticeOperationResult{}, practiceError("validation_error", "Для решения «Принято» отметьте все обязательные критерии.")
			}
		}
	}
	comment := strings.TrimSpace(input.Comment)
	if (input.Decision == PracticeDecisionAcceptedWithComments || input.Decision == PracticeDecisionNotAccepted) && comment == "" {
		return PracticeOperationResult{}, practiceError("validation_error", "Для выбранного решения обязателен комментарий.")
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
		Version:      task.Version + 1,
	}
	task.Assessments = append(task.Assessments, assessment)

	task.Criteria = criteria
	task.CurrentReview = &assessment
	task.Status = "closed"
	task.StatusLabel = "Закрыто"
	task.Version++
	task.AuditTrail = append(task.AuditTrail, map[string]any{
		"type": "review_created", "actorId": actor.ID, "actorRole": actor.Role,
		"decision": input.Decision, "score": input.Score, "version": task.Version, "at": timestamp,
	})

	return PracticeOperationResult{
		OperationID:       fmt.Sprintf("practice-review-%d", now.UnixNano()),
		Status:            "completed",
		EntityID:          task.ID,
		Version:           task.Version,
		EffectiveScore:    input.Score,
		EffectiveDecision: input.Decision,
		EmployeeID:        task.Employee.ID,
		PreviousStatus:    previousStatus,
		TaskTitle:         task.Title,
		AssessmentID:      assessment.ID,
		ReviewerID:        actor.ID,
		ReviewedAt:        timestamp,
		Comment:           comment,
	}, nil
}

// CancelConfirmation is retained for API compatibility but final reviews are immutable.
func (store *PracticalTaskStore) CancelConfirmation(id string, input ConfirmationCancellationInput, actor ReviewActor, now time.Time) (PracticeOperationResult, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	index, exists := store.byID[id]
	if !exists {
		return PracticeOperationResult{}, practiceError("not_found", fmt.Sprintf("practical task %q not found", id))
	}
	task := store.tasks[index]
	if err := validateReviewActor(task, actor); err != nil {
		return PracticeOperationResult{}, err
	}
	return PracticeOperationResult{}, practiceError("forbidden", "Финальный результат практики неизменяем. Изменение возможно только будущим комиссионным процессом.")
}

func validateReviewActor(task *PracticalTask, actor ReviewActor) error {
	if actor.ID == "" || actor.Role == "" {
		return practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	if actor.ID != task.AssignedReviewer.ID {
		return practiceError("forbidden", fmt.Sprintf("Практику может оценить только назначенный проверяющий %s.", task.AssignedReviewer.DisplayName))
	}
	if task.AssignedReviewer.Role != "" && actor.Role != task.AssignedReviewer.Role {
		return practiceError("forbidden", "Роль пользователя не совпадает с ролью назначенного проверяющего.")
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

func isOpenPracticeStatus(status string) bool {
	return status != "closed"
}
