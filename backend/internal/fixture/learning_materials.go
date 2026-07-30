package fixture

import (
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const LearningMaterialCatalogSource = "unicraft-2026-07-25"
const (
	LearningMaterialActive   = "active"
	LearningMaterialArchived = "archived"
)

var learningMaterialIDPattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]{2,79}$`)
var learningMaterialSlugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
var learningMaterialTypes = map[string]bool{
	"text": true, "video_summary": true, "ocr_document": true, "checklist": true,
	"quality_standard": true, "safety_instruction": true,
}

type LearningMaterial struct {
	ID                   string   `json:"id"`
	Slug                 string   `json:"slug"`
	CourseID             string   `json:"courseId"`
	CourseSlug           string   `json:"courseSlug"`
	CourseTitle          string   `json:"courseTitle"`
	Category             string   `json:"category"`
	Title                string   `json:"title"`
	Summary              string   `json:"summary"`
	MaterialType         string   `json:"materialType"`
	Required             bool     `json:"required"`
	Position             int      `json:"position"`
	EstimatedMinutes     int      `json:"estimatedMinutes"`
	Tags                 []string `json:"tags"`
	Content              []string `json:"content"`
	SourceMaterialKey    string   `json:"sourceMaterialKey"`
	SourceVersion        string   `json:"sourceVersion"`
	ReviewStatus         string   `json:"reviewStatus"`
	Status               string   `json:"status"`
	Version              int      `json:"version"`
	CreatedAt            string   `json:"createdAt"`
	UpdatedAt            string   `json:"updatedAt"`
	MediaFileName        string   `json:"mediaFileName,omitempty"`
	MediaRelativePath    string   `json:"mediaRelativePath,omitempty"`
	MediaContentType     string   `json:"mediaContentType,omitempty"`
	MediaSizeBytes       int64    `json:"mediaSizeBytes,omitempty"`
	MediaDurationSeconds *int     `json:"mediaDurationSeconds,omitempty"`
}

type LearningMaterialFilter struct {
	Query           string
	CourseID        string
	Category        string
	MaterialType    string
	IncludeArchived bool
}

type LearningMaterialStore struct {
	mu    sync.RWMutex
	items map[string]LearningMaterial
	audit *PracticalTaskStore
}

func NewLearningMaterialStore() *LearningMaterialStore {
	return newLearningMaterialStore(DefaultLearningMaterials(), nil)
}

func NewLearningMaterialStoreWithAudit(audit *PracticalTaskStore) *LearningMaterialStore {
	return newLearningMaterialStore(DefaultLearningMaterials(), audit)
}

func NewLearningMaterialStoreWithItems(items []LearningMaterial) *LearningMaterialStore {
	return newLearningMaterialStore(items, nil)
}

func newLearningMaterialStore(items []LearningMaterial, audit *PracticalTaskStore) *LearningMaterialStore {
	values := make(map[string]LearningMaterial, len(items))
	for _, item := range items {
		values[item.ID] = item
	}
	return &LearningMaterialStore{items: values, audit: audit}
}

func (store *LearningMaterialStore) ListLearningMaterials(filter LearningMaterialFilter) ([]LearningMaterial, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	items := make([]LearningMaterial, 0, len(store.items))
	for _, item := range store.items {
		if !filter.IncludeArchived && item.Status == LearningMaterialArchived {
			continue
		}
		if filter.CourseID != "" && item.CourseID != filter.CourseID {
			continue
		}
		if filter.Category != "" && item.Category != filter.Category {
			continue
		}
		if filter.MaterialType != "" && item.MaterialType != filter.MaterialType {
			continue
		}
		searchable := strings.ToLower(strings.Join(append([]string{item.Title, item.Summary, item.Category, item.CourseTitle}, item.Tags...), " "))
		if query != "" && !strings.Contains(searchable, query) {
			continue
		}
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].CourseID == items[j].CourseID {
			return items[i].Position < items[j].Position
		}
		return items[i].CourseTitle < items[j].CourseTitle
	})
	return items, nil
}

type LearningMaterialCreateInput struct {
	ID                string   `json:"id"`
	Slug              string   `json:"slug"`
	CourseID          string   `json:"courseId"`
	CourseSlug        string   `json:"courseSlug"`
	CourseTitle       string   `json:"courseTitle"`
	Category          string   `json:"category"`
	Title             string   `json:"title"`
	Summary           string   `json:"summary"`
	MaterialType      string   `json:"materialType"`
	Required          bool     `json:"required"`
	Position          int      `json:"position"`
	EstimatedMinutes  int      `json:"estimatedMinutes"`
	Tags              []string `json:"tags"`
	Content           []string `json:"content"`
	SourceMaterialKey string   `json:"sourceMaterialKey"`
	SourceVersion     string   `json:"sourceVersion"`
	ReviewStatus      string   `json:"reviewStatus"`
	Reason            string   `json:"reason"`
}

type LearningMaterialUpdateInput struct {
	Slug              string   `json:"slug"`
	CourseID          string   `json:"courseId"`
	CourseSlug        string   `json:"courseSlug"`
	CourseTitle       string   `json:"courseTitle"`
	Category          string   `json:"category"`
	Title             string   `json:"title"`
	Summary           string   `json:"summary"`
	MaterialType      string   `json:"materialType"`
	Required          bool     `json:"required"`
	Position          int      `json:"position"`
	EstimatedMinutes  int      `json:"estimatedMinutes"`
	Tags              []string `json:"tags"`
	Content           []string `json:"content"`
	SourceMaterialKey string   `json:"sourceMaterialKey"`
	SourceVersion     string   `json:"sourceVersion"`
	ReviewStatus      string   `json:"reviewStatus"`
	Reason            string   `json:"reason"`
	ExpectedVersion   int      `json:"expectedVersion"`
}

type LearningMaterialArchiveInput struct {
	Reason          string `json:"reason"`
	ExpectedVersion int    `json:"expectedVersion"`
}

type LearningMaterialOperationResult struct {
	OperationID string `json:"operationId"`
	Status      string `json:"status"`
	EntityID    string `json:"entityId"`
	Version     int    `json:"version"`
	Archived    bool   `json:"archived,omitempty"`
}

func (store *LearningMaterialStore) CreateLearningMaterial(input LearningMaterialCreateInput, actor ReviewActor, now time.Time) (LearningMaterialOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateLearningMaterialActor(actor); err != nil {
		return LearningMaterialOperationResult{}, err
	}
	id := strings.ToUpper(strings.TrimSpace(input.ID))
	if !learningMaterialIDPattern.MatchString(id) {
		return LearningMaterialOperationResult{}, practiceError("validation_error", "ID материала должен содержать 3–80 заглавных латинских символов, цифр, дефисов или подчёркиваний.")
	}
	if _, exists := store.items[id]; exists {
		return LearningMaterialOperationResult{}, practiceError("already_exists", "Материал с таким ID уже существует.")
	}
	if !CanActAsAdmin(actor.Role) {
		input.ReviewStatus = "draft"
	}
	item, err := learningMaterialFromInput(input, now)
	if err != nil {
		return LearningMaterialOperationResult{}, err
	}
	item.ID = id
	if err := store.ensureLearningMaterialUnique(item, ""); err != nil {
		return LearningMaterialOperationResult{}, err
	}
	store.items[id] = item
	result := LearningMaterialOperationResult{OperationID: fmt.Sprintf("learning-material-create-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: 1}
	store.appendLearningMaterialAudit(result, "learning_material_created", actor, nil, item, input.Reason, now)
	return result, nil
}

func (store *LearningMaterialStore) UpdateLearningMaterial(id string, input LearningMaterialUpdateInput, actor ReviewActor, now time.Time) (LearningMaterialOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateLearningMaterialActor(actor); err != nil {
		return LearningMaterialOperationResult{}, err
	}
	item, exists := store.items[id]
	if !exists {
		return LearningMaterialOperationResult{}, practiceError("not_found", "Учебный материал не найден.")
	}
	if item.Status == LearningMaterialArchived {
		return LearningMaterialOperationResult{}, practiceError("version_conflict", "Архивный материал нельзя редактировать.")
	}
	if input.ExpectedVersion != item.Version {
		return LearningMaterialOperationResult{}, practiceError("version_conflict", "Материал уже изменён. Обновите данные и повторите действие.")
	}
	if !CanActAsAdmin(actor.Role) {
		input.ReviewStatus = item.ReviewStatus
	}
	create := LearningMaterialCreateInput{
		ID: id, Slug: input.Slug, CourseID: input.CourseID, CourseSlug: input.CourseSlug, CourseTitle: input.CourseTitle,
		Category: input.Category, Title: input.Title, Summary: input.Summary, MaterialType: input.MaterialType,
		Required: input.Required, Position: input.Position, EstimatedMinutes: input.EstimatedMinutes, Tags: input.Tags,
		Content: input.Content, SourceMaterialKey: input.SourceMaterialKey, SourceVersion: input.SourceVersion,
		ReviewStatus: input.ReviewStatus, Reason: input.Reason,
	}
	updated, err := learningMaterialFromInput(create, now)
	if err != nil {
		return LearningMaterialOperationResult{}, err
	}
	updated.ID, updated.Status, updated.Version, updated.CreatedAt = item.ID, item.Status, item.Version, item.CreatedAt
	updated.UpdatedAt = item.UpdatedAt
	updated.MediaFileName = item.MediaFileName
	updated.MediaRelativePath = item.MediaRelativePath
	updated.MediaContentType = item.MediaContentType
	updated.MediaSizeBytes = item.MediaSizeBytes
	updated.MediaDurationSeconds = item.MediaDurationSeconds
	if err := store.ensureLearningMaterialUnique(updated, id); err != nil {
		return LearningMaterialOperationResult{}, err
	}
	if reflect.DeepEqual(item, updated) {
		return LearningMaterialOperationResult{}, practiceError("validation_error", "В материале нет изменений для сохранения.")
	}
	before := item
	updated.Version++
	updated.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	store.items[id] = updated
	result := LearningMaterialOperationResult{OperationID: fmt.Sprintf("learning-material-update-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: updated.Version}
	store.appendLearningMaterialAudit(result, "learning_material_updated", actor, before, updated, input.Reason, now)
	return result, nil
}

func (store *LearningMaterialStore) ArchiveLearningMaterial(id string, input LearningMaterialArchiveInput, actor ReviewActor, now time.Time) (LearningMaterialOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateLearningMaterialActor(actor); err != nil {
		return LearningMaterialOperationResult{}, err
	}
	item, exists := store.items[id]
	if !exists {
		return LearningMaterialOperationResult{}, practiceError("not_found", "Учебный материал не найден.")
	}
	if input.ExpectedVersion != item.Version {
		return LearningMaterialOperationResult{}, practiceError("version_conflict", "Материал уже изменён. Обновите данные и повторите действие.")
	}
	if err := validateLearningMaterialReason(input.Reason); err != nil {
		return LearningMaterialOperationResult{}, err
	}
	if item.Status == LearningMaterialArchived {
		return LearningMaterialOperationResult{}, practiceError("version_conflict", "Материал уже находится в архиве.")
	}
	before := item
	item.Status, item.ReviewStatus = LearningMaterialArchived, "retired"
	item.Version++
	item.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	store.items[id] = item
	result := LearningMaterialOperationResult{OperationID: fmt.Sprintf("learning-material-archive-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: item.Version, Archived: true}
	store.appendLearningMaterialAudit(result, "learning_material_archived", actor, before, item, input.Reason, now)
	return result, nil
}

func learningMaterialFromInput(input LearningMaterialCreateInput, now time.Time) (LearningMaterial, error) {
	if err := validateLearningMaterialReason(input.Reason); err != nil {
		return LearningMaterial{}, err
	}
	slug, courseID, courseSlug := strings.TrimSpace(input.Slug), strings.TrimSpace(input.CourseID), strings.TrimSpace(input.CourseSlug)
	title, courseTitle, category := strings.TrimSpace(input.Title), strings.TrimSpace(input.CourseTitle), strings.TrimSpace(input.Category)
	summary, materialType := strings.TrimSpace(input.Summary), strings.TrimSpace(input.MaterialType)
	sourceKey, sourceVersion, reviewStatus := strings.TrimSpace(input.SourceMaterialKey), strings.TrimSpace(input.SourceVersion), strings.TrimSpace(input.ReviewStatus)
	if !learningMaterialSlugPattern.MatchString(slug) || courseID == "" || !learningMaterialSlugPattern.MatchString(courseSlug) {
		return LearningMaterial{}, practiceError("validation_error", "Проверьте slug материала, ID и slug курса.")
	}
	if title == "" || utf8.RuneCountInString(title) > 200 || courseTitle == "" || category == "" || utf8.RuneCountInString(summary) > 1000 {
		return LearningMaterial{}, practiceError("validation_error", "Название и данные курса обязательны; название — до 200, описание — до 1000 символов.")
	}
	if !learningMaterialTypes[materialType] || (reviewStatus != "draft" && reviewStatus != "reviewed") {
		return LearningMaterial{}, practiceError("validation_error", "Проверьте тип материала и статус проверки.")
	}
	if input.Position < 1 || input.Position > 10000 || input.EstimatedMinutes < 1 || input.EstimatedMinutes > 600 {
		return LearningMaterial{}, practiceError("validation_error", "Позиция должна быть 1–10000, длительность — 1–600 минут.")
	}
	tags := normalizeSkillList(input.Tags)
	content := normalizeSkillList(input.Content)
	if len(tags) > 20 || len(content) < 1 || len(content) > 100 || sourceKey == "" || sourceVersion == "" {
		return LearningMaterial{}, practiceError("validation_error", "Нужны источник и 1–100 содержательных блоков; допускается до 20 тегов.")
	}
	for _, value := range tags {
		if utf8.RuneCountInString(value) > 80 {
			return LearningMaterial{}, practiceError("validation_error", "Тег не должен превышать 80 символов.")
		}
	}
	for _, value := range content {
		if utf8.RuneCountInString(value) > 2000 {
			return LearningMaterial{}, practiceError("validation_error", "Блок текста не должен превышать 2000 символов.")
		}
	}
	timestamp := now.UTC().Format(time.RFC3339Nano)
	return LearningMaterial{Slug: slug, CourseID: courseID, CourseSlug: courseSlug, CourseTitle: courseTitle, Category: category,
		Title: title, Summary: summary, MaterialType: materialType, Required: input.Required, Position: input.Position,
		EstimatedMinutes: input.EstimatedMinutes, Tags: tags, Content: content, SourceMaterialKey: sourceKey,
		SourceVersion: sourceVersion, ReviewStatus: reviewStatus, Status: LearningMaterialActive, Version: 1,
		CreatedAt: timestamp, UpdatedAt: timestamp}, nil
}

func validateLearningMaterialActor(actor ReviewActor) error {
	if actor.ID == "" || actor.Role == "" {
		return practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	if !CanActAsHR(actor.Role) {
		return practiceError("forbidden", "Управлять учебными материалами может только HR.")
	}
	return nil
}

type LearningMaterialPublishInput struct {
	Reason          string `json:"reason"`
	ExpectedVersion int    `json:"expectedVersion"`
}

type LearningMaterialMediaInput struct {
	FileName        string `json:"fileName"`
	RelativePath    string `json:"relativePath"`
	ContentType     string `json:"contentType"`
	SizeBytes       int64  `json:"sizeBytes"`
	DurationSeconds *int   `json:"durationSeconds"`
	Reason          string `json:"reason"`
	ExpectedVersion int    `json:"expectedVersion"`
}

func (store *LearningMaterialStore) SetLearningMaterialMedia(id string, input LearningMaterialMediaInput, actor ReviewActor, now time.Time) (LearningMaterialOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateLearningMaterialActor(actor); err != nil {
		return LearningMaterialOperationResult{}, err
	}
	item, exists := store.items[id]
	if !exists {
		return LearningMaterialOperationResult{}, practiceError("not_found", "Учебный материал не найден.")
	}
	if item.Status == LearningMaterialArchived {
		return LearningMaterialOperationResult{}, practiceError("version_conflict", "Архивный материал нельзя редактировать.")
	}
	if input.ExpectedVersion != item.Version {
		return LearningMaterialOperationResult{}, practiceError("version_conflict", "Материал уже изменён. Обновите данные и повторите действие.")
	}
	if err := validateLearningMaterialReason(input.Reason); err != nil {
		return LearningMaterialOperationResult{}, err
	}
	fileName := strings.TrimSpace(input.FileName)
	relativePath := strings.TrimSpace(input.RelativePath)
	contentType := strings.TrimSpace(input.ContentType)
	if fileName == "" || relativePath == "" || contentType == "" || input.SizeBytes < 1 {
		return LearningMaterialOperationResult{}, practiceError("validation_error", "Укажите файл медиа, путь, тип и размер.")
	}
	if strings.Contains(relativePath, "..") || strings.HasPrefix(relativePath, "/") || strings.HasPrefix(relativePath, "\\") {
		return LearningMaterialOperationResult{}, practiceError("validation_error", "Недопустимый путь к медиафайлу.")
	}
	before := item
	item.MediaFileName = fileName
	item.MediaRelativePath = relativePath
	item.MediaContentType = contentType
	item.MediaSizeBytes = input.SizeBytes
	item.MediaDurationSeconds = input.DurationSeconds
	item.Version++
	item.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	store.items[id] = item
	result := LearningMaterialOperationResult{OperationID: fmt.Sprintf("learning-material-media-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: item.Version}
	store.appendLearningMaterialAudit(result, "learning_material_media_updated", actor, before, item, input.Reason, now)
	return result, nil
}

func (store *LearningMaterialStore) ClearLearningMaterialMedia(id string, input LearningMaterialArchiveInput, actor ReviewActor, now time.Time) (LearningMaterialOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateLearningMaterialActor(actor); err != nil {
		return LearningMaterialOperationResult{}, err
	}
	item, exists := store.items[id]
	if !exists {
		return LearningMaterialOperationResult{}, practiceError("not_found", "Учебный материал не найден.")
	}
	if item.Status == LearningMaterialArchived {
		return LearningMaterialOperationResult{}, practiceError("version_conflict", "Архивный материал нельзя редактировать.")
	}
	if input.ExpectedVersion != item.Version {
		return LearningMaterialOperationResult{}, practiceError("version_conflict", "Материал уже изменён. Обновите данные и повторите действие.")
	}
	if err := validateLearningMaterialReason(input.Reason); err != nil {
		return LearningMaterialOperationResult{}, err
	}
	if item.MediaRelativePath == "" && item.MediaFileName == "" {
		return LearningMaterialOperationResult{}, practiceError("validation_error", "У материала нет загруженного медиа.")
	}
	before := item
	item.MediaFileName = ""
	item.MediaRelativePath = ""
	item.MediaContentType = ""
	item.MediaSizeBytes = 0
	item.MediaDurationSeconds = nil
	item.Version++
	item.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	store.items[id] = item
	result := LearningMaterialOperationResult{OperationID: fmt.Sprintf("learning-material-media-clear-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: item.Version}
	store.appendLearningMaterialAudit(result, "learning_material_media_cleared", actor, before, item, input.Reason, now)
	return result, nil
}

func (store *LearningMaterialStore) PublishLearningMaterial(id string, input LearningMaterialPublishInput, actor ReviewActor, now time.Time) (LearningMaterialOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateAdminActor(actor); err != nil {
		return LearningMaterialOperationResult{}, err
	}
	item, exists := store.items[id]
	if !exists {
		return LearningMaterialOperationResult{}, practiceError("not_found", "Учебный материал не найден.")
	}
	if item.Status == LearningMaterialArchived {
		return LearningMaterialOperationResult{}, practiceError("version_conflict", "Архивный материал нельзя публиковать.")
	}
	if input.ExpectedVersion != item.Version {
		return LearningMaterialOperationResult{}, practiceError("version_conflict", "Материал уже изменён. Обновите данные и повторите действие.")
	}
	if err := validateLearningMaterialReason(input.Reason); err != nil {
		return LearningMaterialOperationResult{}, err
	}
	if item.ReviewStatus == "reviewed" {
		return LearningMaterialOperationResult{}, practiceError("validation_error", "Материал уже опубликован.")
	}
	before := item
	item.ReviewStatus = "reviewed"
	item.Version++
	item.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	store.items[id] = item
	result := LearningMaterialOperationResult{OperationID: fmt.Sprintf("learning-material-publish-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: item.Version}
	store.appendLearningMaterialAudit(result, "learning_material_published", actor, before, item, input.Reason, now)
	return result, nil
}

func validateLearningMaterialReason(reason string) error {
	length := utf8.RuneCountInString(strings.TrimSpace(reason))
	if length < 10 || length > 1000 {
		return practiceError("validation_error", "Основание изменения должно содержать 10–1000 символов.")
	}
	return nil
}

func (store *LearningMaterialStore) ensureLearningMaterialUnique(item LearningMaterial, exceptID string) error {
	for id, current := range store.items {
		if id == exceptID {
			continue
		}
		if current.Slug == item.Slug || current.SourceMaterialKey == item.SourceMaterialKey {
			return practiceError("already_exists", "Slug или ключ источника уже используется другим материалом.")
		}
	}
	return nil
}

func (store *LearningMaterialStore) appendLearningMaterialAudit(result LearningMaterialOperationResult, action string, actor ReviewActor, before, after any, reason string, now time.Time) {
	if store.audit == nil {
		return
	}
	store.audit.AppendAuditEvent(AuditEvent{
		EventID: result.OperationID + "-learning-material", OperationID: result.OperationID,
		EntityType: "learning_material", EntityID: result.EntityID, Action: action,
		Actor:      AuditActor{ID: actor.ID, Role: actor.Role, DisplayName: actor.DisplayName},
		Metadata:   map[string]any{"reason": strings.TrimSpace(reason), "before": before, "after": after},
		OccurredAt: now.UTC().Format(time.RFC3339Nano),
	})
}

func (store *LearningMaterialStore) GetLearningMaterial(id string) (LearningMaterial, bool, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	item, ok := store.items[id]
	return item, ok, nil
}

func DefaultLearningMaterials() []LearningMaterial {
	items := defaultUnicraftLearningMaterials()
	items = append(items, defaultWrappingLearningMaterials()...)
	return append(items, defaultDomainGlossaryLearningMaterials()...)
	/*
		type courseSeed struct {
			id, slug, title, category, sourcePrefix string
			tags                                    []string
			materials                               []struct {
				title   string
				content []string
			}
		}
		seeds := []courseSeed{
			{"COURSE-ORG", "work-organization", "Организация работы оклейщика", "Рабочие процессы", "02-work-organization", []string{"команда", "дисциплина"}, []struct {
				title   string
				content []string
			}{
				{"Производственные обязанности", []string{"Работать по заданию руководителя производства и стандарту качества.", "До начала работ фиксировать дефекты автомобиля.", "После работ вернуть элементы автомобиля в штатное состояние."}},
				{"Организация дня", []string{"До 17:00 зафиксировать готовность незавершённой работы и прогноз завершения.", "Закрытие смены и завершение автомобиля фиксируются раздельно."}},
				{"Принципы и командная работа", []string{"Добросовестность, уважение, открытость, доверие, взаимопомощь и ответственность.", "Общий результат требует понятного распределения ролей."}},
			}},
			{"COURSE-PROBATION", "probation-and-practice", "Апробация и испытательный срок", "Траектория сотрудника", "08-probation", []string{"стажировка", "аттестация"}, []struct {
				title   string
				content []string
			}{
				{"Первый практический день", []string{"Вводная беседа выявляет пробелы в знаниях.", "Практика прямого и фигурного реза выполняется без повреждения ЛКП."}},
				{"Контрольные дни", []string{"Контрольные точки фиксируют плановое и фактическое время.", "Индивидуальный план разбирается с сотрудником."}},
				{"Правила попыток", []string{"Исходная оценка попытки не переписывается.", "Следующий коэффициент назначается только после аттестации."}},
			}},
			{"COURSE-TOOLS", "tools", "Рабочие инструменты", "Оснащение", "03-tools", []string{"инструменты", "СИЗ"}, []struct {
				title   string
				content []string
			}{
				{"Основной комплект", []string{"Ракель, сгон, ножи, съёмники и фен применяются по назначению.", "Использованные лезвия помещаются в безопасный контейнер."}},
				{"Безопасная работа с инструментом", []string{"Опасный инструмент связан с инструктажем и допуском.", "Состояние инструмента проверяется до начала работы."}},
				{"Цифровой учёт", []string{"Фиксируются маркировка, владелец, пользователь, состояние, выдача и возврат.", "Шаблон комплекта версионируется отдельно."}},
			}},
			{"COURSE-SAFETY", "safety", "Техника безопасности и первая помощь", "Обязательный допуск", "04-safety", []string{"безопасность", "первая помощь"}, []struct {
				title   string
				content []string
			}{
				{"Безопасная работа", []string{"Химия хранится в специальной промаркированной таре.", "Нож хранится в чехле и специальном отделении сумки."}},
				{"Алгоритм первой помощи", []string{"Оценить обстановку, сознание и дыхание.", "Вызвать помощь по номеру 103 или 112.", "Контролировать состояние до передачи специалистам."}},
				{"Аптечка", []string{"Комплектация аптечки учитывается по утверждённой версии.", "Медицинские указания публикуются после проверки специалистом."}},
			}},
			{"COURSE-QUALITY", "quality-standards", "Стандарты качества и оценки", "Контроль качества", "05-quality-standards", []string{"качество", "дефекты"}, []struct {
				title   string
				content []string
			}{
				{"Качественная работа", []string{"Соблюдён технологический процесс и при быстром осмотре не видны дефекты.", "Проверка содержит фото, место дефекта и комментарий."}},
				{"Справочник дефектов", []string{"Критерий качества и результат попытки хранятся раздельно.", "Дефекты классифицируются по тяжести."}},
				{"Отметка качества 1–5", []string{"Шкала качества 1–5 не заменяет оценку практики 0–10.", "Финансовые и кадровые решения принимает уполномоченный человек."}},
			}},
			{"COURSE-QUALIFICATION", "qualification-and-mentoring", "Квалификации и внутреннее обучение", "Развитие", "07-qualification", []string{"коэффициенты", "наставничество"}, []struct {
				title   string
				content []string
			}{
				{"Принципы обучения", []string{"Обучение проходит в безопасной среде.", "Наставник показывает алгоритм и помогает разобрать ошибки."}},
				{"Форматы наставничества", []string{"Доступны самообучение, мастер-класс, обучение в паре, аудит и P2P.", "Формат выбирается по цели развития."}},
				{"Переход между коэффициентами", []string{"Учебный прогресс не меняет коэффициент автоматически.", "Переход оформляется после успешной аттестации."}},
			}},
		}
		items := make([]LearningMaterial, 0, 18)
		timestamp := time.Date(2026, 7, 24, 0, 0, 0, 0, time.UTC).Format(time.RFC3339Nano)
		position := 0
		for _, course := range seeds {
			for index, material := range course.materials {
				position++
				sourceKey := course.sourcePrefix + ":" + leftPad3(index+1)
				id := course.id + "-MAT-" + leftPad2(index+1)
				items = append(items, LearningMaterial{
					ID: id, Slug: course.slug + "-" + leftPad2(index+1), CourseID: course.id,
					CourseSlug: course.slug, CourseTitle: course.title, Category: course.category,
					Title: material.title, Summary: material.content[0], MaterialType: "text",
					Required: true, Position: position, EstimatedMinutes: maxInt(5, len(material.content)*3),
					Tags: append([]string(nil), course.tags...), Content: append([]string(nil), material.content...),
					SourceMaterialKey: sourceKey, SourceVersion: LearningMaterialCatalogSource, ReviewStatus: "reviewed",
					Status: LearningMaterialActive, Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp,
				})
			}
		}
		return items
	*/
}

func leftPad2(value int) string { return fmt.Sprintf("%02d", value) }

func leftPad3(value int) string { return fmt.Sprintf("%03d", value) }

func maxInt(left, right int) int {
	if left > right {
		return left
	}
	return right
}
