package fixture

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	LearningTestDraft     = "draft"
	LearningTestPublished = "published"
	LearningTestArchived  = "archived"
	LearningTestPassed    = "passed"
	LearningTestFailed    = "failed"
)

var learningTestIDPattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]{2,79}$`)

type LearningTestOption struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type LearningTestQuestion struct {
	ID              string               `json:"id"`
	Text            string               `json:"text"`
	Position        int                  `json:"position"`
	Options         []LearningTestOption `json:"options"`
	CorrectOptionID string               `json:"correctOptionId,omitempty"`
}

type LearningTest struct {
	ID              string                 `json:"id"`
	CourseID        string                 `json:"courseId"`
	Title           string                 `json:"title"`
	Description     string                 `json:"description"`
	PassPercent     int                    `json:"passPercent"`
	MaximumAttempts int                    `json:"maximumAttempts"`
	Status          string                 `json:"status"`
	Questions       []LearningTestQuestion `json:"questions"`
	Version         int                    `json:"version"`
	CreatedAt       string                 `json:"createdAt"`
	UpdatedAt       string                 `json:"updatedAt"`
}

type LearningTestCreateInput struct {
	ID              string                 `json:"id"`
	CourseID        string                 `json:"courseId"`
	Title           string                 `json:"title"`
	Description     string                 `json:"description"`
	PassPercent     int                    `json:"passPercent"`
	MaximumAttempts int                    `json:"maximumAttempts"`
	Status          string                 `json:"status"`
	Questions       []LearningTestQuestion `json:"questions"`
	Reason          string                 `json:"reason"`
}

type LearningTestUpdateInput struct {
	Title           string                 `json:"title"`
	Description     string                 `json:"description"`
	PassPercent     int                    `json:"passPercent"`
	MaximumAttempts int                    `json:"maximumAttempts"`
	Status          string                 `json:"status"`
	Questions       []LearningTestQuestion `json:"questions"`
	Reason          string                 `json:"reason"`
	ExpectedVersion int                    `json:"expectedVersion"`
}

type LearningTestAnswerInput struct {
	QuestionID string `json:"questionId"`
	OptionID   string `json:"optionId"`
}

type LearningTestAttemptInput struct {
	TestID      string                    `json:"testId"`
	TestVersion int                       `json:"testVersion"`
	Answers     []LearningTestAnswerInput `json:"answers"`
}

type LearningTestAttempt struct {
	ID             string `json:"id"`
	TestID         string `json:"testId"`
	CourseID       string `json:"courseId"`
	EmployeeID     string `json:"employeeId"`
	AttemptNumber  int    `json:"attemptNumber"`
	Status         string `json:"status"`
	ScorePercent   int    `json:"scorePercent"`
	CorrectAnswers int    `json:"correctAnswers"`
	TotalQuestions int    `json:"totalQuestions"`
	TestVersion    int    `json:"testVersion"`
	SubmittedAt    string `json:"submittedAt"`
}

type LearningTestOperationResult struct {
	OperationID string `json:"operationId"`
	Status      string `json:"status"`
	EntityID    string `json:"entityId"`
	Version     int    `json:"version"`
}

type LearningTestAttemptResult struct {
	OperationID       string                   `json:"operationId"`
	Status            string                   `json:"status"`
	EntityID          string                   `json:"entityId"`
	Version           int                      `json:"version"`
	Attempt           LearningTestAttempt      `json:"attempt"`
	AttemptsRemaining int                      `json:"attemptsRemaining"`
	Progress          EmployeeLearningProgress `json:"progress"`
}

type LearningTestStore struct {
	mu        sync.RWMutex
	tests     map[string]LearningTest
	attempts  map[string][]LearningTestAttempt
	employees *EmployeeStore
	audit     *PracticalTaskStore
}

func NewLearningTestStore(employees *EmployeeStore, audit *PracticalTaskStore) *LearningTestStore {
	return NewLearningTestStoreWithItems(DefaultLearningTests(), employees, audit)
}

func NewLearningTestStoreWithItems(items []LearningTest, employees *EmployeeStore, audit *PracticalTaskStore) *LearningTestStore {
	tests := make(map[string]LearningTest, len(items))
	for _, item := range items {
		tests[item.ID] = item
	}
	return &LearningTestStore{
		tests: tests, attempts: make(map[string][]LearningTestAttempt),
		employees: employees, audit: audit,
	}
}

func (store *LearningTestStore) ListLearningTests(courseID string) ([]LearningTest, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	items := make([]LearningTest, 0, len(store.tests))
	for _, item := range store.tests {
		if courseID == "" || item.CourseID == courseID {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].CourseID == items[j].CourseID {
			return items[i].ID < items[j].ID
		}
		return items[i].CourseID < items[j].CourseID
	})
	return items, nil
}

func (store *LearningTestStore) GetLearningTest(id string) (LearningTest, bool, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	item, ok := store.tests[id]
	return item, ok, nil
}

func (store *LearningTestStore) CreateLearningTest(input LearningTestCreateInput, actor ReviewActor, now time.Time) (LearningTestOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateLearningTestActor(actor); err != nil {
		return LearningTestOperationResult{}, err
	}
	if err := validateLearningTestReason(input.Reason); err != nil {
		return LearningTestOperationResult{}, err
	}
	id := strings.ToUpper(strings.TrimSpace(input.ID))
	if !learningTestIDPattern.MatchString(id) {
		return LearningTestOperationResult{}, practiceError("validation_error", "ID теста должен содержать 3–80 латинских букв, цифр, дефисов или подчёркиваний.")
	}
	if _, exists := store.tests[id]; exists {
		return LearningTestOperationResult{}, practiceError("conflict", "Тест с таким ID уже существует.")
	}
	courses, _ := DefaultLearningCatalog()
	courseExists := false
	for _, course := range courses {
		if course.ID == strings.TrimSpace(input.CourseID) {
			courseExists = true
			break
		}
	}
	if !courseExists {
		return LearningTestOperationResult{}, practiceError("validation_error", "Выберите существующий курс.")
	}
	item := LearningTest{
		ID: id, CourseID: strings.TrimSpace(input.CourseID), Title: strings.TrimSpace(input.Title),
		Description: strings.TrimSpace(input.Description), PassPercent: input.PassPercent,
		MaximumAttempts: input.MaximumAttempts, Status: strings.TrimSpace(input.Status),
		Questions: normalizeLearningTestQuestions(input.Questions), Version: 1,
		CreatedAt: now.UTC().Format(time.RFC3339Nano), UpdatedAt: now.UTC().Format(time.RFC3339Nano),
	}
	if err := ValidateLearningTest(item); err != nil {
		return LearningTestOperationResult{}, err
	}
	store.tests[id] = item
	result := LearningTestOperationResult{
		OperationID: fmt.Sprintf("learning-test-create-%d", now.UnixNano()),
		Status:      "completed", EntityID: id, Version: item.Version,
	}
	store.appendLearningTestAudit(result, "learning_test_created", actor, nil, item, input.Reason, now)
	return result, nil
}

func (store *LearningTestStore) UpdateLearningTest(id string, input LearningTestUpdateInput, actor ReviewActor, now time.Time) (LearningTestOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateLearningTestActor(actor); err != nil {
		return LearningTestOperationResult{}, err
	}
	if err := validateLearningTestReason(input.Reason); err != nil {
		return LearningTestOperationResult{}, err
	}
	before, ok := store.tests[id]
	if !ok {
		return LearningTestOperationResult{}, practiceError("not_found", "Тест не найден.")
	}
	if input.ExpectedVersion != before.Version {
		return LearningTestOperationResult{}, practiceError("version_conflict", "Тест уже изменён. Обновите данные.")
	}
	after := before
	after.Title = strings.TrimSpace(input.Title)
	after.Description = strings.TrimSpace(input.Description)
	after.PassPercent = input.PassPercent
	after.MaximumAttempts = input.MaximumAttempts
	after.Status = strings.TrimSpace(input.Status)
	after.Questions = normalizeLearningTestQuestions(input.Questions)
	after.Version++
	after.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	if err := ValidateLearningTest(after); err != nil {
		return LearningTestOperationResult{}, err
	}
	store.tests[id] = after
	result := LearningTestOperationResult{
		OperationID: fmt.Sprintf("learning-test-update-%d", now.UnixNano()),
		Status:      "completed", EntityID: id, Version: after.Version,
	}
	store.appendLearningTestAudit(result, "learning_test_updated", actor, before, after, input.Reason, now)
	return result, nil
}

func (store *LearningTestStore) ListLearningTestAttempts(employeeID, testID string) ([]LearningTestAttempt, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	source := store.attempts[employeeID]
	items := make([]LearningTestAttempt, 0, len(source))
	for _, item := range source {
		if testID == "" || item.TestID == testID {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].SubmittedAt == items[j].SubmittedAt {
			return items[i].ID > items[j].ID
		}
		return items[i].SubmittedAt > items[j].SubmittedAt
	})
	return items, nil
}

func (store *LearningTestStore) SubmitLearningTestAttempt(employeeID string, input LearningTestAttemptInput, actor ReviewActor, now time.Time) (LearningTestAttemptResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if actor.ID == "" {
		return LearningTestAttemptResult{}, practiceError("unauthorized", "Для прохождения теста требуется авторизация.")
	}
	if actor.Role != "employee" || actor.ID != employeeID {
		return LearningTestAttemptResult{}, practiceError("forbidden", "Проходить тест может только сам сотрудник.")
	}
	if store.employees == nil {
		return LearningTestAttemptResult{}, fmt.Errorf("employee learning store is not configured")
	}
	test, ok := store.tests[strings.TrimSpace(input.TestID)]
	if !ok {
		return LearningTestAttemptResult{}, practiceError("not_found", "Тест не найден.")
	}
	if test.Status != LearningTestPublished {
		return LearningTestAttemptResult{}, practiceError("conflict", "Тест ещё не опубликован.")
	}
	if input.TestVersion != test.Version {
		return LearningTestAttemptResult{}, practiceError("version_conflict", "Тест был изменён. Обновите страницу и начните попытку заново.")
	}
	progress, exists, err := store.employees.EmployeeLearningProgress(employeeID)
	if err != nil {
		return LearningTestAttemptResult{}, err
	}
	if !exists {
		return LearningTestAttemptResult{}, practiceError("not_found", "Сотрудник не найден.")
	}
	baseline, err := learningTestAttemptCount(progress, test)
	if err != nil {
		return LearningTestAttemptResult{}, err
	}
	if baseline >= test.MaximumAttempts {
		return LearningTestAttemptResult{}, practiceError("conflict", "Доступные попытки теста исчерпаны.")
	}
	score, correct, err := ScoreLearningTestAttempt(test, input.Answers)
	if err != nil {
		return LearningTestAttemptResult{}, err
	}
	status := LearningTestFailed
	if score >= test.PassPercent {
		status = LearningTestPassed
	}
	attempt := LearningTestAttempt{
		ID:     fmt.Sprintf("learning-attempt-%s-%d-%d", employeeID, baseline+1, now.UnixNano()),
		TestID: test.ID, CourseID: test.CourseID, EmployeeID: employeeID,
		AttemptNumber: baseline + 1, Status: status, ScorePercent: score,
		CorrectAnswers: correct, TotalQuestions: len(test.Questions), TestVersion: test.Version,
		SubmittedAt: now.UTC().Format(time.RFC3339Nano),
	}
	updatedProgress, err := store.employees.ApplyLearningTestAttempt(test, attempt, actor, now)
	if err != nil {
		return LearningTestAttemptResult{}, err
	}
	store.attempts[employeeID] = append(store.attempts[employeeID], attempt)
	result := LearningTestAttemptResult{
		OperationID: attempt.ID, Status: "completed", EntityID: attempt.ID,
		Version: updatedProgress.Version, Attempt: attempt,
		AttemptsRemaining: test.MaximumAttempts - attempt.AttemptNumber, Progress: updatedProgress,
	}
	if store.audit != nil {
		store.audit.AppendAuditEvent(AuditEvent{
			EventID: result.OperationID + "-test", OperationID: result.OperationID,
			EntityType: "learning_test_attempt", EntityID: attempt.ID, Action: "learning_test_attempt_submitted",
			Actor: AuditActor{ID: actor.ID, Role: actor.Role, DisplayName: actor.DisplayName},
			Metadata: map[string]any{
				"employeeId": employeeID, "testId": test.ID, "attemptNumber": attempt.AttemptNumber,
				"scorePercent": score, "result": status,
			},
			OccurredAt: now.UTC().Format(time.RFC3339Nano),
		})
	}
	return result, nil
}

func RedactLearningTest(test LearningTest) LearningTest {
	redacted := test
	redacted.Questions = append([]LearningTestQuestion(nil), test.Questions...)
	for index := range redacted.Questions {
		redacted.Questions[index].CorrectOptionID = ""
		redacted.Questions[index].Options = append([]LearningTestOption(nil), test.Questions[index].Options...)
	}
	return redacted
}

func ValidateLearningTest(test LearningTest) error {
	if !learningTestIDPattern.MatchString(strings.TrimSpace(test.ID)) || strings.TrimSpace(test.CourseID) == "" {
		return practiceError("validation_error", "Проверьте ID теста и курса.")
	}
	if utf8.RuneCountInString(strings.TrimSpace(test.Title)) < 3 || utf8.RuneCountInString(strings.TrimSpace(test.Title)) > 200 ||
		utf8.RuneCountInString(strings.TrimSpace(test.Description)) > 2000 {
		return practiceError("validation_error", "Название теста должно содержать 3–200 символов, описание — не более 2000.")
	}
	if test.PassPercent < 1 || test.PassPercent > 100 || test.MaximumAttempts < 1 || test.MaximumAttempts > 10 {
		return practiceError("validation_error", "Проходной балл должен быть 1–100%, число попыток — 1–10.")
	}
	if test.Status != LearningTestDraft && test.Status != LearningTestPublished && test.Status != LearningTestArchived {
		return practiceError("validation_error", "Неизвестный статус теста.")
	}
	if len(test.Questions) < 1 || len(test.Questions) > 50 {
		return practiceError("validation_error", "Тест должен содержать от 1 до 50 вопросов.")
	}
	questionIDs := make(map[string]bool, len(test.Questions))
	for index, question := range test.Questions {
		if !learningTestIDPattern.MatchString(question.ID) || questionIDs[question.ID] ||
			utf8.RuneCountInString(strings.TrimSpace(question.Text)) < 3 ||
			utf8.RuneCountInString(strings.TrimSpace(question.Text)) > 1000 ||
			question.Position < 1 || question.Position > 1000 ||
			len(question.Options) < 2 || len(question.Options) > 8 {
			return practiceError("validation_error", fmt.Sprintf("Проверьте вопрос №%d, его ID, позицию и варианты ответа.", index+1))
		}
		questionIDs[question.ID] = true
		optionIDs := make(map[string]bool, len(question.Options))
		correctFound := false
		for _, option := range question.Options {
			if !learningTestIDPattern.MatchString(option.ID) || optionIDs[option.ID] ||
				utf8.RuneCountInString(strings.TrimSpace(option.Text)) < 1 ||
				utf8.RuneCountInString(strings.TrimSpace(option.Text)) > 500 {
				return practiceError("validation_error", fmt.Sprintf("Проверьте варианты ответа вопроса №%d.", index+1))
			}
			optionIDs[option.ID] = true
			if option.ID == question.CorrectOptionID {
				correctFound = true
			}
		}
		if !correctFound {
			return practiceError("validation_error", fmt.Sprintf("Укажите корректный ключ ответа вопроса №%d.", index+1))
		}
	}
	return nil
}

func ScoreLearningTestAttempt(test LearningTest, answers []LearningTestAnswerInput) (int, int, error) {
	if len(answers) != len(test.Questions) {
		return 0, 0, practiceError("validation_error", "Ответьте на все вопросы теста.")
	}
	submitted := make(map[string]string, len(answers))
	for _, answer := range answers {
		questionID, optionID := strings.TrimSpace(answer.QuestionID), strings.TrimSpace(answer.OptionID)
		if questionID == "" || optionID == "" || submitted[questionID] != "" {
			return 0, 0, practiceError("validation_error", "Каждый вопрос должен содержать ровно один ответ.")
		}
		submitted[questionID] = optionID
	}
	correct := 0
	for _, question := range test.Questions {
		optionID, ok := submitted[question.ID]
		if !ok {
			return 0, 0, practiceError("validation_error", "Ответьте на все вопросы теста.")
		}
		validOption := false
		for _, option := range question.Options {
			if option.ID == optionID {
				validOption = true
				break
			}
		}
		if !validOption {
			return 0, 0, practiceError("validation_error", "Передан неизвестный вариант ответа.")
		}
		if optionID == question.CorrectOptionID {
			correct++
		}
	}
	return correct * 100 / len(test.Questions), correct, nil
}

func ApplyLearningTestAttempt(progress EmployeeLearningProgress, test LearningTest, attempt LearningTestAttempt, now time.Time) (EmployeeLearningProgress, error) {
	courseFound := false
	for courseIndex := range progress.Courses {
		course := &progress.Courses[courseIndex]
		if course.CourseID != test.CourseID {
			continue
		}
		courseFound = true
		for _, lesson := range course.Lessons {
			if lesson.Required && lesson.Status != "completed" {
				return EmployeeLearningProgress{}, practiceError("conflict", "Сначала завершите все обязательные уроки курса.")
			}
		}
		testFound := false
		for testIndex := range course.Tests {
			testProgress := &course.Tests[testIndex]
			if testProgress.ID != test.ID {
				continue
			}
			testFound = true
			if attempt.AttemptNumber != testProgress.AttemptCount+1 {
				return EmployeeLearningProgress{}, practiceError("version_conflict", "История попыток уже изменилась. Обновите страницу.")
			}
			testProgress.Status = attempt.Status
			testProgress.ScorePercent = &attempt.ScorePercent
			testProgress.AttemptCount = attempt.AttemptNumber
			testProgress.SubmittedAt = attempt.SubmittedAt
			testProgress.ReviewedAt = ""
			testProgress.ReviewedBy = ""
			testProgress.RequiresSubjectMatterReview = false
		}
		if !testFound {
			if attempt.AttemptNumber != 1 {
				return EmployeeLearningProgress{}, practiceError("version_conflict", "История попыток уже изменилась. Обновите страницу.")
			}
			score := attempt.ScorePercent
			course.Tests = append(course.Tests, LearningTestProgress{
				ID: test.ID, Title: test.Title, QuestionType: "single_choice",
				Status: attempt.Status, ScorePercent: &score, AttemptCount: 1,
				SubmittedAt: attempt.SubmittedAt, RequiresSubjectMatterReview: false,
			})
		}
	}
	if !courseFound {
		return EmployeeLearningProgress{}, practiceError("forbidden", "Тест не входит в назначенное обучение сотрудника.")
	}
	recalculateLearningSummary(&progress)
	progress.Policy.PassThresholdsConfigured = true
	progress.Policy.Notice = "Результат учебного теста хранится отдельно и не является допуском, практической оценкой или аттестацией."
	progress.Version++
	progress.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	return progress, nil
}

func (store *EmployeeStore) ApplyLearningTestAttempt(test LearningTest, attempt LearningTestAttempt, actor ReviewActor, now time.Time) (EmployeeLearningProgress, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if actor.Role != "employee" || actor.ID != attempt.EmployeeID {
		return EmployeeLearningProgress{}, practiceError("forbidden", "Проходить тест может только сам сотрудник.")
	}
	if _, ok := store.byID[attempt.EmployeeID]; !ok {
		return EmployeeLearningProgress{}, practiceError("not_found", "Сотрудник не найден.")
	}
	progress, ok := store.learning[attempt.EmployeeID]
	if !ok {
		progress = DefaultEmployeeLearningProgress(attempt.EmployeeID)
	}
	updated, err := ApplyLearningTestAttempt(progress, test, attempt, now)
	if err != nil {
		return EmployeeLearningProgress{}, err
	}
	store.learning[attempt.EmployeeID] = updated
	return updated, nil
}

func learningTestAttemptCount(progress EmployeeLearningProgress, test LearningTest) (int, error) {
	for _, course := range progress.Courses {
		if course.CourseID != test.CourseID {
			continue
		}
		for _, lesson := range course.Lessons {
			if lesson.Required && lesson.Status != "completed" {
				return 0, practiceError("conflict", "Сначала завершите все обязательные уроки курса.")
			}
		}
		for _, item := range course.Tests {
			if item.ID == test.ID {
				return item.AttemptCount, nil
			}
		}
		return 0, nil
	}
	return 0, practiceError("forbidden", "Тест не входит в назначенное обучение сотрудника.")
}

func normalizeLearningTestQuestions(items []LearningTestQuestion) []LearningTestQuestion {
	normalized := make([]LearningTestQuestion, len(items))
	for index, item := range items {
		item.ID = strings.ToUpper(strings.TrimSpace(item.ID))
		item.Text = strings.TrimSpace(item.Text)
		item.CorrectOptionID = strings.ToUpper(strings.TrimSpace(item.CorrectOptionID))
		if item.Position == 0 {
			item.Position = index + 1
		}
		item.Options = append([]LearningTestOption(nil), item.Options...)
		for optionIndex := range item.Options {
			item.Options[optionIndex].ID = strings.ToUpper(strings.TrimSpace(item.Options[optionIndex].ID))
			item.Options[optionIndex].Text = strings.TrimSpace(item.Options[optionIndex].Text)
		}
		normalized[index] = item
	}
	sort.SliceStable(normalized, func(i, j int) bool { return normalized[i].Position < normalized[j].Position })
	return normalized
}

func validateLearningTestActor(actor ReviewActor) error {
	if actor.ID == "" {
		return practiceError("unauthorized", "Требуется авторизация.")
	}
	if actor.Role != "admin" {
		return practiceError("forbidden", "Управлять тестами может только администратор.")
	}
	return nil
}

func validateLearningTestReason(reason string) error {
	length := utf8.RuneCountInString(strings.TrimSpace(reason))
	if length < 10 || length > 1000 {
		return practiceError("validation_error", "Основание изменения должно содержать 10–1000 символов.")
	}
	return nil
}

func (store *LearningTestStore) appendLearningTestAudit(result LearningTestOperationResult, action string, actor ReviewActor, before, after any, reason string, now time.Time) {
	if store.audit == nil {
		return
	}
	if item, ok := before.(LearningTest); ok {
		before = RedactLearningTest(item)
	}
	if item, ok := after.(LearningTest); ok {
		after = RedactLearningTest(item)
	}
	store.audit.AppendAuditEvent(AuditEvent{
		EventID: result.OperationID + "-test", OperationID: result.OperationID,
		EntityType: "learning_test", EntityID: result.EntityID, Action: action,
		Actor:      AuditActor{ID: actor.ID, Role: actor.Role, DisplayName: actor.DisplayName},
		Metadata:   map[string]any{"reason": strings.TrimSpace(reason), "before": before, "after": after},
		OccurredAt: now.UTC().Format(time.RFC3339Nano),
	})
}

func DefaultLearningTests() []LearningTest {
	timestamp := time.Date(2026, 7, 24, 0, 0, 0, 0, time.UTC).Format(time.RFC3339Nano)
	return []LearningTest{
		{
			ID: "UQ-001", CourseID: "COURSE-ORG", Title: "Организация работы оклейщика",
			Description: "Проверка правил организации работы и границ учебного результата.",
			PassPercent: 80, MaximumAttempts: 2, Status: LearningTestPublished, Version: 1,
			CreatedAt: timestamp, UpdatedAt: timestamp,
			Questions: []LearningTestQuestion{
				{ID: "UQ-001-Q1", Text: "Что делать сотруднику, если производственное требование непонятно?", Position: 1,
					Options: []LearningTestOption{{ID: "UQ-001-Q1-A", Text: "Уточнить требование у ответственного мастера"}, {ID: "UQ-001-Q1-B", Text: "Продолжить работу по своему предположению"}, {ID: "UQ-001-Q1-C", Text: "Скрыть затруднение до конца смены"}}, CorrectOptionID: "UQ-001-Q1-A"},
				{ID: "UQ-001-Q2", Text: "Что означает успешный результат учебного теста?", Position: 2,
					Options: []LearningTestOption{{ID: "UQ-001-Q2-A", Text: "Автоматическое изменение коэффициента"}, {ID: "UQ-001-Q2-B", Text: "Результат проверки знаний без автоматического допуска к работе"}, {ID: "UQ-001-Q2-C", Text: "Автоматическую практическую аттестацию"}}, CorrectOptionID: "UQ-001-Q2-B"},
			},
		},
		{
			ID: "UQ-007", CourseID: "COURSE-SAFETY", Title: "Безопасность и первая помощь",
			Description: "Проверка базовых действий по безопасности и первой помощи.",
			PassPercent: 100, MaximumAttempts: 3, Status: LearningTestPublished, Version: 1,
			CreatedAt: timestamp, UpdatedAt: timestamp,
			Questions: []LearningTestQuestion{
				{ID: "UQ-007-Q1", Text: "Что является первым приоритетом перед оказанием первой помощи?", Position: 1,
					Options: []LearningTestOption{{ID: "UQ-007-Q1-A", Text: "Убедиться в безопасности места для себя и пострадавшего"}, {ID: "UQ-007-Q1-B", Text: "Сразу переместить пострадавшего"}, {ID: "UQ-007-Q1-C", Text: "Сначала оформить происшествие"}}, CorrectOptionID: "UQ-007-Q1-A"},
				{ID: "UQ-007-Q2", Text: "Заменяет ли успешный учебный тест допуск специалиста по охране труда?", Position: 2,
					Options: []LearningTestOption{{ID: "UQ-007-Q2-A", Text: "Да, всегда"}, {ID: "UQ-007-Q2-B", Text: "Только при результате 100%"}, {ID: "UQ-007-Q2-C", Text: "Нет, допуск остаётся отдельным решением"}}, CorrectOptionID: "UQ-007-Q2-C"},
			},
		},
	}
}
