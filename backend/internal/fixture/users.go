package fixture

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	UserStatusActive  = "active"
	UserStatusBlocked = "blocked"
)

var userIDPattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]{2,63}$`)
var userEmailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

var allowedUserRoles = map[string]bool{
	RoleEmployee: true, RoleMaster: true, RoleHR: true, RoleAdmin: true,
	RoleStudent: true, RoleCurator: true,
}

type UserAccount struct {
	ID               string `json:"id"`
	Email            string `json:"email"`
	Role             string `json:"role"`
	DisplayName      string `json:"displayName"`
	Status           string `json:"status"`
	LinkedEmployeeID string `json:"linkedEmployeeId,omitempty"`
	Version          int    `json:"version"`
	CreatedAt        string `json:"createdAt"`
	UpdatedAt        string `json:"updatedAt"`
}

type UserCreateInput struct {
	ID                string `json:"id"`
	Email             string `json:"email"`
	Role              string `json:"role"`
	DisplayName       string `json:"displayName"`
	LinkedEmployeeID  string `json:"linkedEmployeeId"`
	TemporaryPassword string `json:"temporaryPassword,omitempty"`
	Reason            string `json:"reason"`
}

type UserUpdateInput struct {
	Role             string `json:"role"`
	DisplayName      string `json:"displayName"`
	Status           string `json:"status"`
	LinkedEmployeeID string `json:"linkedEmployeeId"`
	Reason           string `json:"reason"`
	ExpectedVersion  int    `json:"expectedVersion"`
}

type UserListFilter struct {
	Query  string
	Status string
	Role   string
}

type UserOperationResult struct {
	OperationID string `json:"operationId"`
	Status      string `json:"status"`
	EntityID    string `json:"entityId"`
	Version     int    `json:"version"`
}

type UserStore struct {
	mu    sync.RWMutex
	items map[string]UserAccount
	audit AuditRecorder
}

func NewUserStore(audit AuditRecorder) *UserStore {
	return NewUserStoreWithAccounts(DefaultUserAccounts(), audit)
}

// NewUserStoreWithAccounts builds a validated in-memory domain view. Persistent
// adapters use it to reuse the same validation rules inside database transactions.
func NewUserStoreWithAccounts(accounts []UserAccount, audit AuditRecorder) *UserStore {
	items := make(map[string]UserAccount, len(accounts))
	for _, item := range accounts {
		items[item.ID] = item
	}
	return &UserStore{items: items, audit: audit}
}

// DefaultUserAccounts returns a detached copy of the development-only accounts.
func DefaultUserAccounts() []UserAccount {
	timestamp := time.Date(2026, 7, 24, 0, 0, 0, 0, time.UTC).Format(time.RFC3339Nano)
	return []UserAccount{
		{ID: "EMP-011", Email: "employee@wrapper.local", Role: RoleEmployee, DisplayName: "Барский Вячеслав Александрович", Status: UserStatusActive, LinkedEmployeeID: "EMP-011", Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp},
		{ID: "EMP-040", Email: "master@wrapper.local", Role: RoleMaster, DisplayName: "Шабан Денис Александрович", Status: UserStatusActive, LinkedEmployeeID: "EMP-040", Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp},
		{ID: "EMP-036", Email: "curator@wrapper.local", Role: RoleCurator, DisplayName: "Трачум Денис Васильевич", Status: UserStatusActive, LinkedEmployeeID: "EMP-036", Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp},
		{ID: "HR-01", Email: "hr@wrapper.local", Role: RoleHR, DisplayName: "Елена Соколова", Status: UserStatusActive, Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp},
		{ID: "ADMIN-01", Email: "admin@wrapper.local", Role: RoleAdmin, DisplayName: "Администратор", Status: UserStatusActive, Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp},
		{ID: "STUDENT-01", Email: "student@wrapper.local", Role: RoleStudent, DisplayName: "Дмитрий Волков", Status: UserStatusActive, Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp},
	}
}

func (store *UserStore) ListUsers(filter UserListFilter) ([]UserAccount, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	status := strings.TrimSpace(filter.Status)
	role := strings.TrimSpace(filter.Role)
	items := make([]UserAccount, 0, len(store.items))
	for _, item := range store.items {
		if status != "" && item.Status != status {
			continue
		}
		if role != "" && item.Role != role {
			continue
		}
		if query != "" {
			haystack := strings.ToLower(strings.Join([]string{
				item.ID, item.Email, item.DisplayName, item.Role, item.LinkedEmployeeID, item.Status,
			}, " "))
			if !strings.Contains(haystack, query) {
				continue
			}
		}
		items = append(items, item)
	}
	sortUsers(items)
	return items, nil
}

func sortUsers(items []UserAccount) {
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if strings.ToLower(items[i].Email) > strings.ToLower(items[j].Email) {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
}

func (store *UserStore) GetUser(id string) (UserAccount, bool, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	item, ok := store.items[id]
	return item, ok, nil
}

func (store *UserStore) CreateUser(input UserCreateInput, actor ReviewActor, now time.Time) (UserOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateAdminActor(actor); err != nil {
		return UserOperationResult{}, err
	}
	id := strings.TrimSpace(input.ID)
	email := strings.ToLower(strings.TrimSpace(input.Email))
	role := strings.TrimSpace(input.Role)
	displayName := strings.TrimSpace(input.DisplayName)
	linkedEmployeeID := strings.TrimSpace(input.LinkedEmployeeID)
	if err := validateUserReason(input.Reason); err != nil {
		return UserOperationResult{}, err
	}
	if !userIDPattern.MatchString(id) {
		return UserOperationResult{}, practiceError("validation_error", "ID учётной записи должен содержать 3–64 заглавных латинских символов, цифр, дефисов или подчёркиваний.")
	}
	if !userEmailPattern.MatchString(email) {
		return UserOperationResult{}, practiceError("validation_error", "Укажите корректный email.")
	}
	if !allowedUserRoles[role] {
		return UserOperationResult{}, practiceError("validation_error", "Роль учётной записи не поддерживается.")
	}
	if displayName == "" || utf8.RuneCountInString(displayName) > 120 {
		return UserOperationResult{}, practiceError("validation_error", "Отображаемое имя обязательно и не должно превышать 120 символов.")
	}
	if _, exists := store.items[id]; exists {
		return UserOperationResult{}, practiceError("already_exists", "Учётная запись с таким ID уже существует.")
	}
	for _, current := range store.items {
		if strings.EqualFold(current.Email, email) {
			return UserOperationResult{}, practiceError("already_exists", "Email уже используется другой учётной записью.")
		}
	}
	if role == RoleEmployee {
		if linkedEmployeeID == "" {
			return UserOperationResult{}, practiceError("validation_error", "Для сотрудника нужна связь с карточкой сотрудника.")
		}
	} else if linkedEmployeeID != "" && role != RoleMaster && role != RoleCurator {
		return UserOperationResult{}, practiceError("validation_error", "Системные учётки HR и admin не связываются с сотрудником.")
	} else if role == RoleHR || role == RoleAdmin || role == RoleStudent {
		linkedEmployeeID = ""
	}
	timestamp := now.UTC().Format(time.RFC3339Nano)
	item := UserAccount{
		ID: id, Email: email, Role: role, DisplayName: displayName, Status: UserStatusActive,
		LinkedEmployeeID: linkedEmployeeID, Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp,
	}
	store.items[id] = item
	result := UserOperationResult{OperationID: fmt.Sprintf("user-create-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: 1}
	store.appendUserAudit(result, "user_created", actor, nil, item, input.Reason, now)
	return result, nil
}

func (store *UserStore) UpdateUser(id string, input UserUpdateInput, actor ReviewActor, now time.Time) (UserOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateAdminActor(actor); err != nil {
		return UserOperationResult{}, err
	}
	item, exists := store.items[id]
	if !exists {
		return UserOperationResult{}, practiceError("not_found", "Учётная запись не найдена.")
	}
	if input.ExpectedVersion != item.Version {
		return UserOperationResult{}, practiceError("version_conflict", "Учётная запись уже изменена. Обновите данные и повторите действие.")
	}
	if err := validateUserReason(input.Reason); err != nil {
		return UserOperationResult{}, err
	}
	before := item
	role := strings.TrimSpace(input.Role)
	if role != "" {
		if !allowedUserRoles[role] {
			return UserOperationResult{}, practiceError("validation_error", "Роль учётной записи не поддерживается.")
		}
		item.Role = role
	}
	if displayName := strings.TrimSpace(input.DisplayName); displayName != "" {
		if utf8.RuneCountInString(displayName) > 120 {
			return UserOperationResult{}, practiceError("validation_error", "Отображаемое имя не должно превышать 120 символов.")
		}
		item.DisplayName = displayName
	}
	if status := strings.TrimSpace(input.Status); status != "" {
		if status != UserStatusActive && status != UserStatusBlocked {
			return UserOperationResult{}, practiceError("validation_error", "Статус учётной записи должен быть active или blocked.")
		}
		item.Status = status
	}
	linkedEmployeeID := strings.TrimSpace(input.LinkedEmployeeID)
	if item.Role == RoleEmployee {
		if linkedEmployeeID == "" && strings.TrimSpace(item.LinkedEmployeeID) == "" {
			return UserOperationResult{}, practiceError("validation_error", "Для сотрудника нужна связь с карточкой сотрудника.")
		}
		if linkedEmployeeID != "" {
			item.LinkedEmployeeID = linkedEmployeeID
		}
	} else if item.Role == RoleMaster || item.Role == RoleCurator {
		// Master may optionally link to an employee card; empty clears the link.
		item.LinkedEmployeeID = linkedEmployeeID
	} else {
		if linkedEmployeeID != "" {
			return UserOperationResult{}, practiceError("validation_error", "Системные учётки HR и admin не связываются с сотрудником.")
		}
		item.LinkedEmployeeID = ""
	}
	if reflect.DeepEqual(before, item) {
		return UserOperationResult{}, practiceError("validation_error", "В учётной записи нет изменений для сохранения.")
	}
	item.Version++
	item.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	store.items[id] = item
	action := "user_updated"
	if before.Status != item.Status && item.Status == UserStatusBlocked {
		action = "user_blocked"
	} else if before.Status != item.Status && item.Status == UserStatusActive {
		action = "user_unblocked"
	}
	result := UserOperationResult{OperationID: fmt.Sprintf("user-update-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: item.Version}
	store.appendUserAudit(result, action, actor, before, item, input.Reason, now)
	return result, nil
}

func validateAdminActor(actor ReviewActor) error {
	if actor.ID == "" || actor.Role == "" {
		return practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	if !CanActAsAdmin(actor.Role) {
		return practiceError("forbidden", "Управлять учётными записями может только администратор.")
	}
	return nil
}

func validateUserReason(reason string) error {
	length := utf8.RuneCountInString(strings.TrimSpace(reason))
	if length < 10 || length > 1000 {
		return practiceError("validation_error", "Основание изменения должно содержать 10–1000 символов.")
	}
	return nil
}

func (store *UserStore) appendUserAudit(result UserOperationResult, action string, actor ReviewActor, before, after any, reason string, now time.Time) {
	if store.audit == nil {
		return
	}
	store.audit.AppendAuditEvent(AuditEvent{
		EventID: result.OperationID + "-user", OperationID: result.OperationID,
		EntityType: "user_account", EntityID: result.EntityID, Action: action,
		Actor:      AuditActor{ID: actor.ID, Role: actor.Role, DisplayName: actor.DisplayName},
		Metadata:   map[string]any{"reason": strings.TrimSpace(reason), "before": before, "after": after},
		OccurredAt: now.UTC().Format(time.RFC3339Nano),
	})
}
