package fixture

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	PracticeRequestStatusOpen      = "open"
	PracticeRequestStatusFulfilled = "fulfilled"
	PracticeRequestStatusDeclined  = "declined"
)

var practiceRequestStatusLabels = map[string]string{
	PracticeRequestStatusOpen:      "Открыт",
	PracticeRequestStatusFulfilled: "Выполнен",
	PracticeRequestStatusDeclined:  "Отклонён",
}

// PracticeRequestFilter narrows the practice-request board to one context.
type PracticeRequestFilter struct {
	Status        string
	EmployeeID    string
	RequestedByID string
}

// PracticeRequestSummary counts requests by resolution outcome.
type PracticeRequestSummary struct {
	Total     int `json:"total"`
	Open      int `json:"open"`
	Fulfilled int `json:"fulfilled"`
	Declined  int `json:"declined"`
}

// PracticeRequestInput is what a master submits to ask HR for a practice slot.
type PracticeRequestInput struct {
	KitCode string `json:"kitCode"`
	Title   string `json:"title"`
	Reason  string `json:"reason"`
}

// PracticeRequestDeclineInput records why an open request was closed without a task.
type PracticeRequestDeclineInput struct {
	Reason string `json:"reason"`
}

// PracticeRequestOperationResult is the write-endpoint envelope for request lifecycle actions.
type PracticeRequestOperationResult struct {
	OperationID string `json:"operationId"`
	Status      string `json:"status"`
	EntityID    string `json:"entityId"`
	Version     int    `json:"version"`
}

// PracticeRequest is a master's ask for HR to schedule a practice opportunity.
type PracticeRequest struct {
	ID              string       `json:"id"`
	Employee        TaskEmployee `json:"employee"`
	KitCode         string       `json:"kitCode"`
	Title           string       `json:"title"`
	Reason          string       `json:"reason"`
	Status          string       `json:"status"`
	StatusLabel     string       `json:"statusLabel"`
	RequestedBy     ReviewActor  `json:"requestedBy"`
	CreatedAt       string       `json:"createdAt"`
	UpdatedAt       string       `json:"updatedAt"`
	ResolvedAt      string       `json:"resolvedAt,omitempty"`
	ResolvedBy      *ReviewActor `json:"resolvedBy,omitempty"`
	ResolutionNote  string       `json:"resolutionNote,omitempty"`
	FulfilledTaskID string       `json:"fulfilledTaskId,omitempty"`
	Version         int          `json:"version"`
}

// PracticeRequestStore is a concurrency-safe in-memory board of practice requests.
type PracticeRequestStore struct {
	mu         sync.RWMutex
	items      []*PracticeRequest
	byID       map[string]int
	byEmployee map[string][]int
}

// NewEmptyPracticeRequestStore creates a board with no open requests yet.
func NewEmptyPracticeRequestStore() *PracticeRequestStore {
	return &PracticeRequestStore{
		items:      make([]*PracticeRequest, 0),
		byID:       make(map[string]int),
		byEmployee: make(map[string][]int),
	}
}

func (store *PracticeRequestStore) appendLocked(item *PracticeRequest) {
	index := len(store.items)
	store.items = append(store.items, item)
	store.byID[item.ID] = index
	store.byEmployee[item.Employee.ID] = append(store.byEmployee[item.Employee.ID], index)
}

// Get returns a defensive copy of one request DTO.
func (store *PracticeRequestStore) Get(id string) (json.RawMessage, bool) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	index, exists := store.byID[id]
	if !exists {
		return nil, false
	}
	payload, err := json.Marshal(store.items[index])
	if err != nil {
		return nil, false
	}
	return payload, true
}

// GetPracticeRequest implements the practice-request repository used by HTTP handlers.
func (store *PracticeRequestStore) GetPracticeRequest(id string) (json.RawMessage, bool, error) {
	payload, ok := store.Get(id)
	return payload, ok, nil
}

// ListPracticeRequests returns board rows and counters within the selected context.
func (store *PracticeRequestStore) ListPracticeRequests(filter PracticeRequestFilter) ([]json.RawMessage, PracticeRequestSummary, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()

	status := strings.ToLower(strings.TrimSpace(filter.Status))
	employeeID := strings.TrimSpace(filter.EmployeeID)
	requestedByID := strings.TrimSpace(filter.RequestedByID)

	contextItems := make([]*PracticeRequest, 0, len(store.items))
	for _, item := range store.items {
		if employeeID != "" && item.Employee.ID != employeeID {
			continue
		}
		if requestedByID != "" && item.RequestedBy.ID != requestedByID {
			continue
		}
		contextItems = append(contextItems, item)
	}

	summary := PracticeRequestSummary{Total: len(contextItems)}
	for _, item := range contextItems {
		switch item.Status {
		case PracticeRequestStatusFulfilled:
			summary.Fulfilled++
		case PracticeRequestStatusDeclined:
			summary.Declined++
		default:
			summary.Open++
		}
	}

	sort.SliceStable(contextItems, func(left, right int) bool {
		if contextItems[left].CreatedAt == contextItems[right].CreatedAt {
			return contextItems[left].ID > contextItems[right].ID
		}
		return contextItems[left].CreatedAt > contextItems[right].CreatedAt
	})

	items := make([]json.RawMessage, 0, len(contextItems))
	for _, item := range contextItems {
		if status != "" && status != "all" && item.Status != status {
			continue
		}
		payload, err := json.Marshal(item)
		if err != nil {
			return nil, PracticeRequestSummary{}, fmt.Errorf("encode practice request %q: %w", item.ID, err)
		}
		items = append(items, payload)
	}
	return items, summary, nil
}

// create appends a new open request for the given employee.
func (store *PracticeRequestStore) create(employee TaskEmployee, input PracticeRequestInput, actor ReviewActor, now time.Time) (*PracticeRequest, error) {
	title := strings.TrimSpace(input.Title)
	kitCode := strings.TrimSpace(input.KitCode)
	reason := strings.TrimSpace(input.Reason)
	if title == "" || kitCode == "" || reason == "" {
		return nil, practiceError("validation_error", "Название, комплект и причина запроса обязательны.")
	}

	store.mu.Lock()
	defer store.mu.Unlock()

	id := fmt.Sprintf("PR-%d", now.UnixNano())
	if _, exists := store.byID[id]; exists {
		return nil, practiceError("already_exists", "Не удалось создать уникальный идентификатор запроса. Повторите действие.")
	}
	timestamp := now.UTC().Format(time.RFC3339Nano)
	item := &PracticeRequest{
		ID: id, Employee: employee, KitCode: kitCode, Title: title, Reason: reason,
		Status: PracticeRequestStatusOpen, StatusLabel: practiceRequestStatusLabels[PracticeRequestStatusOpen],
		RequestedBy: actor, CreatedAt: timestamp, UpdatedAt: timestamp, Version: 1,
	}
	store.appendLocked(item)
	return item, nil
}

// resolve closes an open request as either fulfilled or declined.
func (store *PracticeRequestStore) resolve(id, status, note, fulfilledTaskID string, resolvedBy ReviewActor, now time.Time) (*PracticeRequest, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	index, exists := store.byID[id]
	if !exists {
		return nil, practiceError("not_found", fmt.Sprintf("practice request %q not found", id))
	}
	item := store.items[index]
	if item.Status != PracticeRequestStatusOpen {
		return nil, practiceError("version_conflict", "Запрос уже обработан.")
	}
	timestamp := now.UTC().Format(time.RFC3339Nano)
	item.Status = status
	item.StatusLabel = practiceRequestStatusLabels[status]
	item.ResolvedAt = timestamp
	resolvedByCopy := resolvedBy
	item.ResolvedBy = &resolvedByCopy
	item.ResolutionNote = note
	item.FulfilledTaskID = fulfilledTaskID
	item.UpdatedAt = timestamp
	item.Version++
	return item, nil
}
