package fixture

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
)

const (
	RegistrationStatusPending  = "pending"
	RegistrationStatusApproved = "approved"
	RegistrationStatusRejected = "rejected"
	RegistrationProviderPassword = "password"
	RegistrationProviderGoogle   = "google"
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
	Provider       string `json:"provider,omitempty"`
	passwordHash   string
	googleSub      string
}

type RegistrationCreateInput struct {
	Email      string `json:"email"`
	FullName   string `json:"fullName"`
	Phone      string `json:"phone"`
	Password   string `json:"password"`
	InviteCode string `json:"inviteCode"`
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
	salt, hash, err := auth.HashPassword(input.Password)
	if err != nil {
		return RegistrationOperationResult{}, practiceError("internal_error", "Не удалось сохранить заявку.")
	}
	item := RegistrationRequest{
		ID: id, Email: email, FullName: fullName, Phone: phone,
		Status: RegistrationStatusPending, CreatedAt: timestamp,
		Provider: RegistrationProviderPassword,
		passwordHash: auth.EncodePasswordRecord(salt, hash),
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
	if strings.TrimSpace(actor.ID) == "" {
		return RegistrationOperationResult{}, practiceError("unauthorized", "Нужен действующий пользователь для решения по заявке.")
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
	if strings.TrimSpace(actor.ID) == "" {
		return RegistrationOperationResult{}, practiceError("unauthorized", "Нужен действующий пользователь для решения по заявке.")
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
	if strings.TrimSpace(actor.ID) == "" {
		return RegistrationOperationResult{}, practiceError("unauthorized", "Нужен действующий пользователь для решения по заявке.")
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

// GoogleSignInResult is returned after verifying a Google identity.
type GoogleSignInResult struct {
	Status         string
	RegistrationID string
	StudentID      string
	Email          string
	FullName       string
	Message        string
}

// SignInWithGoogle creates a pending invite application or resumes an existing one.
// Access to the product still requires HR/admin approval.
func (store *RegistrationStore) SignInWithGoogle(email, fullName, googleSub string, now time.Time) (GoogleSignInResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	normalized := strings.ToLower(strings.TrimSpace(email))
	name := strings.TrimSpace(fullName)
	sub := strings.TrimSpace(googleSub)
	if normalized == "" || !studentEmailPattern.MatchString(normalized) {
		return GoogleSignInResult{}, practiceError("validation_error", "Google-аккаунт не вернул корректный email.")
	}
	if name == "" {
		name = normalized
	}
	if utf8.RuneCountInString(name) > 120 {
		name = string([]rune(name)[:120])
	}
	if sub == "" {
		return GoogleSignInResult{}, practiceError("validation_error", "Не удалось подтвердить Google-аккаунт.")
	}

	var existing *RegistrationRequest
	for id, current := range store.items {
		if strings.EqualFold(current.Email, normalized) || (current.googleSub != "" && current.googleSub == sub) {
			item := current
			existing = &item
			_ = id
			break
		}
	}
	if existing != nil {
		switch existing.Status {
		case RegistrationStatusApproved:
			studentID := "STUDENT-" + strings.TrimPrefix(existing.ID, "REG-")
			return GoogleSignInResult{
				Status: RegistrationStatusApproved, RegistrationID: existing.ID, StudentID: studentID,
				Email: existing.Email, FullName: existing.FullName,
				Message: "Доступ открыт. Можно пользоваться тестовым контуром.",
			}, nil
		case RegistrationStatusPending:
			return GoogleSignInResult{
				Status: RegistrationStatusPending, RegistrationID: existing.ID,
				Email: existing.Email, FullName: existing.FullName,
				Message: "Заявка уже отправлена. Доступ откроется после одобрения HR.",
			}, nil
		case RegistrationStatusRejected:
			if !existing.RetryAllowed {
				return GoogleSignInResult{
					Status: RegistrationStatusRejected, RegistrationID: existing.ID,
					Email: existing.Email, FullName: existing.FullName,
					Message: "Заявка отклонена. Обратитесь к HR за повторным доступом.",
				}, nil
			}
			before := *existing
			existing.Status = RegistrationStatusPending
			existing.FullName = name
			existing.Provider = RegistrationProviderGoogle
			existing.googleSub = sub
			existing.RejectReason = ""
			existing.StudentMessage = ""
			existing.RetryAllowed = false
			existing.DecidedAt = ""
			existing.DecidedBy = ""
			store.items[existing.ID] = *existing
			store.appendAudit(
				fmt.Sprintf("registration-google-retry-%d", now.UnixNano()),
				"registration_submitted",
				ReviewActor{ID: existing.ID, Role: RoleStudent, DisplayName: name},
				before, *existing, now,
			)
			return GoogleSignInResult{
				Status: RegistrationStatusPending, RegistrationID: existing.ID,
				Email: existing.Email, FullName: name,
				Message: "Заявка снова отправлена. HR должен одобрить доступ перед входом в кабинет.",
			}, nil
		}
	}

	store.seq++
	id := fmt.Sprintf("REG-%06d", store.seq)
	timestamp := now.UTC().Format(time.RFC3339Nano)
	item := RegistrationRequest{
		ID: id, Email: normalized, FullName: name,
		Status: RegistrationStatusPending, CreatedAt: timestamp,
		Provider: RegistrationProviderGoogle, googleSub: sub,
	}
	store.items[id] = item
	store.appendAudit(
		fmt.Sprintf("registration-google-%d", now.UnixNano()),
		"registration_submitted",
		ReviewActor{ID: id, Role: RoleStudent, DisplayName: name},
		nil, item, now,
	)
	return GoogleSignInResult{
		Status: RegistrationStatusPending, RegistrationID: id,
		Email: normalized, FullName: name,
		Message: "Заявка создана. HR должен одобрить доступ перед входом в кабинет.",
	}, nil
}

// AuthenticateApproved verifies email/password for an approved registration.
// Used by the temporary invite test-mode login so approved applicants can enter the app.
func (store *RegistrationStore) AuthenticateApproved(email, password string) (RegistrationRequest, string, bool, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	normalized := strings.ToLower(strings.TrimSpace(email))
	if normalized == "" || password == "" {
		return RegistrationRequest{}, "", false, nil
	}
	for _, item := range store.items {
		if !strings.EqualFold(item.Email, normalized) || item.Status != RegistrationStatusApproved {
			continue
		}
		ok, err := auth.VerifyEncodedPassword(password, item.passwordHash)
		if err != nil {
			return RegistrationRequest{}, "", false, err
		}
		if !ok {
			return RegistrationRequest{}, "", false, nil
		}
		studentID := "STUDENT-" + strings.TrimPrefix(item.ID, "REG-")
		return item, studentID, true, nil
	}
	return RegistrationRequest{}, "", false, nil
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
