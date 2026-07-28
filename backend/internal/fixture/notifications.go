package fixture

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

type Notification struct {
	ID         string      `json:"id"`
	EmployeeID string      `json:"employeeId"`
	Text       string      `json:"text"`
	Href       string      `json:"href"`
	Author     ReviewActor `json:"author"`
	CreatedAt  string      `json:"createdAt"`
}

type NotificationCreateInput struct {
	Text string `json:"text"`
}

type NotificationStore struct {
	mu    sync.RWMutex
	items []Notification
}

func NewNotificationStore() *NotificationStore {
	return &NotificationStore{items: make([]Notification, 0)}
}

func (store *NotificationStore) ListNotifications(employeeID string) ([]Notification, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	items := make([]Notification, 0)
	for index := len(store.items) - 1; index >= 0; index-- {
		if store.items[index].EmployeeID == employeeID {
			items = append(items, store.items[index])
		}
	}
	return items, nil
}

func (store *NotificationStore) CreateNotification(employeeID string, input NotificationCreateInput, actor ReviewActor, now time.Time) (Notification, error) {
	if actor.Role != "hr" && actor.Role != "admin" {
		return Notification{}, practiceError("forbidden", "Отправлять уведомления сотрудникам могут только HR и администратор.")
	}
	text := strings.TrimSpace(input.Text)
	if employeeID == "" {
		return Notification{}, practiceError("validation_error", "Не указан сотрудник-получатель.")
	}
	if len([]rune(text)) < 3 || len([]rune(text)) > 500 {
		return Notification{}, practiceError("validation_error", "Текст уведомления должен содержать от 3 до 500 символов.")
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	item := Notification{
		ID:         fmt.Sprintf("NOTIFICATION-%06d", len(store.items)+1),
		EmployeeID: employeeID,
		Text:       text,
		Href:       "/my-stage",
		Author:     actor,
		CreatedAt:  now.UTC().Format(time.RFC3339Nano),
	}
	store.items = append(store.items, item)
	return item, nil
}
