package fixture

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	RegistrationStatusPending  = "pending"
	RegistrationStatusApproved = "approved"
	RegistrationStatusRejected = "rejected"
)

var registrationPhonePattern = regexp.MustCompile(`^[0-9+() -]{0,32}$`)

// RegistrationRequest is the public pre-hire application. PasswordHash is
// intentionally private and can never be serialized by API list endpoints.
type RegistrationRequest struct {
	ID             string `json:"id"`
	Email          string `json:"email"`
	FullName       string `json:"fullName"`
	Phone          string `json:"phone,omitempty"`
	Status         string `json:"status"`
	RejectReason   string `json:"rejectReason,omitempty"`
	StudentMessage string `json:"studentMessage,omitempty"`
	CuratorID      string `json:"curatorId,omitempty"`
	CuratorName    string `json:"curatorName,omitempty"`
	CreatedAt      string `json:"createdAt"`
	DecidedAt      string `json:"decidedAt,omitempty"`
	DecidedBy      string `json:"decidedBy,omitempty"`
	RetryAllowed   bool   `json:"retryAllowed"`
	passwordHash   string
}

type RegistrationCreateInput struct {
	Email    string `json:"email"`
	FullName string `json:"fullName"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

type RegistrationDecisionInput struct {
	CuratorID      string `json:"curatorId"`
	CuratorName    string `json:"curatorName"`
	Reason         string `json:"reason"`
	StudentMessage string `json:"studentMessage"`
}

type RegistrationOperationResult struct {
	OperationID string `json:"operationId"`
	Status      string `json:"status"`
	EntityID    string `json:"entityId"`
}

type RegistrationStore struct {
	mu       sync.RWMutex
	items    map[string]RegistrationRequest
	seq      int
	students StudentWorkflowAdapter
	audit    AuditRecorder
}

// StudentWorkflowAdapter is the narrow dependency needed to enroll an
// approved registration without coupling the registration domain to HTTP.
type StudentWorkflowAdapter interface {
	CreateStudent(input StudentCreateInput, actor ReviewActor, now time.Time) (StudentOperationResult, error)
}

func NewRegistrationStore(students StudentWorkflowAdapter, audit AuditRecorder) *RegistrationStore {
	return &RegistrationStore{items: map[string]RegistrationRequest{}, students: students, audit: audit}
}

func (store *RegistrationStore) ListRegistrations(status string) ([]RegistrationRequest, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	items := make([]RegistrationRequest, 0, len(store.items))
	for _, item := range store.items {
		if status == "" || item.Status == status {
			items = append(items, item)
		}
	}
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if items[i].CreatedAt > items[j].CreatedAt {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
	return items, nil
}

func (store *RegistrationStore) CreateRegistration(input RegistrationCreateInput, now time.Time) (RegistrationOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	email := strings.ToLower(strings.TrimSpace(input.Email))
	fullName := strings.TrimSpace(input.FullName)
	phone := strings.TrimSpace(input.Phone)
	if !studentEmailPattern.MatchString(email) {
		return RegistrationOperationResult{}, practiceError("validation_error", "Укажите корректный email.")
	}
	if fullName == "" || utf8.RuneCountInString(fullName) > 120 {
		return RegistrationOperationResult{}, practiceError("validation_error", "ФИО обязательно и не должно превышать 120 символов.")
	}
	if !registrationPhonePattern.MatchString(phone) {
		return RegistrationOperationResult{}, practiceError("validation_error", "Телефон содержит недопустимые символы.")
	}
	if !validStudentPassword(input.Password) {
		return RegistrationOperationResult{}, practiceError("validation_error", "Пароль должен содержать не менее 8 символов, буквы и цифры.")
	}
	for _, current := range store.items {
		if strings.EqualFold(current.Email, email) && !(current.Status == RegistrationStatusRejected && current.RetryAllowed) {
			return RegistrationOperationResult{}, practiceError("already_exists", "Заявка или учётная запись с таким email уже существует.")
		}
	}
	store.seq++
	id := fmt.Sprintf("REG-%06d", store.seq)
	timestamp := now.UTC().Format(time.RFC3339Nano)
	hash := sha256.Sum256([]byte(input.Password))
	item := RegistrationRequest{
		ID: id, Email: email, FullName: fullName, Phone: phone,
		Status: RegistrationStatusPending, CreatedAt: timestamp,
		passwordHash: hex.EncodeToString(hash[:]),
	}
	store.items[id] = item
	result := RegistrationOperationResult{OperationID: fmt.Sprintf("registration-create-%d", now.UnixNano()), Status: RegistrationStatusPending, EntityID: id}
	store.appendAudit(result.OperationID, "registration_submitted", ReviewActor{ID: id, Role: RoleStudent, DisplayName: fullName}, nil, item, now)
	return result, nil
}

func validStudentPassword(password string) bool {
	if utf8.RuneCountInString(password) < 8 || utf8.RuneCountInString(password) > 256 {
		return false
	}
	var letter, digit bool
	for _, value := range password {
		letter = letter || unicode.IsLetter(value)
		digit = digit || unicode.IsDigit(value)
	}
	return letter && digit
}

func (store *RegistrationStore) ApproveRegistration(id string, input RegistrationDecisionInput, actor ReviewActor, now time.Time) (RegistrationOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if !CanActAsHR(actor.Role) {
		return RegistrationOperationResult{}, practiceError("forbidden", "Одобрять регистрацию может только HR или администратор.")
	}
	item, ok := store.items[id]
	if !ok {
		return RegistrationOperationResult{}, practiceError("not_found", "Заявка не найдена.")
	}
	if item.Status == RegistrationStatusApproved {
		return RegistrationOperationResult{OperationID: "registration-already-approved", Status: item.Status, EntityID: id}, nil
	}
	if item.Status != RegistrationStatusPending {
		return RegistrationOperationResult{}, practiceError("validation_error", "Одобрить можно только ожидающую заявку.")
	}
	curatorID, curatorName := strings.TrimSpace(input.CuratorID), strings.TrimSpace(input.CuratorName)
	if curatorID == "" || curatorName == "" {
		return RegistrationOperationResult{}, practiceError("validation_error", "При одобрении обязательно назначьте куратора.")
	}
	studentID := "STUDENT-" + strings.TrimPrefix(id, "REG-")
	if _, err := store.students.CreateStudent(StudentCreateInput{
		ID: studentID, FullName: item.FullName, Email: item.Email, Phone: item.Phone,
		CuratorID: curatorID, CuratorName: curatorName,
	}, actor, now); err != nil {
		return RegistrationOperationResult{}, err
	}
	before := item
	item.Status = RegistrationStatusApproved
	item.CuratorID, item.CuratorName = curatorID, curatorName
	item.DecidedAt, item.DecidedBy = now.UTC().Format(time.RFC3339Nano), actor.ID
	store.items[id] = item
	result := RegistrationOperationResult{OperationID: fmt.Sprintf("registration-approve-%d", now.UnixNano()), Status: item.Status, EntityID: id}
	store.appendAudit(result.OperationID, "registration_approved", actor, before, item, now)
	return result, nil
}

func (store *RegistrationStore) RejectRegistration(id string, input RegistrationDecisionInput, actor ReviewActor, now time.Time) (RegistrationOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if !CanActAsHR(actor.Role) {
		return RegistrationOperationResult{}, practiceError("forbidden", "Отклонять регистрацию может только HR или администратор.")
	}
	item, ok := store.items[id]
	if !ok {
		return RegistrationOperationResult{}, practiceError("not_found", "Заявка не найдена.")
	}
	if item.Status != RegistrationStatusPending {
		return RegistrationOperationResult{}, practiceError("validation_error", "Отклонить можно только ожидающую заявку.")
	}
	reason := strings.TrimSpace(input.Reason)
	if reason == "" || utf8.RuneCountInString(reason) > 1000 {
		return RegistrationOperationResult{}, practiceError("validation_error", "Внутренняя причина отказа обязательна и не должна превышать 1000 символов.")
	}
	before := item
	item.Status = RegistrationStatusRejected
	item.RejectReason = reason
	item.StudentMessage = strings.TrimSpace(input.StudentMessage)
	item.DecidedAt, item.DecidedBy = now.UTC().Format(time.RFC3339Nano), actor.ID
	store.items[id] = item
	result := RegistrationOperationResult{OperationID: fmt.Sprintf("registration-reject-%d", now.UnixNano()), Status: item.Status, EntityID: id}
	store.appendAudit(result.OperationID, "registration_rejected", actor, before, item, now)
	return result, nil
}

func (store *RegistrationStore) AllowRetry(id string, actor ReviewActor, now time.Time) (RegistrationOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if !CanActAsHR(actor.Role) {
		return RegistrationOperationResult{}, practiceError("forbidden", "Разрешить повторную регистрацию может только HR или администратор.")
	}
	item, ok := store.items[id]
	if !ok {
		return RegistrationOperationResult{}, practiceError("not_found", "Заявка не найдена.")
	}
	if item.Status != RegistrationStatusRejected {
		return RegistrationOperationResult{}, practiceError("validation_error", "Повторную регистрацию можно разрешить только после отказа.")
	}
	before := item
	item.RetryAllowed = true
	store.items[id] = item
	result := RegistrationOperationResult{OperationID: fmt.Sprintf("registration-retry-%d", now.UnixNano()), Status: "retry_allowed", EntityID: id}
	store.appendAudit(result.OperationID, "registration_retry_allowed", actor, before, item, now)
	return result, nil
}

func (store *RegistrationStore) appendAudit(operationID, action string, actor ReviewActor, before, after any, now time.Time) {
	if store.audit == nil {
		return
	}
	store.audit.AppendAuditEvent(AuditEvent{
		EventID: operationID + "-registration", OperationID: operationID,
		EntityType: "registration_request", EntityID: after.(RegistrationRequest).ID, Action: action,
		Actor:      AuditActor{ID: actor.ID, Role: actor.Role, DisplayName: actor.DisplayName},
		Metadata:   map[string]any{"before": before, "after": after},
		OccurredAt: now.UTC().Format(time.RFC3339Nano),
	})
}
