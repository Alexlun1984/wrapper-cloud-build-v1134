package fixture

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

const LearningSourceVersion = "unicraft-2026-07-25"

type LearningLessonProgress struct {
	ID                string `json:"id"`
	Title             string `json:"title"`
	MaterialType      string `json:"materialType"`
	Required          bool   `json:"required"`
	Status            string `json:"status"`
	ViewedAt          string `json:"viewedAt,omitempty"`
	CompletedAt       string `json:"completedAt,omitempty"`
	SourceMaterialKey string `json:"sourceMaterialKey"`
}

type LearningTestProgress struct {
	ID                          string `json:"id"`
	Title                       string `json:"title"`
	QuestionType                string `json:"questionType"`
	Status                      string `json:"status"`
	ScorePercent                *int   `json:"scorePercent,omitempty"`
	AttemptCount                int    `json:"attemptCount"`
	SubmittedAt                 string `json:"submittedAt,omitempty"`
	ReviewedAt                  string `json:"reviewedAt,omitempty"`
	ReviewedBy                  string `json:"reviewedBy,omitempty"`
	RequiresSubjectMatterReview bool   `json:"requiresSubjectMatterReview"`
}

type LearningCourseProgress struct {
	CourseID         string                   `json:"courseId"`
	Slug             string                   `json:"slug"`
	Title            string                   `json:"title"`
	Category         string                   `json:"category"`
	Status           string                   `json:"status"`
	ProgressPercent  int                      `json:"progressPercent"`
	CompletedLessons int                      `json:"completedLessons"`
	TotalLessons     int                      `json:"totalLessons"`
	Lessons          []LearningLessonProgress `json:"lessons"`
	Tests            []LearningTestProgress   `json:"tests"`
	SourceVersion    string                   `json:"sourceVersion"`
}

type LearningProgressSummary struct {
	AssignedCourses     int `json:"assignedCourses"`
	CompletedCourses    int `json:"completedCourses"`
	CompletedLessons    int `json:"completedLessons"`
	TotalLessons        int `json:"totalLessons"`
	TestsRecorded       int `json:"testsRecorded"`
	TestsAwaitingReview int `json:"testsAwaitingReview"`
	ProgressPercent     int `json:"progressPercent"`
}

type LearningProgressPolicy struct {
	PassThresholdsConfigured   bool   `json:"passThresholdsConfigured"`
	AutomaticWorkAdmission     bool   `json:"automaticWorkAdmission"`
	AutomaticCoefficientChange bool   `json:"automaticCoefficientChange"`
	AutomaticRiskCreation      bool   `json:"automaticRiskCreation"`
	Notice                     string `json:"notice"`
}

type EmployeeLearningProgress struct {
	EmployeeID    string                   `json:"employeeId"`
	Summary       LearningProgressSummary  `json:"summary"`
	Courses       []LearningCourseProgress `json:"courses"`
	Policy        LearningProgressPolicy   `json:"policy"`
	SourceVersion string                   `json:"sourceVersion"`
	Version       int                      `json:"version"`
	UpdatedAt     string                   `json:"updatedAt"`
}

type LearningCompletionInput struct {
	LessonID        string `json:"lessonId"`
	ExpectedVersion int    `json:"expectedVersion"`
}

type LearningCompletionResult struct {
	OperationID string                   `json:"operationId"`
	Status      string                   `json:"status"`
	EntityID    string                   `json:"entityId"`
	Version     int                      `json:"version"`
	Progress    EmployeeLearningProgress `json:"progress"`
}

type learningCourseSeed struct {
	id, slug, title, category, sourcePrefix string
	lessons                                 []string
	testID, testTitle, questionType         string
}

type learningCourseProfile struct {
	courseID         string
	completedLessons int
	viewedNext       bool
	testStatus       string
	scorePercent     int
}

var learningCourseSeeds = []learningCourseSeed{
	{
		id: "COURSE-ORG", slug: "work-organization", title: "Организация работы оклейщика",
		category: "Рабочие процессы", sourcePrefix: "02-work-organization",
		lessons: []string{"Производственные обязанности", "Организация дня", "Принципы и командная работа"},
		testID:  "UQ-001", testTitle: "Вопросы по организации работы", questionType: "open_response",
	},
	{
		id: "COURSE-PROBATION", slug: "probation-and-practice", title: "Апробация и испытательный срок",
		category: "Траектория сотрудника", sourcePrefix: "08-probation",
		lessons: []string{"Первый практический день", "Контрольные дни", "Правила попыток"},
		testID:  "UQ-020", testTitle: "Выводы по контрольным дням", questionType: "reflection",
	},
	{
		id: "COURSE-TOOLS", slug: "tools", title: "Рабочие инструменты",
		category: "Оснащение", sourcePrefix: "03-tools",
		lessons: []string{"Основной комплект", "Безопасная работа с инструментом", "Цифровой учёт"},
		testID:  "UQ-006", testTitle: "Проверка знаний об инструментах", questionType: "selection",
	},
	{
		id: "COURSE-SAFETY", slug: "safety", title: "Техника безопасности и первая помощь",
		category: "Обязательный допуск", sourcePrefix: "04-safety",
		lessons: []string{"Безопасная работа", "Алгоритм первой помощи", "Аптечка"},
		testID:  "UQ-007", testTitle: "Проверка знаний по безопасности", questionType: "selection",
	},
	{
		id: "COURSE-QUALITY", slug: "quality-standards", title: "Стандарты качества и оценки",
		category: "Контроль качества", sourcePrefix: "05-quality-standards",
		lessons: []string{"Качественная работа", "Справочник дефектов", "Отметка качества 1–5"},
		testID:  "UQ-009", testTitle: "Вопросы по стандартам качества", questionType: "open_response",
	},
	{
		id: "COURSE-QUALIFICATION", slug: "qualification-and-mentoring", title: "Квалификации и внутреннее обучение",
		category: "Развитие", sourcePrefix: "07-qualification",
		lessons: []string{"Принципы обучения", "Форматы наставничества", "Переход между коэффициентами"},
		testID:  "UQ-017", testTitle: "Сравнение форматов обучения", questionType: "comparison",
	},
}

var learningProfiles = map[string][]learningCourseProfile{
	"EMP-TEST-001": {
		{courseID: "COURSE-ORG"},
		{courseID: "COURSE-SAFETY"},
	},
	"EMP-TEST-002": {
		{courseID: "COURSE-ORG", completedLessons: 3, testStatus: "reviewed", scorePercent: 82},
		{courseID: "COURSE-PROBATION", completedLessons: 2, viewedNext: true, testStatus: "submitted"},
		{courseID: "COURSE-SAFETY", completedLessons: 1},
	},
	"EMP-TEST-003": {
		{courseID: "COURSE-ORG", completedLessons: 2, viewedNext: true},
		{courseID: "COURSE-PROBATION", completedLessons: 1},
	},
	"EMP-TEST-004": {
		{courseID: "COURSE-PROBATION", completedLessons: 2, viewedNext: true, testStatus: "submitted"},
		{courseID: "COURSE-TOOLS", completedLessons: 1},
		{courseID: "COURSE-SAFETY", completedLessons: 1},
	},
	"EMP-TEST-005": {
		{courseID: "COURSE-SAFETY", completedLessons: 2, viewedNext: true, testStatus: "reviewed", scorePercent: 54},
		{courseID: "COURSE-TOOLS", completedLessons: 1},
	},
	"EMP-TEST-006": {
		{courseID: "COURSE-SAFETY", completedLessons: 3, testStatus: "reviewed", scorePercent: 91},
		{courseID: "COURSE-QUALITY", completedLessons: 2, viewedNext: true, testStatus: "submitted"},
		{courseID: "COURSE-QUALIFICATION", completedLessons: 1},
	},
	"EMP-TEST-007": {
		{courseID: "COURSE-ORG", completedLessons: 3, testStatus: "reviewed", scorePercent: 88},
		{courseID: "COURSE-QUALITY", completedLessons: 1},
	},
	"EMP-TEST-008": {
		{courseID: "COURSE-SAFETY", completedLessons: 3, testStatus: "reviewed", scorePercent: 95},
		{courseID: "COURSE-QUALITY", completedLessons: 3, testStatus: "reviewed", scorePercent: 92},
		{courseID: "COURSE-QUALIFICATION", completedLessons: 3, testStatus: "reviewed", scorePercent: 86},
	},
	"EMP-TEST-009": {
		{courseID: "COURSE-SAFETY", completedLessons: 3, testStatus: "reviewed", scorePercent: 80},
		{courseID: "COURSE-QUALITY", completedLessons: 2, viewedNext: true, testStatus: "submitted"},
	},
	"EMP-TEST-010": {
		{courseID: "COURSE-ORG", completedLessons: 3, testStatus: "reviewed", scorePercent: 88},
		{courseID: "COURSE-QUALIFICATION", completedLessons: 2, viewedNext: true},
	},
}

func DefaultEmployeeLearningProgress(employeeID string) EmployeeLearningProgress {
	profiles := learningProfiles[employeeID]
	if len(profiles) == 0 {
		profiles = []learningCourseProfile{{courseID: "COURSE-ORG"}, {courseID: "COURSE-SAFETY"}}
	}
	courses := make([]LearningCourseProgress, 0, len(profiles))
	summary := LearningProgressSummary{AssignedCourses: len(profiles)}
	for _, profile := range profiles {
		seed, ok := learningCourseSeedByID(profile.courseID)
		if !ok {
			continue
		}
		course := buildLearningCourseProgress(seed, profile)
		courses = append(courses, course)
		summary.CompletedLessons += course.CompletedLessons
		summary.TotalLessons += course.TotalLessons
		if course.Status == "completed" {
			summary.CompletedCourses++
		}
		for _, test := range course.Tests {
			if test.Status == "reviewed" {
				summary.TestsRecorded++
			}
			if test.Status == "submitted" {
				summary.TestsAwaitingReview++
			}
		}
	}
	if summary.TotalLessons > 0 {
		summary.ProgressPercent = summary.CompletedLessons * 100 / summary.TotalLessons
	}
	return EmployeeLearningProgress{
		EmployeeID: employeeID,
		Summary:    summary,
		Courses:    courses,
		Policy: LearningProgressPolicy{
			PassThresholdsConfigured:   false,
			AutomaticWorkAdmission:     false,
			AutomaticCoefficientChange: false,
			AutomaticRiskCreation:      false,
			Notice:                     "Результаты тестов показаны без автоматического вывода о допуске: ключи ответов и проходные баллы требуют согласования владельца учебного контента.",
		},
		SourceVersion: LearningSourceVersion,
		Version:       1,
		UpdatedAt:     "2026-07-24T09:00:00+03:00",
	}
}

func (store *EmployeeStore) EmployeeLearningProgress(id string) (EmployeeLearningProgress, bool, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, ok := store.byID[id]; !ok {
		return EmployeeLearningProgress{}, false, nil
	}
	progress, ok := store.learning[id]
	if !ok {
		progress = DefaultEmployeeLearningProgress(id)
		store.learning[id] = progress
	}
	return progress, true, nil
}

func (store *EmployeeStore) CompleteLearningLesson(employeeID string, input LearningCompletionInput, actor ReviewActor, now time.Time) (LearningCompletionResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if actor.ID == "" {
		return LearningCompletionResult{}, practiceError("unauthorized", "Для завершения урока требуется авторизация.")
	}
	if actor.Role != "employee" || actor.ID != employeeID {
		return LearningCompletionResult{}, practiceError("forbidden", "Отметить урок пройденным может только сам сотрудник.")
	}
	if _, ok := store.byID[employeeID]; !ok {
		return LearningCompletionResult{}, practiceError("not_found", "Сотрудник не найден.")
	}
	progress, ok := store.learning[employeeID]
	if !ok {
		progress = DefaultEmployeeLearningProgress(employeeID)
	}
	result, err := CompleteLearningLesson(progress, input, actor, now)
	if err != nil {
		return LearningCompletionResult{}, err
	}
	store.learning[employeeID] = result.Progress
	return result, nil
}

func CompleteLearningLesson(progress EmployeeLearningProgress, input LearningCompletionInput, actor ReviewActor, now time.Time) (LearningCompletionResult, error) {
	if actor.ID == "" {
		return LearningCompletionResult{}, practiceError("unauthorized", "Для завершения урока требуется авторизация.")
	}
	if actor.Role != "employee" || actor.ID != progress.EmployeeID {
		return LearningCompletionResult{}, practiceError("forbidden", "Отметить урок пройденным может только сам сотрудник.")
	}
	if input.ExpectedVersion != progress.Version {
		return LearningCompletionResult{}, practiceError("version_conflict", "Прогресс обучения уже изменён. Обновите данные и повторите действие.")
	}
	lessonID := strings.TrimSpace(input.LessonID)
	found := false
	for courseIndex := range progress.Courses {
		for lessonIndex := range progress.Courses[courseIndex].Lessons {
			lesson := &progress.Courses[courseIndex].Lessons[lessonIndex]
			if lesson.ID != lessonID {
				continue
			}
			found = true
			if lesson.Status == "completed" {
				return LearningCompletionResult{
					OperationID: "learning-completion-existing-" + lessonID,
					Status:      "completed", EntityID: lessonID, Version: progress.Version, Progress: progress,
				}, nil
			}
			lesson.Status = "completed"
			if lesson.ViewedAt == "" {
				lesson.ViewedAt = now.UTC().Format(time.RFC3339Nano)
			}
			lesson.CompletedAt = now.UTC().Format(time.RFC3339Nano)
		}
		recalculateLearningCourse(&progress.Courses[courseIndex])
	}
	if !found {
		return LearningCompletionResult{}, practiceError("not_found", "Урок не найден в назначенном обучении сотрудника.")
	}
	recalculateLearningSummary(&progress)
	progress.Version++
	progress.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	return LearningCompletionResult{
		OperationID: fmt.Sprintf("learning-completion-%d", now.UnixNano()),
		Status:      "completed", EntityID: lessonID, Version: progress.Version, Progress: progress,
	}, nil
}

func recalculateLearningCourse(course *LearningCourseProgress) {
	completed := 0
	for _, lesson := range course.Lessons {
		if lesson.Status == "completed" {
			completed++
		}
	}
	course.CompletedLessons = completed
	course.TotalLessons = len(course.Lessons)
	course.ProgressPercent = 0
	if course.TotalLessons > 0 {
		course.ProgressPercent = completed * 100 / course.TotalLessons
	}
	switch {
	case completed == course.TotalLessons && course.TotalLessons > 0:
		course.Status = "completed"
	case completed > 0:
		course.Status = "in_progress"
	default:
		course.Status = "not_started"
	}
}

func recalculateLearningSummary(progress *EmployeeLearningProgress) {
	summary := LearningProgressSummary{AssignedCourses: len(progress.Courses)}
	for _, course := range progress.Courses {
		summary.CompletedLessons += course.CompletedLessons
		summary.TotalLessons += course.TotalLessons
		if course.Status == "completed" {
			summary.CompletedCourses++
		}
		for _, test := range course.Tests {
			if test.Status == "reviewed" {
				summary.TestsRecorded++
			}
			if test.Status == "submitted" {
				summary.TestsAwaitingReview++
			}
		}
	}
	if summary.TotalLessons > 0 {
		summary.ProgressPercent = summary.CompletedLessons * 100 / summary.TotalLessons
	}
	progress.Summary = summary
}

func EncodeDefaultEmployeeLearningProgress(employeeID string) (json.RawMessage, error) {
	payload, err := json.Marshal(DefaultEmployeeLearningProgress(employeeID))
	if err != nil {
		return nil, fmt.Errorf("encode employee learning progress: %w", err)
	}
	return payload, nil
}

func learningCourseSeedByID(id string) (learningCourseSeed, bool) {
	for _, seed := range learningCourseSeeds {
		if seed.id == id {
			return seed, true
		}
	}
	return learningCourseSeed{}, false
}

func buildLearningCourseProgress(seed learningCourseSeed, profile learningCourseProfile) LearningCourseProgress {
	completed := profile.completedLessons
	if completed < 0 {
		completed = 0
	}
	if completed > len(seed.lessons) {
		completed = len(seed.lessons)
	}
	lessons := make([]LearningLessonProgress, 0, len(seed.lessons))
	for index, title := range seed.lessons {
		status := "not_started"
		viewedAt := ""
		completedAt := ""
		if index < completed {
			status = "completed"
			viewedAt = "2026-07-20T09:00:00+03:00"
			completedAt = "2026-07-20T09:20:00+03:00"
		} else if index == completed && profile.viewedNext {
			status = "viewed"
			viewedAt = "2026-07-23T14:30:00+03:00"
		}
		lessons = append(lessons, LearningLessonProgress{
			ID: fmt.Sprintf("%s-LESSON-%02d", seed.id, index+1), Title: title,
			MaterialType: "text", Required: true, Status: status,
			ViewedAt: viewedAt, CompletedAt: completedAt,
			SourceMaterialKey: fmt.Sprintf("%s:%03d", seed.sourcePrefix, index+1),
		})
	}
	status := "not_started"
	if completed == len(seed.lessons) {
		status = "completed"
	} else if completed > 0 || profile.viewedNext {
		status = "in_progress"
	}
	testStatus := strings.TrimSpace(profile.testStatus)
	if testStatus == "" {
		testStatus = "not_started"
	}
	test := LearningTestProgress{
		ID: seed.testID, Title: seed.testTitle, QuestionType: seed.questionType,
		Status: testStatus, RequiresSubjectMatterReview: true,
	}
	if testStatus == "submitted" || testStatus == "reviewed" {
		test.AttemptCount = 1
		test.SubmittedAt = "2026-07-23T15:00:00+03:00"
	}
	if testStatus == "reviewed" {
		score := profile.scorePercent
		test.ScorePercent = &score
		test.ReviewedAt = "2026-07-23T17:00:00+03:00"
		test.ReviewedBy = "CONTENT-REVIEWER-01"
	}
	progressPercent := 0
	if len(seed.lessons) > 0 {
		progressPercent = completed * 100 / len(seed.lessons)
	}
	return LearningCourseProgress{
		CourseID: seed.id, Slug: seed.slug, Title: seed.title, Category: seed.category,
		Status: status, ProgressPercent: progressPercent,
		CompletedLessons: completed, TotalLessons: len(seed.lessons),
		Lessons: lessons, Tests: []LearningTestProgress{test}, SourceVersion: LearningSourceVersion,
	}
}
