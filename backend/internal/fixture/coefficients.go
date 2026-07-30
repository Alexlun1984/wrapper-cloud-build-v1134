package fixture

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const CoefficientCatalogSource = "unicraft-qualification-2026-07-23"

type CoefficientLevel struct {
	ID        string  `json:"id"`
	Value     float64 `json:"value"`
	Label     string  `json:"label"`
	Position  int     `json:"position"`
	SourceRef string  `json:"sourceRef"`
	Version   int     `json:"version"`
	CreatedAt string  `json:"createdAt"`
	UpdatedAt string  `json:"updatedAt"`
}

type CoefficientLabelUpdateInput struct {
	Label           string `json:"label"`
	Reason          string `json:"reason"`
	ExpectedVersion int    `json:"expectedVersion"`
}

type CoefficientOperationResult struct {
	OperationID string `json:"operationId"`
	Status      string `json:"status"`
	EntityID    string `json:"entityId"`
	Version     int    `json:"version"`
}

type CoefficientStore struct {
	mu    sync.RWMutex
	items map[string]CoefficientLevel
	audit *PracticalTaskStore
}

func NewCoefficientStore(audit *PracticalTaskStore) *CoefficientStore {
	return NewCoefficientStoreWithItems(DefaultCoefficientLevels(), audit)
}

func NewCoefficientStoreWithItems(items []CoefficientLevel, audit *PracticalTaskStore) *CoefficientStore {
	values := make(map[string]CoefficientLevel, len(items))
	for _, item := range items {
		values[item.ID] = item
	}
	return &CoefficientStore{items: values, audit: audit}
}

func DefaultCoefficientLevels() []CoefficientLevel {
	now := time.Date(2026, 7, 24, 0, 0, 0, 0, time.UTC).Format(time.RFC3339Nano)
	seeds := []struct {
		id       string
		value    float64
		label    string
		position int
	}{
		{"COEFF-000", 0, "Обучение", 1},
		{"COEFF-100", 1, "Базовый уровень", 2},
		{"COEFF-105", 1.05, "Начальный уровень", 3},
		{"COEFF-110", 1.1, "Начальный уровень", 4},
		{"COEFF-115", 1.15, "Мастер оклейки", 5},
		{"COEFF-120", 1.2, "Гуру оклейки", 6},
	}
	items := make([]CoefficientLevel, 0, len(seeds))
	for _, seed := range seeds {
		items = append(items, CoefficientLevel{
			ID: seed.id, Value: seed.value, Label: seed.label, Position: seed.position,
			SourceRef: CoefficientCatalogSource, Version: 1, CreatedAt: now, UpdatedAt: now,
		})
	}
	return items
}

func (store *CoefficientStore) ListCoefficientLevels() ([]CoefficientLevel, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	items := make([]CoefficientLevel, 0, len(store.items))
	for _, item := range store.items {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Position < items[j].Position })
	return items, nil
}

func (store *CoefficientStore) GetCoefficientLevel(id string) (CoefficientLevel, bool, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	item, ok := store.items[id]
	return item, ok, nil
}

func (store *CoefficientStore) UpdateCoefficientLabel(id string, input CoefficientLabelUpdateInput, actor ReviewActor, now time.Time) (CoefficientOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if actor.ID == "" || actor.Role == "" {
		return CoefficientOperationResult{}, practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	if !CanActAsHR(actor.Role) {
		return CoefficientOperationResult{}, practiceError("forbidden", "Редактировать названия коэффициентов может только HR.")
	}
	item, ok := store.items[id]
	if !ok {
		return CoefficientOperationResult{}, practiceError("not_found", "Коэффициент не найден.")
	}
	if input.ExpectedVersion != item.Version {
		return CoefficientOperationResult{}, practiceError("version_conflict", "Коэффициент был изменён. Обновите данные и повторите действие.")
	}
	label := strings.TrimSpace(input.Label)
	reason := strings.TrimSpace(input.Reason)
	if label == "" || utf8.RuneCountInString(label) > 120 {
		return CoefficientOperationResult{}, practiceError("validation_error", "Название обязательно и не должно превышать 120 символов.")
	}
	if utf8.RuneCountInString(reason) < minimumReasonLength || utf8.RuneCountInString(reason) > 1000 {
		return CoefficientOperationResult{}, practiceError("validation_error", "Основание изменения должно содержать 10–1000 символов.")
	}
	if label == item.Label {
		return CoefficientOperationResult{}, practiceError("validation_error", "Новое название совпадает с текущим.")
	}
	before := item
	item.Label = label
	item.Version++
	item.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	store.items[id] = item
	result := CoefficientOperationResult{
		OperationID: fmt.Sprintf("coefficient-label-update-%d", now.UnixNano()),
		Status:      "completed", EntityID: id, Version: item.Version,
	}
	if store.audit != nil {
		store.audit.AppendAuditEvent(AuditEvent{
			EventID: result.OperationID + "-coefficient", OperationID: result.OperationID,
			EntityType: "coefficient_level", EntityID: id, Action: "coefficient_label_updated",
			Actor:      AuditActor{ID: actor.ID, Role: actor.Role, DisplayName: actor.DisplayName},
			OccurredAt: now.UTC().Format(time.RFC3339Nano),
			Metadata:   map[string]any{"reason": reason, "before": before, "after": item},
		})
	}
	return result, nil
}
