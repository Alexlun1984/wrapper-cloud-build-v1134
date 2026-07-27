package fixture

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

type LearningCourse struct {
	ID        string `json:"id"`
	Slug      string `json:"slug"`
	Title     string `json:"title"`
	Summary   string `json:"summary"`
	Position  int    `json:"position"`
	Status    string `json:"status"`
	Version   int    `json:"version"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type LearningLesson struct {
	ID         string `json:"id"`
	CourseID   string `json:"courseId"`
	Title      string `json:"title"`
	Position   int    `json:"position"`
	MaterialID string `json:"materialId"`
	Required   bool   `json:"required"`
	Status     string `json:"status"`
	Version    int    `json:"version"`
	CreatedAt  string `json:"createdAt"`
	UpdatedAt  string `json:"updatedAt"`
}

type LearningCourseUpdateInput struct {
	Title           string `json:"title"`
	Summary         string `json:"summary"`
	Position        int    `json:"position"`
	Reason          string `json:"reason"`
	ExpectedVersion int    `json:"expectedVersion"`
}

type LearningLessonUpdateInput struct {
	Title           string `json:"title"`
	Position        int    `json:"position"`
	MaterialID      string `json:"materialId"`
	Required        bool   `json:"required"`
	Reason          string `json:"reason"`
	ExpectedVersion int    `json:"expectedVersion"`
}

type LearningCatalogOperationResult struct {
	OperationID string `json:"operationId"`
	Status      string `json:"status"`
	EntityID    string `json:"entityId"`
	Version     int    `json:"version"`
}

type LearningCatalogStore struct {
	mu        sync.RWMutex
	courses   map[string]LearningCourse
	lessons   map[string]LearningLesson
	materials *LearningMaterialStore
	audit     *PracticalTaskStore
}

func NewLearningCatalogStore(materials *LearningMaterialStore, audit *PracticalTaskStore) *LearningCatalogStore {
	courses, lessons := DefaultLearningCatalog()
	return NewLearningCatalogStoreWithItems(courses, lessons, materials, audit)
}

func NewLearningCatalogStoreWithItems(courses []LearningCourse, lessons []LearningLesson, materials *LearningMaterialStore, audit *PracticalTaskStore) *LearningCatalogStore {
	courseMap := make(map[string]LearningCourse, len(courses))
	lessonMap := make(map[string]LearningLesson, len(lessons))
	for _, course := range courses {
		courseMap[course.ID] = course
	}
	for _, lesson := range lessons {
		lessonMap[lesson.ID] = lesson
	}
	return &LearningCatalogStore{courses: courseMap, lessons: lessonMap, materials: materials, audit: audit}
}

func (store *LearningCatalogStore) ListLearningCourses() ([]LearningCourse, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	items := make([]LearningCourse, 0, len(store.courses))
	for _, item := range store.courses {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Position == items[j].Position {
			return items[i].ID < items[j].ID
		}
		return items[i].Position < items[j].Position
	})
	return items, nil
}

func (store *LearningCatalogStore) ListLearningLessons(courseID string) ([]LearningLesson, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	items := make([]LearningLesson, 0)
	for _, item := range store.lessons {
		if courseID == "" || item.CourseID == courseID {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].CourseID == items[j].CourseID && items[i].Position == items[j].Position {
			return items[i].ID < items[j].ID
		}
		if items[i].CourseID == items[j].CourseID {
			return items[i].Position < items[j].Position
		}
		return items[i].CourseID < items[j].CourseID
	})
	return items, nil
}

func (store *LearningCatalogStore) GetLearningCourse(id string) (LearningCourse, bool, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	item, ok := store.courses[id]
	return item, ok, nil
}
func (store *LearningCatalogStore) GetLearningLesson(id string) (LearningLesson, bool, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	item, ok := store.lessons[id]
	return item, ok, nil
}

func (store *LearningCatalogStore) UpdateLearningCourse(id string, input LearningCourseUpdateInput, actor ReviewActor, now time.Time) (LearningCatalogOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateLearningCatalogActor(actor); err != nil {
		return LearningCatalogOperationResult{}, err
	}
	item, ok := store.courses[id]
	if !ok {
		return LearningCatalogOperationResult{}, practiceError("not_found", "Курс не найден.")
	}
	if input.ExpectedVersion != item.Version {
		return LearningCatalogOperationResult{}, practiceError("version_conflict", "Курс уже изменён. Обновите данные.")
	}
	if err := validateLearningCatalogReason(input.Reason); err != nil {
		return LearningCatalogOperationResult{}, err
	}
	title, summary := strings.TrimSpace(input.Title), strings.TrimSpace(input.Summary)
	if title == "" || utf8.RuneCountInString(title) > 200 || utf8.RuneCountInString(summary) > 1000 || input.Position < 1 || input.Position > 1000 {
		return LearningCatalogOperationResult{}, practiceError("validation_error", "Проверьте название, описание и позицию курса.")
	}
	before := item
	item.Title, item.Summary, item.Position = title, summary, input.Position
	item.Version++
	item.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	store.courses[id] = item
	result := LearningCatalogOperationResult{OperationID: fmt.Sprintf("learning-course-update-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: item.Version}
	store.appendAudit(result, "learning_course_updated", "learning_course", actor, before, item, input.Reason, now)
	return result, nil
}

func (store *LearningCatalogStore) UpdateLearningLesson(id string, input LearningLessonUpdateInput, actor ReviewActor, now time.Time) (LearningCatalogOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateLearningCatalogActor(actor); err != nil {
		return LearningCatalogOperationResult{}, err
	}
	item, ok := store.lessons[id]
	if !ok {
		return LearningCatalogOperationResult{}, practiceError("not_found", "Урок не найден.")
	}
	if input.ExpectedVersion != item.Version {
		return LearningCatalogOperationResult{}, practiceError("version_conflict", "Урок уже изменён. Обновите данные.")
	}
	if err := validateLearningCatalogReason(input.Reason); err != nil {
		return LearningCatalogOperationResult{}, err
	}
	title, materialID := strings.TrimSpace(input.Title), strings.TrimSpace(input.MaterialID)
	if title == "" || utf8.RuneCountInString(title) > 200 || input.Position < 1 || input.Position > 1000 {
		return LearningCatalogOperationResult{}, practiceError("validation_error", "Проверьте название и позицию урока.")
	}
	if store.materials != nil {
		material, exists, err := store.materials.GetLearningMaterial(materialID)
		if err != nil || !exists || material.Status != LearningMaterialActive {
			return LearningCatalogOperationResult{}, practiceError("validation_error", "Выберите активный учебный материал.")
		}
	}
	before := item
	item.Title, item.Position, item.MaterialID, item.Required = title, input.Position, materialID, input.Required
	item.Version++
	item.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	store.lessons[id] = item
	result := LearningCatalogOperationResult{OperationID: fmt.Sprintf("learning-lesson-update-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: item.Version}
	store.appendAudit(result, "learning_lesson_updated", "learning_lesson", actor, before, item, input.Reason, now)
	return result, nil
}

func validateLearningCatalogActor(actor ReviewActor) error {
	if actor.ID == "" {
		return practiceError("unauthorized", "Требуется авторизация.")
	}
	if !CanActAsHR(actor.Role) {
		return practiceError("forbidden", "Управлять курсами и уроками может только HR.")
	}
	return nil
}

type LearningCoursePublishInput struct {
	Reason          string `json:"reason"`
	ExpectedVersion int    `json:"expectedVersion"`
}

func (store *LearningCatalogStore) PublishLearningCourse(id string, input LearningCoursePublishInput, actor ReviewActor, now time.Time) (LearningCatalogOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateAdminActor(actor); err != nil {
		return LearningCatalogOperationResult{}, err
	}
	item, ok := store.courses[id]
	if !ok {
		return LearningCatalogOperationResult{}, practiceError("not_found", "Курс не найден.")
	}
	if input.ExpectedVersion != item.Version {
		return LearningCatalogOperationResult{}, practiceError("version_conflict", "Курс уже изменён. Обновите данные.")
	}
	if err := validateLearningCatalogReason(input.Reason); err != nil {
		return LearningCatalogOperationResult{}, err
	}
	if item.Status == "active" {
		return LearningCatalogOperationResult{}, practiceError("validation_error", "Курс уже опубликован.")
	}
	before := item
	item.Status = "active"
	item.Version++
	item.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	store.courses[id] = item
	result := LearningCatalogOperationResult{OperationID: fmt.Sprintf("learning-course-publish-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: item.Version}
	store.appendAudit(result, "learning_course_published", "learning_course", actor, before, item, input.Reason, now)
	return result, nil
}
func validateLearningCatalogReason(reason string) error {
	n := utf8.RuneCountInString(strings.TrimSpace(reason))
	if n < 10 || n > 1000 {
		return practiceError("validation_error", "Основание изменения должно содержать 10–1000 символов.")
	}
	return nil
}
func (store *LearningCatalogStore) appendAudit(result LearningCatalogOperationResult, action, entityType string, actor ReviewActor, before, after any, reason string, now time.Time) {
	if store.audit == nil {
		return
	}
	store.audit.AppendAuditEvent(AuditEvent{
		EventID: result.OperationID + "-catalog", OperationID: result.OperationID,
		EntityType: entityType, EntityID: result.EntityID, Action: action,
		Actor:      AuditActor{ID: actor.ID, Role: actor.Role, DisplayName: actor.DisplayName},
		Metadata:   map[string]any{"reason": strings.TrimSpace(reason), "before": before, "after": after},
		OccurredAt: now.UTC().Format(time.RFC3339Nano),
	})
}

func DefaultLearningCatalog() ([]LearningCourse, []LearningLesson) {
	timestamp := time.Date(2026, 7, 24, 0, 0, 0, 0, time.UTC).Format(time.RFC3339Nano)
	courses := []LearningCourse{
		{ID: "COURSE-SAFETY", Slug: "safety", Title: "Безопасность оклейщика", Summary: "Безопасный пост, инструмент и защита автомобиля.", Position: 1, Status: "active", Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp},
		{ID: "COURSE-ORG", Slug: "work-organization", Title: "Подготовка автомобиля", Summary: "Приёмка, очистка и подготовка поверхности.", Position: 2, Status: "active", Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp},
		{ID: "COURSE-TOOLS", Slug: "tools", Title: "Инструменты и подготовка", Summary: "Разборка, маскировка и подготовка поверхности.", Position: 3, Status: "active", Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp},
		{ID: "COURSE-PROBATION", Slug: "probation-and-practice", Title: "Базовая аппликация", Summary: "Раскрой и базовая техника нанесения плёнки.", Position: 4, Status: "active", Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp},
		{ID: "COURSE-QUALIFICATION", Slug: "qualification-and-mentoring", Title: "Сложные детали", Summary: "Работа со сложной геометрией и сопряжениями.", Position: 5, Status: "active", Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp},
		{ID: "COURSE-QUALITY", Slug: "quality-standards", Title: "Финиш и контроль качества", Summary: "Кромки, постнагрев, осмотр и выдача.", Position: 6, Status: "active", Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp},
	}
	courses = defaultUnicraftCourses()
	materials := defaultUnicraftLearningMaterials()
	lessons := make([]LearningLesson, 0, len(materials))
	positions := map[string]int{}
	for _, material := range materials {
		positions[material.CourseID]++
		lessons = append(lessons, LearningLesson{ID: "LESSON-" + material.ID, CourseID: material.CourseID, Title: material.Title, Position: positions[material.CourseID], MaterialID: material.ID, Required: true, Status: "active", Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp})
	}
	return courses, lessons
}
