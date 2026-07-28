package fixture

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	StageCatalogActive   = "active"
	StageCatalogInactive = "inactive"
	StageCatalogArchived = "archived"
)

var stageIDPattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]{2,63}$`)

type DevelopmentStage struct {
	ID           string `json:"id"`
	Code         string `json:"code"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	Position     int    `json:"position"`
	DurationDays int    `json:"durationDays"`
	Status       string `json:"status"`
	Version      int    `json:"version"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
}

type StageCreateInput struct {
	ID           string `json:"id"`
	Code         string `json:"code"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	Position     int    `json:"position"`
	DurationDays int    `json:"durationDays"`
	Reason       string `json:"reason"`
}

type StageUpdateInput struct {
	Title           string `json:"title"`
	Description     string `json:"description"`
	Position        int    `json:"position"`
	DurationDays    int    `json:"durationDays"`
	Status          string `json:"status"`
	Reason          string `json:"reason"`
	ExpectedVersion int    `json:"expectedVersion"`
}

type StageArchiveInput struct {
	Reason          string `json:"reason"`
	ExpectedVersion int    `json:"expectedVersion"`
}

type StageOperationResult struct {
	OperationID string `json:"operationId"`
	Status      string `json:"status"`
	EntityID    string `json:"entityId"`
	Version     int    `json:"version"`
	Archived    bool   `json:"archived,omitempty"`
}

type StageStore struct {
	mu        sync.RWMutex
	stages    map[string]DevelopmentStage
	employees *EmployeeStore
	audit     *PracticalTaskStore
}

func NewStageStore(employees *EmployeeStore, audit *PracticalTaskStore) *StageStore {
	now := time.Date(2026, 7, 24, 0, 0, 0, 0, time.UTC).Format(time.RFC3339Nano)
	items := []DevelopmentStage{
		{ID: "STAGE-ONBOARDING", Code: "ONBOARDING", Title: "Организационный онбординг", Description: "Введение в правила, безопасность и процессы студии.", Position: 1, DurationDays: 7, Status: StageCatalogActive, Version: 1, CreatedAt: now, UpdatedAt: now},
		{ID: "STAGE-ADAPTATION", Code: "ADAPTATION", Title: "Первый месяц адаптации", Description: "Базовое обучение и практика под контролем наставника.", Position: 2, DurationDays: 30, Status: StageCatalogActive, Version: 1, CreatedAt: now, UpdatedAt: now},
		{ID: "STAGE-K21", Code: "K2.1", Title: "Подтверждение K2.1", Description: "Подтверждение базовых операций и качества.", Position: 3, DurationDays: 30, Status: StageCatalogActive, Version: 1, CreatedAt: now, UpdatedAt: now},
		{ID: "STAGE-K31", Code: "K3.1", Title: "Подтверждение K3.1", Description: "Подтверждение сложных операций на целом элементе.", Position: 4, DurationDays: 45, Status: StageCatalogActive, Version: 1, CreatedAt: now, UpdatedAt: now},
		{ID: "STAGE-MENTORING", Code: "MENTORING", Title: "Развитие наставничества", Description: "Развитие навыков обратной связи и наставничества.", Position: 5, DurationDays: 60, Status: StageCatalogActive, Version: 1, CreatedAt: now, UpdatedAt: now},
	}
	stages := make(map[string]DevelopmentStage, len(items))
	for _, item := range items {
		stages[item.ID] = item
	}
	return &StageStore{stages: stages, employees: employees, audit: audit}
}

func NewStageStoreWithItems(items []DevelopmentStage) *StageStore {
	stages := make(map[string]DevelopmentStage, len(items))
	for _, item := range items {
		stages[item.ID] = item
	}
	return &StageStore{stages: stages}
}

func (store *StageStore) ListStages(includeArchived bool) ([]DevelopmentStage, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	items := make([]DevelopmentStage, 0, len(store.stages))
	for _, stage := range store.stages {
		if !includeArchived && stage.Status == StageCatalogArchived {
			continue
		}
		items = append(items, stage)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Position == items[j].Position {
			return items[i].ID < items[j].ID
		}
		return items[i].Position < items[j].Position
	})
	return items, nil
}

func (store *StageStore) GetStage(id string) (DevelopmentStage, bool, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	stage, ok := store.stages[id]
	return stage, ok, nil
}

func (store *StageStore) CreateStage(input StageCreateInput, actor ReviewActor, now time.Time) (StageOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateStageActor(actor); err != nil {
		return StageOperationResult{}, err
	}
	id := strings.ToUpper(strings.TrimSpace(input.ID))
	code := strings.ToUpper(strings.TrimSpace(input.Code))
	title := strings.TrimSpace(input.Title)
	description := strings.TrimSpace(input.Description)
	reason := strings.TrimSpace(input.Reason)
	if !stageIDPattern.MatchString(id) || code == "" {
		return StageOperationResult{}, practiceError("validation_error", "ID и код этапа обязательны; ID содержит 3–64 заглавных латинских символа, цифры, дефис или подчёркивание.")
	}
	if _, exists := store.stages[id]; exists {
		return StageOperationResult{}, practiceError("already_exists", "Этап с таким ID уже существует.")
	}
	for _, stage := range store.stages {
		if strings.EqualFold(stage.Code, code) {
			return StageOperationResult{}, practiceError("already_exists", "Этап с таким кодом уже существует.")
		}
	}
	if err := validateStageFields(title, description, input.Position, input.DurationDays, reason); err != nil {
		return StageOperationResult{}, err
	}
	timestamp := now.UTC().Format(time.RFC3339Nano)
	stage := DevelopmentStage{
		ID: id, Code: code, Title: title, Description: description,
		Position: input.Position, DurationDays: input.DurationDays,
		Status: StageCatalogActive, Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp,
	}
	store.stages[id] = stage
	result := StageOperationResult{OperationID: fmt.Sprintf("stage-create-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: 1}
	store.appendAudit(result, "stage_created", actor, nil, stage, reason, now)
	return result, nil
}

func (store *StageStore) UpdateStage(id string, input StageUpdateInput, actor ReviewActor, now time.Time) (StageOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateStageActor(actor); err != nil {
		return StageOperationResult{}, err
	}
	stage, exists := store.stages[id]
	if !exists {
		return StageOperationResult{}, practiceError("not_found", fmt.Sprintf("stage %q not found", id))
	}
	if stage.Status == StageCatalogArchived {
		return StageOperationResult{}, practiceError("version_conflict", "Архивный этап нельзя редактировать.")
	}
	if input.ExpectedVersion != stage.Version {
		return StageOperationResult{}, practiceError("version_conflict", "Этап был изменён. Обновите данные и повторите действие.")
	}
	status := strings.TrimSpace(input.Status)
	if status != StageCatalogActive && status != StageCatalogInactive {
		return StageOperationResult{}, practiceError("validation_error", "Статус этапа должен быть active или inactive.")
	}
	if err := validateStageFields(strings.TrimSpace(input.Title), strings.TrimSpace(input.Description), input.Position, input.DurationDays, strings.TrimSpace(input.Reason)); err != nil {
		return StageOperationResult{}, err
	}
	before := stage
	stage.Title = strings.TrimSpace(input.Title)
	stage.Description = strings.TrimSpace(input.Description)
	stage.Position = input.Position
	stage.DurationDays = input.DurationDays
	stage.Status = status
	if before.Title == stage.Title && before.Description == stage.Description && before.Position == stage.Position && before.DurationDays == stage.DurationDays && before.Status == stage.Status {
		return StageOperationResult{}, practiceError("validation_error", "В этапе нет изменений для сохранения.")
	}
	stage.Version++
	stage.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	store.stages[id] = stage
	result := StageOperationResult{OperationID: fmt.Sprintf("stage-update-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: stage.Version}
	store.appendAudit(result, "stage_updated", actor, before, stage, input.Reason, now)
	return result, nil
}

func (store *StageStore) ArchiveStage(id string, input StageArchiveInput, actor ReviewActor, now time.Time) (StageOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateStageActor(actor); err != nil {
		return StageOperationResult{}, err
	}
	stage, exists := store.stages[id]
	if !exists {
		return StageOperationResult{}, practiceError("not_found", fmt.Sprintf("stage %q not found", id))
	}
	if input.ExpectedVersion != stage.Version {
		return StageOperationResult{}, practiceError("version_conflict", "Этап был изменён. Обновите данные и повторите действие.")
	}
	reason := strings.TrimSpace(input.Reason)
	if utf8.RuneCountInString(reason) < minimumReasonLength {
		return StageOperationResult{}, practiceError("validation_error", "Укажите основание архивирования не короче 10 символов.")
	}
	if store.stageInUse(stage) {
		return StageOperationResult{}, practiceError("stage_in_use", "Этап используется в карточках сотрудников и не может быть архивирован.")
	}
	if stage.Status == StageCatalogArchived {
		return StageOperationResult{}, practiceError("version_conflict", "Этап уже находится в архиве.")
	}
	before := stage
	stage.Status = StageCatalogArchived
	stage.Version++
	stage.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	store.stages[id] = stage
	result := StageOperationResult{OperationID: fmt.Sprintf("stage-archive-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: stage.Version, Archived: true}
	store.appendAudit(result, "stage_archived", actor, before, stage, reason, now)
	return result, nil
}

func validateStageActor(actor ReviewActor) error {
	if actor.ID == "" || actor.Role == "" {
		return practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	if !CanActAsHR(actor.Role) {
		return practiceError("forbidden", "Управлять справочником этапов может только HR.")
	}
	return nil
}

func validateStageFields(title, description string, position, durationDays int, reason string) error {
	if title == "" || utf8.RuneCountInString(title) > 200 {
		return practiceError("validation_error", "Название этапа обязательно и не должно превышать 200 символов.")
	}
	if utf8.RuneCountInString(description) > 2000 {
		return practiceError("validation_error", "Описание этапа не должно превышать 2000 символов.")
	}
	if position < 1 || position > 1000 || durationDays < 1 || durationDays > 3650 {
		return practiceError("validation_error", "Позиция должна быть 1–1000, длительность — 1–3650 дней.")
	}
	if utf8.RuneCountInString(reason) < minimumReasonLength || utf8.RuneCountInString(reason) > 1000 {
		return practiceError("validation_error", "Основание изменения должно содержать 10–1000 символов.")
	}
	return nil
}

func (store *StageStore) stageInUse(stage DevelopmentStage) bool {
	if store.employees == nil {
		return false
	}
	items, err := store.employees.List(EmployeeFilter{Scope: "all"})
	if err != nil {
		return false
	}
	for _, raw := range items {
		var document struct {
			Stage struct {
				ID    string `json:"id"`
				Title string `json:"title"`
			} `json:"stage"`
		}
		if json.Unmarshal(raw, &document) == nil && (document.Stage.ID == stage.ID || document.Stage.Title == stage.Title) {
			return true
		}
	}
	return false
}

func (store *StageStore) appendAudit(result StageOperationResult, action string, actor ReviewActor, before, after any, reason string, now time.Time) {
	if store.audit == nil {
		return
	}
	store.audit.AppendAuditEvent(AuditEvent{
		EventID: result.OperationID + "-stage", OperationID: result.OperationID,
		EntityType: "development_stage", EntityID: result.EntityID, Action: action,
		Actor:      AuditActor{ID: actor.ID, Role: actor.Role, DisplayName: actor.DisplayName},
		OccurredAt: now.UTC().Format(time.RFC3339Nano),
		Metadata:   map[string]any{"reason": strings.TrimSpace(reason), "before": before, "after": after},
	})
}
