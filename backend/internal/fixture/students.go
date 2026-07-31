package fixture

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Program stages for a pre-hire student, per the project glossary: theory,
// then a 4-7 day practicum, then a hire/reject decision.
const (
	StudentStageTheory    = "theory"
	StudentStagePracticum = "practicum"
	StudentStageDecision  = "decision"
)

const (
	StudentStatusInProgress = "in_progress"
	StudentStatusHired      = "hired"
	StudentStatusRejected   = "rejected"
	StudentStatusWithdrawn  = "withdrawn"
)

const (
	StudentRecommendationHire   = "recommend_hire"
	StudentRecommendationReject = "recommend_reject"
)

const (
	StudentTaskStatusAssigned  = "assigned"
	StudentTaskStatusSubmitted = "submitted"
	StudentTaskStatusReviewed  = "reviewed"
)

const (
	StudentTaskResultPassed      = "passed"
	StudentTaskResultNeedsRework = "needs_rework"
	StudentTaskResultFailed      = "failed"
)

const maxStudentTaskAttempts = 3

var studentIDPattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]{2,31}$`)
var studentEmailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

var allowedStudentStages = map[string]bool{
	StudentStageTheory: true, StudentStagePracticum: true, StudentStageDecision: true,
}

var allowedStudentStatuses = map[string]bool{
	StudentStatusInProgress: true, StudentStatusHired: true, StudentStatusRejected: true, StudentStatusWithdrawn: true,
}

var allowedStudentTaskResults = map[string]bool{
	StudentTaskResultPassed: true, StudentTaskResultNeedsRework: true, StudentTaskResultFailed: true,
}

// StudentAccount is a candidate enrolled in the pre-hire theory and practicum
// program; a product status distinct from Employee, per glossary "Студент".
type StudentAccount struct {
	ID                    string `json:"id"`
	FullName              string `json:"fullName"`
	Email                 string `json:"email"`
	Phone                 string `json:"phone,omitempty"`
	CuratorID             string `json:"curatorId"`
	CuratorName           string `json:"curatorName"`
	Stage                 string `json:"stage"`
	Status                string `json:"status"`
	Notes                 string `json:"notes,omitempty"`
	CuratorRecommendation string `json:"curatorRecommendation,omitempty"`
	RecommendationComment string `json:"recommendationComment,omitempty"`
	RecommendedBy         string `json:"recommendedBy,omitempty"`
	RecommendedAt         string `json:"recommendedAt,omitempty"`
	EnrolledAt            string `json:"enrolledAt"`
	Version               int    `json:"version"`
	CreatedAt             string `json:"createdAt"`
	UpdatedAt             string `json:"updatedAt"`
}

// StudentTask is a curator-assigned practicum task, distinct from a
// production PracticalTask which a planner assigns to an employee.
type StudentTask struct {
	ID                  string `json:"id"`
	StudentID           string `json:"studentId"`
	CuratorID           string `json:"curatorId"`
	Title               string `json:"title"`
	SkillTag            string `json:"skillTag,omitempty"`
	DueAt               string `json:"dueAt,omitempty"`
	Status              string `json:"status"`
	Attempt             int    `json:"attempt"`
	EvidenceComment     string `json:"evidenceComment,omitempty"`
	EvidenceSubmittedAt string `json:"evidenceSubmittedAt,omitempty"`
	ReviewResult        string `json:"reviewResult,omitempty"`
	ReviewComment       string `json:"reviewComment,omitempty"`
	ReviewedBy          string `json:"reviewedBy,omitempty"`
	ReviewedAt          string `json:"reviewedAt,omitempty"`
	Version             int    `json:"version"`
	CreatedAt           string `json:"createdAt"`
	UpdatedAt           string `json:"updatedAt"`
}

type StudentFilter struct {
	Query     string
	Status    string
	Stage     string
	CuratorID string
}

type StudentCreateInput struct {
	ID          string `json:"id"`
	FullName    string `json:"fullName"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	CuratorID   string `json:"curatorId"`
	CuratorName string `json:"curatorName"`
}

type StudentUpdateInput struct {
	Stage                 string `json:"stage"`
	Status                string `json:"status"`
	CuratorID             string `json:"curatorId"`
	CuratorName           string `json:"curatorName"`
	Notes                 string `json:"notes"`
	Reason                string `json:"reason"`
	CuratorRecommendation string `json:"curatorRecommendation"`
	RecommendationComment string `json:"recommendationComment"`
	ExpectedVersion       int    `json:"expectedVersion"`
}

type StudentTaskCreateInput struct {
	Title    string `json:"title"`
	SkillTag string `json:"skillTag"`
	DueAt    string `json:"dueAt"`
}

type StudentTaskSubmissionInput struct {
	Comment         string `json:"comment"`
	ExpectedVersion int    `json:"expectedVersion"`
}

type StudentTaskReviewInput struct {
	Result          string `json:"result"`
	Comment         string `json:"comment"`
	ExpectedVersion int    `json:"expectedVersion"`
}

type StudentOperationResult struct {
	OperationID string `json:"operationId"`
	Status      string `json:"status"`
	EntityID    string `json:"entityId"`
	Version     int    `json:"version"`
}

type StudentTaskOperationResult struct {
	OperationID string `json:"operationId"`
	Status      string `json:"status"`
	EntityID    string `json:"entityId"`
	Version     int    `json:"version"`
}

// StudentStore is a concurrency-safe in-memory store for the pre-hire program.
type StudentStore struct {
	mu       sync.RWMutex
	students map[string]StudentAccount
	tasks    map[string]StudentTask
	taskSeq  int
	audit    AuditRecorder
}

func NewStudentStore(audit AuditRecorder) *StudentStore {
	students, tasks, seq := defaultStudentSeed()
	return &StudentStore{students: students, tasks: tasks, taskSeq: seq, audit: audit}
}

func defaultStudentSeed() (map[string]StudentAccount, map[string]StudentTask, int) {
	timestamp := time.Date(2026, 7, 28, 0, 0, 0, 0, time.UTC).Format(time.RFC3339Nano)
	curatorID, curatorName := "EMP-036", "Козлов Денис Васильевич"
	students := map[string]StudentAccount{
		"STUDENT-01": {
			ID: "STUDENT-01", FullName: "Дмитрий Волков", Email: "student@wrapper.local",
			CuratorID: curatorID, CuratorName: curatorName, Stage: StudentStageTheory,
			Status: StudentStatusInProgress, EnrolledAt: timestamp, Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp,
		},
		"STUDENT-02": {
			ID: "STUDENT-02", FullName: "Анна Кузнецова", Email: "student2@wrapper.local",
			CuratorID: curatorID, CuratorName: curatorName, Stage: StudentStageTheory,
			Status: StudentStatusInProgress, EnrolledAt: timestamp, Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp,
		},
		"STUDENT-03": {
			ID: "STUDENT-03", FullName: "Игорь Соловьёв", Email: "student3@wrapper.local",
			CuratorID: curatorID, CuratorName: curatorName, Stage: StudentStagePracticum,
			Status: StudentStatusInProgress, EnrolledAt: timestamp, Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp,
		},
	}
	tasks := map[string]StudentTask{
		"STUDENT-TASK-1": {
			ID: "STUDENT-TASK-1", StudentID: "STUDENT-01", CuratorID: curatorID,
			Title: "Повторить технику безопасности перед практикумом", SkillTag: "safety",
			Status: StudentTaskStatusAssigned, Attempt: 1, Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp,
		},
		"STUDENT-TASK-2": {
			ID: "STUDENT-TASK-2", StudentID: "STUDENT-02", CuratorID: curatorID,
			Title: "Изучить материалы по теории плёнок", SkillTag: "theory",
			Status: StudentTaskStatusAssigned, Attempt: 1, Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp,
		},
		"STUDENT-TASK-3": {
			ID: "STUDENT-TASK-3", StudentID: "STUDENT-03", CuratorID: curatorID,
			Title: "Отработать прямой рез на учебном стенде", SkillTag: "cutting",
			Status: StudentTaskStatusSubmitted, Attempt: 1,
			EvidenceComment: "Отработал 20 резов, границу с ЛКП не задевал.", EvidenceSubmittedAt: timestamp,
			Version: 2, CreatedAt: timestamp, UpdatedAt: timestamp,
		},
	}
	return students, tasks, 3
}

func (store *StudentStore) ListStudents(filter StudentFilter) ([]StudentAccount, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	status := strings.TrimSpace(filter.Status)
	stage := strings.TrimSpace(filter.Stage)
	curatorID := strings.TrimSpace(filter.CuratorID)
	items := make([]StudentAccount, 0, len(store.students))
	for _, item := range store.students {
		if status != "" && item.Status != status {
			continue
		}
		if stage != "" && item.Stage != stage {
			continue
		}
		if curatorID != "" && item.CuratorID != curatorID {
			continue
		}
		if query != "" {
			haystack := strings.ToLower(strings.Join([]string{item.ID, item.FullName, item.Email, item.CuratorName}, " "))
			if !strings.Contains(haystack, query) {
				continue
			}
		}
		items = append(items, item)
	}
	sortStudents(items)
	return items, nil
}

func sortStudents(items []StudentAccount) {
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if items[i].EnrolledAt > items[j].EnrolledAt {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
}

func (store *StudentStore) GetStudent(id string) (StudentAccount, bool, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	item, ok := store.students[id]
	return item, ok, nil
}

func (store *StudentStore) ListStudentTasks(studentID string) ([]StudentTask, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	items := make([]StudentTask, 0)
	for _, task := range store.tasks {
		if task.StudentID == studentID {
			items = append(items, task)
		}
	}
	sortStudentTasks(items)
	return items, nil
}

func sortStudentTasks(items []StudentTask) {
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if items[i].CreatedAt > items[j].CreatedAt {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
}

func (store *StudentStore) GetStudentTask(id string) (StudentTask, bool, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	item, ok := store.tasks[id]
	return item, ok, nil
}

func (store *StudentStore) CreateStudent(input StudentCreateInput, actor ReviewActor, now time.Time) (StudentOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if actor.ID == "" || actor.Role == "" {
		return StudentOperationResult{}, practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	if !CanActAsHR(actor.Role) && actor.Role != RoleApprover {
		return StudentOperationResult{}, practiceError("forbidden", "Зачислять студентов может только HR, администратор или апрувер доступа.")
	}
	id := strings.TrimSpace(input.ID)
	email := strings.ToLower(strings.TrimSpace(input.Email))
	fullName := strings.TrimSpace(input.FullName)
	curatorID := strings.TrimSpace(input.CuratorID)
	curatorName := strings.TrimSpace(input.CuratorName)
	if !studentIDPattern.MatchString(id) {
		return StudentOperationResult{}, practiceError("validation_error", "ID студента должен содержать 3–32 заглавных латинских символа, цифры, дефис или подчёркивание.")
	}
	if !studentEmailPattern.MatchString(email) {
		return StudentOperationResult{}, practiceError("validation_error", "Укажите корректный email студента.")
	}
	if fullName == "" || utf8.RuneCountInString(fullName) > 120 {
		return StudentOperationResult{}, practiceError("validation_error", "ФИО студента обязательно и не должно превышать 120 символов.")
	}
	if curatorID == "" || curatorName == "" {
		return StudentOperationResult{}, practiceError("validation_error", "Куратор обязателен при зачислении студента.")
	}
	if _, exists := store.students[id]; exists {
		return StudentOperationResult{}, practiceError("already_exists", fmt.Sprintf("student %q already exists", id))
	}
	for _, current := range store.students {
		if strings.EqualFold(current.Email, email) {
			return StudentOperationResult{}, practiceError("already_exists", "Email уже используется другим студентом.")
		}
	}
	timestamp := now.UTC().Format(time.RFC3339Nano)
	item := StudentAccount{
		ID: id, FullName: fullName, Email: email, Phone: strings.TrimSpace(input.Phone),
		CuratorID: curatorID, CuratorName: curatorName, Stage: StudentStageTheory, Status: StudentStatusInProgress,
		EnrolledAt: timestamp, Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp,
	}
	store.students[id] = item
	result := StudentOperationResult{OperationID: fmt.Sprintf("student-create-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: 1}
	store.appendAudit(result.OperationID, "student_enrolled", "student", id, actor, nil, item, "", now)
	return result, nil
}

func (store *StudentStore) UpdateStudent(id string, input StudentUpdateInput, actor ReviewActor, now time.Time) (StudentOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if actor.ID == "" || actor.Role == "" {
		return StudentOperationResult{}, practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	item, exists := store.students[id]
	if !exists {
		return StudentOperationResult{}, practiceError("not_found", "Студент не найден.")
	}
	if input.ExpectedVersion != item.Version {
		return StudentOperationResult{}, practiceError("version_conflict", "Карточка студента уже изменена. Обновите данные и повторите действие.")
	}
	statusChanges := strings.TrimSpace(input.Status) != "" && strings.TrimSpace(input.Status) != item.Status
	recommendationChanges := strings.TrimSpace(input.CuratorRecommendation) != ""
	if item.Status != StudentStatusInProgress {
		return StudentOperationResult{}, practiceError("validation_error", "Завершённая программа доступна только для просмотра.")
	}
	if statusChanges {
		// Only HR/admin may decide the employment outcome of the program.
		if !CanActAsHR(actor.Role) {
			return StudentOperationResult{}, practiceError("forbidden", "Решение о найме, отказе или отчислении студента принимает только HR.")
		}
		if item.Stage != StudentStageDecision {
			return StudentOperationResult{}, practiceError("validation_error", "Итоговое решение принимается только на этапе decision.")
		}
	} else if !CanActAsCurator(actor.Role) {
		return StudentOperationResult{}, practiceError("forbidden", "Вести карточку студента может куратор, HR или администратор.")
	}
	before := item
	if stage := strings.TrimSpace(input.Stage); stage != "" {
		if !allowedStudentStages[stage] {
			return StudentOperationResult{}, practiceError("validation_error", "Этап программы должен быть theory, practicum или decision.")
		}
		item.Stage = stage
	}
	if status := strings.TrimSpace(input.Status); status != "" {
		if !allowedStudentStatuses[status] {
			return StudentOperationResult{}, practiceError("validation_error", "Статус студента должен быть in_progress, hired, rejected или withdrawn.")
		}
		item.Status = status
	}
	if curatorID := strings.TrimSpace(input.CuratorID); curatorID != "" {
		if !CanActAsHR(actor.Role) {
			return StudentOperationResult{}, practiceError("forbidden", "Переназначать куратора может только HR или администратор.")
		}
		item.CuratorID = curatorID
		item.CuratorName = strings.TrimSpace(input.CuratorName)
	}
	if notes := strings.TrimSpace(input.Notes); notes != "" {
		if utf8.RuneCountInString(notes) > 2000 {
			return StudentOperationResult{}, practiceError("validation_error", "Заметки не должны превышать 2000 символов.")
		}
		item.Notes = notes
	}
	if recommendationChanges {
		recommendation := strings.TrimSpace(input.CuratorRecommendation)
		if recommendation != StudentRecommendationHire && recommendation != StudentRecommendationReject {
			return StudentOperationResult{}, practiceError("validation_error", "Рекомендация куратора должна быть recommend_hire или recommend_reject.")
		}
		if item.Stage != StudentStageDecision {
			return StudentOperationResult{}, practiceError("validation_error", "Рекомендация доступна только на этапе decision.")
		}
		if actor.Role == RoleCurator && actor.ID != item.CuratorID {
			return StudentOperationResult{}, practiceError("forbidden", "Рекомендацию может дать только назначенный куратор.")
		}
		item.CuratorRecommendation = recommendation
		item.RecommendationComment = strings.TrimSpace(input.RecommendationComment)
		item.RecommendedBy = actor.ID
		item.RecommendedAt = now.UTC().Format(time.RFC3339Nano)
	}
	item.Version++
	item.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	store.students[id] = item
	action := "student_updated"
	if before.Status != item.Status {
		switch item.Status {
		case StudentStatusHired:
			action = "student_hired"
		case StudentStatusRejected:
			action = "student_rejected"
		case StudentStatusWithdrawn:
			action = "student_withdrawn"
		}
	} else if before.CuratorRecommendation != item.CuratorRecommendation {
		action = "student_employment_recommended"
	} else if before.Stage != item.Stage {
		action = "student_stage_advanced"
	}
	result := StudentOperationResult{OperationID: fmt.Sprintf("student-update-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: item.Version}
	store.appendAudit(result.OperationID, action, "student", id, actor, before, item, input.Reason, now)
	return result, nil
}

func (store *StudentStore) CreateStudentTask(studentID string, input StudentTaskCreateInput, actor ReviewActor, now time.Time) (StudentTaskOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if actor.ID == "" || actor.Role == "" {
		return StudentTaskOperationResult{}, practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	if !CanActAsCurator(actor.Role) {
		return StudentTaskOperationResult{}, practiceError("forbidden", "Назначать учебное задание студенту может только куратор.")
	}
	student, exists := store.students[studentID]
	if !exists {
		return StudentTaskOperationResult{}, practiceError("not_found", "Студент не найден.")
	}
	if student.Status != StudentStatusInProgress {
		return StudentTaskOperationResult{}, practiceError("validation_error", "После завершения программы нельзя назначать новые задания.")
	}
	title := strings.TrimSpace(input.Title)
	if title == "" || utf8.RuneCountInString(title) > 200 {
		return StudentTaskOperationResult{}, practiceError("validation_error", "Название задания обязательно и не должно превышать 200 символов.")
	}
	if due := strings.TrimSpace(input.DueAt); due != "" {
		if _, err := time.Parse("2006-01-02", due); err != nil {
			return StudentTaskOperationResult{}, practiceError("validation_error", "Срок должен быть в формате YYYY-MM-DD.")
		}
	}
	store.taskSeq++
	id := fmt.Sprintf("STUDENT-TASK-%d", store.taskSeq)
	timestamp := now.UTC().Format(time.RFC3339Nano)
	task := StudentTask{
		ID: id, StudentID: studentID, CuratorID: student.CuratorID, Title: title,
		SkillTag: strings.TrimSpace(input.SkillTag), DueAt: strings.TrimSpace(input.DueAt),
		Status: StudentTaskStatusAssigned, Attempt: 1, Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp,
	}
	store.tasks[id] = task
	result := StudentTaskOperationResult{OperationID: fmt.Sprintf("student-task-create-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: 1}
	store.appendAudit(result.OperationID, "student_task_assigned", "student_task", id, actor, nil, task, "", now)
	return result, nil
}

func (store *StudentStore) SubmitStudentTask(id string, input StudentTaskSubmissionInput, actor ReviewActor, now time.Time) (StudentTaskOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if actor.ID == "" || actor.Role == "" {
		return StudentTaskOperationResult{}, practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	task, exists := store.tasks[id]
	if !exists {
		return StudentTaskOperationResult{}, practiceError("not_found", "Задание не найдено.")
	}
	if student := store.students[task.StudentID]; student.Status != StudentStatusInProgress {
		return StudentTaskOperationResult{}, practiceError("validation_error", "После завершения программы задания доступны только для просмотра.")
	}
	if actor.Role != RoleStudent || actor.ID != task.StudentID {
		return StudentTaskOperationResult{}, practiceError("forbidden", "Отправить доказательство выполнения может только сам студент.")
	}
	if input.ExpectedVersion != task.Version {
		return StudentTaskOperationResult{}, practiceError("version_conflict", "Задание уже изменено. Обновите данные и повторите действие.")
	}
	if task.Status == StudentTaskStatusSubmitted {
		return StudentTaskOperationResult{}, practiceError("validation_error", "Задание уже отправлено на проверку.")
	}
	comment := strings.TrimSpace(input.Comment)
	if comment == "" {
		return StudentTaskOperationResult{}, practiceError("validation_error", "Опишите, что было сделано, перед отправкой на проверку.")
	}
	before := task
	task.EvidenceComment = comment
	task.EvidenceSubmittedAt = now.UTC().Format(time.RFC3339Nano)
	task.Status = StudentTaskStatusSubmitted
	task.Version++
	task.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	store.tasks[id] = task
	result := StudentTaskOperationResult{OperationID: fmt.Sprintf("student-task-submit-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: task.Version}
	store.appendAudit(result.OperationID, "student_task_submitted", "student_task", id, actor, before, task, "", now)
	return result, nil
}

func (store *StudentStore) ReviewStudentTask(id string, input StudentTaskReviewInput, actor ReviewActor, now time.Time) (StudentTaskOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if actor.ID == "" || actor.Role == "" {
		return StudentTaskOperationResult{}, practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	if !CanActAsCurator(actor.Role) {
		return StudentTaskOperationResult{}, practiceError("forbidden", "Проверять учебное задание может только куратор.")
	}
	task, exists := store.tasks[id]
	if !exists {
		return StudentTaskOperationResult{}, practiceError("not_found", "Задание не найдено.")
	}
	if student := store.students[task.StudentID]; student.Status != StudentStatusInProgress {
		return StudentTaskOperationResult{}, practiceError("validation_error", "После завершения программы задания доступны только для просмотра.")
	}
	if input.ExpectedVersion != task.Version {
		return StudentTaskOperationResult{}, practiceError("version_conflict", "Задание уже изменено. Обновите данные и повторите действие.")
	}
	if task.Status != StudentTaskStatusSubmitted {
		return StudentTaskOperationResult{}, practiceError("validation_error", "Проверить можно только задание, отправленное студентом.")
	}
	result := strings.TrimSpace(input.Result)
	if !allowedStudentTaskResults[result] {
		return StudentTaskOperationResult{}, practiceError("validation_error", "Результат проверки должен быть passed, needs_rework или failed.")
	}
	before := task
	task.ReviewResult = result
	task.ReviewComment = strings.TrimSpace(input.Comment)
	task.ReviewedBy = actor.ID
	task.ReviewedAt = now.UTC().Format(time.RFC3339Nano)
	if result == StudentTaskResultNeedsRework && task.Attempt < maxStudentTaskAttempts {
		// Reopen for another attempt instead of a hard stop, matching the
		// "up to three attempts" cycle noted in HR's practicum process.
		task.Status = StudentTaskStatusAssigned
		task.Attempt++
		task.EvidenceComment = ""
		task.EvidenceSubmittedAt = ""
	} else {
		task.Status = StudentTaskStatusReviewed
	}
	task.Version++
	task.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	store.tasks[id] = task
	opResult := StudentTaskOperationResult{OperationID: fmt.Sprintf("student-task-review-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: task.Version}
	store.appendAudit(opResult.OperationID, "student_task_reviewed", "student_task", id, actor, before, task, "", now)
	return opResult, nil
}

func (store *StudentStore) appendAudit(operationID, action, entityType, entityID string, actor ReviewActor, before, after any, reason string, now time.Time) {
	if store.audit == nil {
		return
	}
	store.audit.AppendAuditEvent(AuditEvent{
		EventID: operationID + "-" + entityType, OperationID: operationID,
		EntityType: entityType, EntityID: entityID, Action: action,
		Actor:      AuditActor{ID: actor.ID, Role: actor.Role, DisplayName: actor.DisplayName},
		Metadata:   map[string]any{"reason": strings.TrimSpace(reason), "before": before, "after": after},
		OccurredAt: now.UTC().Format(time.RFC3339Nano),
	})
}
