package fixture

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	NewsStatusActive   = "active"
	NewsStatusArchived = "archived"
)

type NewsItem struct {
	ID        string `json:"id"`
	Date      string `json:"date"`
	Text      string `json:"text"`
	Important bool   `json:"important"`
	Status    string `json:"status"`
	Version   int    `json:"version"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type NewsCreateInput struct {
	Text      string `json:"text"`
	Important bool   `json:"important"`
	Reason    string `json:"reason"`
}

type NewsUpdateInput struct {
	Text            string `json:"text"`
	Important       *bool  `json:"important"`
	Status          string `json:"status"`
	Reason          string `json:"reason"`
	ExpectedVersion int    `json:"expectedVersion"`
}

type NewsOperationResult struct {
	OperationID string `json:"operationId"`
	Status      string `json:"status"`
	EntityID    string `json:"entityId"`
	Version     int    `json:"version"`
	Archived    bool   `json:"archived,omitempty"`
}

type NewsStore struct {
	mu    sync.RWMutex
	items map[string]NewsItem
	audit AuditRecorder
}

func NewNewsStore(audit AuditRecorder) *NewsStore {
	return &NewsStore{items: defaultNewsItems(), audit: audit}
}

func defaultNewsItems() map[string]NewsItem {
	timestamp := time.Date(2026, 7, 24, 0, 0, 0, 0, time.UTC).Format(time.RFC3339Nano)
	seed := []NewsItem{
		{ID: "NEWS-SEED-1", Date: "24.07.2026", Text: "Обновлён стандарт качества оклейки — добавлены примеры дефектов 4 и 5 категории.", Important: true, Status: NewsStatusActive, Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp},
		{ID: "NEWS-SEED-2", Date: "21.07.2026", Text: "В каталог этапов добавлено «Развитие наставничества» для коэффициента 1,15+.", Important: false, Status: NewsStatusActive, Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp},
		{ID: "NEWS-SEED-3", Date: "16.07.2026", Text: "Напоминание: аптечка и средства первой помощи проверяются наставником еженедельно.", Important: true, Status: NewsStatusActive, Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp},
		{ID: "NEWS-SEED-4", Date: "09.07.2026", Text: "Опубликован курс по базе знаний оклейки тонировочной плёнкой.", Important: false, Status: NewsStatusActive, Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp},
		{ID: "NEWS-SEED-5", Date: "02.07.2026", Text: "Обновлена памятка по приёмке автомобиля клиента перед началом работ.", Important: false, Status: NewsStatusActive, Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp},
		{ID: "NEWS-SEED-6", Date: "25.06.2026", Text: "Филиал №2 перешёл на новый график проверки практических заданий.", Important: false, Status: NewsStatusActive, Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp},
	}
	items := make(map[string]NewsItem, len(seed))
	for _, item := range seed {
		items[item.ID] = item
	}
	return items
}

func (store *NewsStore) ListNews(includeArchived bool) ([]NewsItem, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	items := make([]NewsItem, 0, len(store.items))
	for _, item := range store.items {
		if !includeArchived && item.Status == NewsStatusArchived {
			continue
		}
		items = append(items, item)
	}
	sort.SliceStable(items, func(left, right int) bool {
		return items[left].CreatedAt > items[right].CreatedAt
	})
	return items, nil
}

func (store *NewsStore) GetNews(id string) (NewsItem, bool, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	item, ok := store.items[id]
	return item, ok, nil
}

func (store *NewsStore) CreateNews(input NewsCreateInput, actor ReviewActor, now time.Time) (NewsOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateAdminActor(actor); err != nil {
		return NewsOperationResult{}, err
	}
	text := strings.TrimSpace(input.Text)
	if err := validateNewsReason(input.Reason); err != nil {
		return NewsOperationResult{}, err
	}
	if text == "" || utf8.RuneCountInString(text) > 2000 {
		return NewsOperationResult{}, practiceError("validation_error", "Текст новости обязателен и не должен превышать 2000 символов.")
	}
	id := fmt.Sprintf("NEWS-%d", now.UnixNano())
	timestamp := now.UTC().Format(time.RFC3339Nano)
	item := NewsItem{
		ID: id, Date: now.In(time.FixedZone("MSK", 3*3600)).Format("02.01.2006"),
		Text: text, Important: input.Important, Status: NewsStatusActive, Version: 1,
		CreatedAt: timestamp, UpdatedAt: timestamp,
	}
	store.items[id] = item
	result := NewsOperationResult{OperationID: fmt.Sprintf("news-create-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: 1}
	store.appendNewsAudit(result, "news_created", actor, nil, item, input.Reason, now)
	return result, nil
}

func (store *NewsStore) UpdateNews(id string, input NewsUpdateInput, actor ReviewActor, now time.Time) (NewsOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateAdminActor(actor); err != nil {
		return NewsOperationResult{}, err
	}
	item, exists := store.items[id]
	if !exists {
		return NewsOperationResult{}, practiceError("not_found", "Новость не найдена.")
	}
	if input.ExpectedVersion != item.Version {
		return NewsOperationResult{}, practiceError("version_conflict", "Новость уже изменена. Обновите данные и повторите действие.")
	}
	if err := validateNewsReason(input.Reason); err != nil {
		return NewsOperationResult{}, err
	}
	before := item
	if text := strings.TrimSpace(input.Text); text != "" {
		if utf8.RuneCountInString(text) > 2000 {
			return NewsOperationResult{}, practiceError("validation_error", "Текст новости не должен превышать 2000 символов.")
		}
		item.Text = text
	}
	if input.Important != nil {
		item.Important = *input.Important
	}
	archived := false
	restored := false
	if status := strings.TrimSpace(input.Status); status != "" {
		if status != NewsStatusActive && status != NewsStatusArchived {
			return NewsOperationResult{}, practiceError("validation_error", "Статус новости должен быть active или archived.")
		}
		if status == NewsStatusArchived && before.Status != NewsStatusArchived {
			archived = true
		}
		if status == NewsStatusActive && before.Status == NewsStatusArchived {
			restored = true
		}
		item.Status = status
	}
	if reflect.DeepEqual(before, item) {
		return NewsOperationResult{}, practiceError("validation_error", "В новости нет изменений для сохранения.")
	}
	item.Version++
	item.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	store.items[id] = item
	action := "news_updated"
	if archived {
		action = "news_archived"
	} else if restored {
		action = "news_restored"
	}
	result := NewsOperationResult{OperationID: fmt.Sprintf("news-update-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: item.Version, Archived: archived}
	store.appendNewsAudit(result, action, actor, before, item, input.Reason, now)
	return result, nil
}

func validateNewsReason(reason string) error {
	length := utf8.RuneCountInString(strings.TrimSpace(reason))
	if length < 10 || length > 1000 {
		return practiceError("validation_error", "Основание изменения должно содержать 10–1000 символов.")
	}
	return nil
}

func (store *NewsStore) appendNewsAudit(result NewsOperationResult, action string, actor ReviewActor, before, after any, reason string, now time.Time) {
	if store.audit == nil {
		return
	}
	store.audit.AppendAuditEvent(AuditEvent{
		EventID: result.OperationID + "-news", OperationID: result.OperationID,
		EntityType: "news_item", EntityID: result.EntityID, Action: action,
		Actor:      AuditActor{ID: actor.ID, Role: actor.Role, DisplayName: actor.DisplayName},
		Metadata:   map[string]any{"reason": strings.TrimSpace(reason), "before": before, "after": after},
		OccurredAt: now.UTC().Format(time.RFC3339Nano),
	})
}
