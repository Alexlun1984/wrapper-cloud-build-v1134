package fixture

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

var ErrInvalidScope = errors.New("scope must be one of: all, risk, ready")

// EmployeeFilter contains supported query parameters for the HR list.
type EmployeeFilter struct {
	Query string
	Scope string
}

// EmployeeSummary contains aggregate counters for the HR screen.
type EmployeeSummary struct {
	Total                 int `json:"total"`
	Risk                  int `json:"risk"`
	Overdue               int `json:"overdue"`
	ReadyAfterAttestation int `json:"readyAfterAttestation"`
}

const (
	AttestationStatusPassed = "passed"
	AttestationStatusFailed = "failed"
)

type AttestationInput struct {
	Status          string `json:"status"`
	Score           int    `json:"score"`
	Comment         string `json:"comment"`
	ExpectedVersion int    `json:"expectedVersion"`
}

type CoefficientChangeInput struct {
	Value           float64 `json:"value"`
	Reason          string  `json:"reason"`
	ExpectedVersion int     `json:"expectedVersion"`
}

type EmployeeOperationResult struct {
	OperationID      string  `json:"operationId"`
	Status           string  `json:"status"`
	EntityID         string  `json:"entityId"`
	Version          int     `json:"version"`
	AttestationStatus string  `json:"attestationStatus,omitempty"`
	Coefficient      float64 `json:"coefficient,omitempty"`
}

type employeeProjection struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	BranchID    string `json:"branchId"`
	Stage       struct {
		Title  string `json:"title"`
		Status string `json:"status"`
	} `json:"stage"`
	Risk struct {
		IsInRiskZone bool `json:"isInRiskZone"`
	} `json:"risk"`
	Coefficient struct {
		EligibleAfterAttestation bool `json:"eligibleAfterAttestation"`
	} `json:"coefficient"`
	NextStep struct {
		Scenario string `json:"scenario"`
	} `json:"nextStep"`
	ReviewHistory json.RawMessage `json:"reviewHistory"`
}

type employeeRecord struct {
	raw        json.RawMessage
	projection employeeProjection
}

// EmployeeStore is a concurrency-safe in-memory view over synthetic JSON fixtures.
type EmployeeStore struct {
	mu        sync.RWMutex
	employees []employeeRecord
	byID      map[string]int
}

// LoadEmployees reads and validates employee fixtures from disk.
func LoadEmployees(path string) (*EmployeeStore, error) {
	payload, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return NewEmployeeStore(payload)
}

// NewEmployeeStore validates an employees JSON array.
func NewEmployeeStore(payload []byte) (*EmployeeStore, error) {
	var rawEmployees []json.RawMessage
	if err := json.Unmarshal(payload, &rawEmployees); err != nil {
		return nil, fmt.Errorf("decode employees fixture: %w", err)
	}
	if len(rawEmployees) == 0 {
		return nil, errors.New("employees fixture must not be empty")
	}

	records := make([]employeeRecord, 0, len(rawEmployees))
	seenIDs := make(map[string]struct{}, len(rawEmployees))
	for index, raw := range rawEmployees {
		var projection employeeProjection
		if err := json.Unmarshal(raw, &projection); err != nil {
			return nil, fmt.Errorf("decode employee at index %d: %w", index, err)
		}
		if projection.ID == "" || projection.DisplayName == "" {
			return nil, fmt.Errorf("employee at index %d requires id and displayName", index)
		}
		if _, exists := seenIDs[projection.ID]; exists {
			return nil, fmt.Errorf("duplicate employee id %q", projection.ID)
		}
		seenIDs[projection.ID] = struct{}{}
		records = append(records, employeeRecord{raw: append(json.RawMessage(nil), raw...), projection: projection})
	}

	byID := make(map[string]int, len(records))
	for index, record := range records {
		byID[record.projection.ID] = index
	}

	return &EmployeeStore{employees: records, byID: byID}, nil
}

// Get returns a defensive copy of a full employee DTO.
func (store *EmployeeStore) Get(id string) (json.RawMessage, bool) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	index, exists := store.byID[id]
	if !exists {
		return nil, false
	}
	return append(json.RawMessage(nil), store.employees[index].raw...), true
}

// GetEmployee implements the employee repository used by HTTP handlers.
func (store *EmployeeStore) GetEmployee(id string) (json.RawMessage, bool, error) {
	payload, ok := store.Get(id)
	return payload, ok, nil
}

// AssessmentHistory returns the review history embedded in an employee DTO.
func (store *EmployeeStore) AssessmentHistory(id string) (json.RawMessage, bool) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	index, exists := store.byID[id]
	if !exists {
		return nil, false
	}
	history := store.employees[index].projection.ReviewHistory
	if len(history) == 0 || string(history) == "null" {
		history = json.RawMessage("[]")
	}
	return append(json.RawMessage(nil), history...), true
}

// EmployeeAssessmentHistory implements the employee repository used by HTTP handlers.
func (store *EmployeeStore) EmployeeAssessmentHistory(id string) (json.RawMessage, bool, error) {
	payload, ok := store.AssessmentHistory(id)
	return payload, ok, nil
}

// List returns employees matching query and scope while preserving fixture order.
func (store *EmployeeStore) List(filter EmployeeFilter) ([]json.RawMessage, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	scope := strings.ToLower(strings.TrimSpace(filter.Scope))
	if scope == "" {
		scope = "all"
	}
	if scope != "all" && scope != "risk" && scope != "ready" {
		return nil, ErrInvalidScope
	}

	query := strings.ToLower(strings.TrimSpace(filter.Query))
	result := make([]json.RawMessage, 0, len(store.employees))
	for _, employee := range store.employees {
		if query != "" && !matchesQuery(employee.projection, query) {
			continue
		}
		if scope == "risk" && !employee.projection.Risk.IsInRiskZone {
			continue
		}
		if scope == "ready" && !employee.projection.Coefficient.EligibleAfterAttestation {
			continue
		}
		result = append(result, append(json.RawMessage(nil), employee.raw...))
	}
	return result, nil
}

// Summary calculates unfiltered counters used by the HR list header.
func (store *EmployeeStore) Summary() EmployeeSummary {
	store.mu.RLock()
	defer store.mu.RUnlock()
	summary := EmployeeSummary{Total: len(store.employees)}
	for _, employee := range store.employees {
		if employee.projection.Risk.IsInRiskZone {
			summary.Risk++
		}
		if employee.projection.Stage.Status == "overdue" {
			summary.Overdue++
		}
		if employee.projection.Coefficient.EligibleAfterAttestation {
			summary.ReadyAfterAttestation++
		}
	}
	return summary
}

// ListEmployees returns the filtered items and the unfiltered HR counters together.
func (store *EmployeeStore) ListEmployees(filter EmployeeFilter) ([]json.RawMessage, EmployeeSummary, error) {
	items, err := store.List(filter)
	if err != nil {
		return nil, EmployeeSummary{}, err
	}
	return items, store.Summary(), nil
}

// ApplyPracticeReview updates the employee projection after a successful in-memory task mutation.
// It keeps the HR list consistent with the practice screen until durable storage is introduced.
func (store *EmployeeStore) ApplyPracticeReview(id, previousStatus, effectiveDecision string) error {
	if previousStatus == effectiveDecision {
		return nil
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	index, exists := store.byID[id]
	if !exists {
		return fmt.Errorf("employee %q not found", id)
	}
	document, err := decodeEmployeeDocument(store.employees[index].raw)
	if err != nil {
		return err
	}
	practice := ensureObject(document, "practice")
	risk := ensureObject(document, "risk")

	switch effectiveDecision {
	case PracticeDecisionConfirmed:
		practice["status"] = "confirmed"
		practice["statusLabel"] = "Подтверждено"
		practice["failedChecks"] = 0
		if risk["source"] == "failed_checks" {
			risk["status"] = "no_risk"
			risk["statusLabel"] = "Без риска"
			risk["severity"] = "safe"
			risk["reason"] = "—"
			risk["owner"] = "—"
			risk["isInRiskZone"] = false
			risk["source"] = "none"
		}
	case PracticeDecisionCheckFailed:
		failedChecks := jsonInteger(practice["failedChecks"]) + 1
		practice["failedChecks"] = failedChecks
		practice["status"] = "assigned"
		practice["statusLabel"] = "Назначено"
		if failedChecks >= 2 {
			risk["status"] = "at_risk"
			risk["statusLabel"] = "В зоне риска"
			risk["severity"] = "high"
			risk["reason"] = fmt.Sprintf("Не пройдены %d проверки", failedChecks)
			risk["owner"] = "HR"
			risk["isInRiskZone"] = true
			risk["source"] = "failed_checks"
		}
	default:
		return fmt.Errorf("unsupported practice decision %q", effectiveDecision)
	}
	return store.replaceEmployeeLocked(index, document)
}

// ApplyPracticeCancellation returns the employee practice to the awaiting-review state.
func (store *EmployeeStore) ApplyPracticeCancellation(id string) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	index, exists := store.byID[id]
	if !exists {
		return fmt.Errorf("employee %q not found", id)
	}
	document, err := decodeEmployeeDocument(store.employees[index].raw)
	if err != nil {
		return err
	}
	practice := ensureObject(document, "practice")
	practice["status"] = "awaiting_review"
	practice["statusLabel"] = "На проверке"
	return store.replaceEmployeeLocked(index, document)
}

// RecordAttestation records the master's result in the employee document.
// Durable mode applies this same validated mutation inside a DuckDB transaction.
func (store *EmployeeStore) RecordAttestation(id string, input AttestationInput, actor ReviewActor, now time.Time) (EmployeeOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	index, exists := store.byID[id]
	if !exists {
		return EmployeeOperationResult{}, practiceError("not_found", fmt.Sprintf("employee %q not found", id))
	}
	if actor.ID == "" || actor.Role == "" {
		return EmployeeOperationResult{}, practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	if actor.Role != "master" {
		return EmployeeOperationResult{}, practiceError("forbidden", "Результат аттестации может фиксировать только мастер.")
	}
	if input.Status != AttestationStatusPassed && input.Status != AttestationStatusFailed {
		return EmployeeOperationResult{}, practiceError("validation_error", "Допустимые результаты аттестации: passed и failed.")
	}
	if input.Score < 0 || input.Score > 100 {
		return EmployeeOperationResult{}, practiceError("validation_error", "Оценка аттестации должна быть целым числом от 0 до 100.")
	}

	document, err := decodeEmployeeDocument(store.employees[index].raw)
	if err != nil {
		return EmployeeOperationResult{}, err
	}
	coefficient := ensureObject(document, "coefficient")
	attestation := ensureObject(coefficient, "attestation")
	version := jsonInteger(attestation["version"])
	if version < 1 {
		version = 1
	}
	if input.ExpectedVersion != version {
		return EmployeeOperationResult{}, practiceError("version_conflict", "Результат аттестации был изменён. Обновите данные и повторите действие.")
	}

	history := ensureArray(attestation, "history")
	history = append(history, map[string]any{
		"status":     attestation["status"],
		"score":      attestation["score"],
		"comment":    attestation["comment"],
		"recordedBy": attestation["recordedBy"],
		"recordedAt": attestation["recordedAt"],
		"version":    version,
	})
	attestation["history"] = history
	attestation["status"] = input.Status
	if input.Status == AttestationStatusPassed {
		attestation["statusLabel"] = "Аттестация пройдена"
	} else {
		attestation["statusLabel"] = "Аттестация не пройдена"
	}
	attestation["score"] = input.Score
	attestation["comment"] = strings.TrimSpace(input.Comment)
	attestation["recordedBy"] = actor.ID
	attestation["recordedAt"] = now.UTC().Format(time.RFC3339Nano)
	attestation["version"] = version + 1
	coefficient["eligibleAfterAttestation"] = input.Status == AttestationStatusPassed
	document["updatedAt"] = now.UTC().Format(time.RFC3339Nano)
	if err := store.replaceEmployeeLocked(index, document); err != nil {
		return EmployeeOperationResult{}, err
	}
	return EmployeeOperationResult{
		OperationID: fmt.Sprintf("attestation-%d", now.UnixNano()),
		Status: "completed", EntityID: id, Version: version + 1, AttestationStatus: input.Status,
	}, nil
}

// ChangeCoefficient applies an HR-approved coefficient after a passed attestation.
func (store *EmployeeStore) ChangeCoefficient(id string, input CoefficientChangeInput, actor ReviewActor, now time.Time) (EmployeeOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	index, exists := store.byID[id]
	if !exists {
		return EmployeeOperationResult{}, practiceError("not_found", fmt.Sprintf("employee %q not found", id))
	}
	if actor.ID == "" || actor.Role == "" {
		return EmployeeOperationResult{}, practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	if actor.Role != "hr" {
		return EmployeeOperationResult{}, practiceError("forbidden", "Коэффициент может изменять только HR.")
	}
	if input.Value <= 0 {
		return EmployeeOperationResult{}, practiceError("validation_error", "Коэффициент должен быть положительным числом.")
	}
	reason := strings.TrimSpace(input.Reason)
	if utf8.RuneCountInString(reason) < minimumReasonLength {
		return EmployeeOperationResult{}, practiceError("validation_error", "Для изменения коэффициента укажите основание не короче 10 символов.")
	}

	document, err := decodeEmployeeDocument(store.employees[index].raw)
	if err != nil {
		return EmployeeOperationResult{}, err
	}
	coefficient := ensureObject(document, "coefficient")
	version := jsonInteger(coefficient["version"])
	if version < 1 {
		version = 1
	}
	if input.ExpectedVersion != version {
		return EmployeeOperationResult{}, practiceError("version_conflict", "Коэффициент был изменён. Обновите данные и повторите действие.")
	}
	attestation := ensureObject(coefficient, "attestation")
	if attestation["status"] != AttestationStatusPassed {
		return EmployeeOperationResult{}, practiceError("validation_error", "Коэффициент можно изменить только после успешной аттестации.")
	}

	history := ensureArray(coefficient, "history")
	history = append(history, map[string]any{
		"previousValue": coefficient["current"],
		"newValue":      input.Value,
		"reason":        reason,
		"changedBy":     actor.ID,
		"changedAt":     now.UTC().Format(time.RFC3339Nano),
	})
	coefficient["history"] = history
	coefficient["current"] = input.Value
	coefficient["version"] = version + 1
	coefficient["eligibleAfterAttestation"] = false
	document["updatedAt"] = now.UTC().Format(time.RFC3339Nano)
	if err := store.replaceEmployeeLocked(index, document); err != nil {
		return EmployeeOperationResult{}, err
	}
	return EmployeeOperationResult{
		OperationID: fmt.Sprintf("coefficient-change-%d", now.UnixNano()),
		Status: "completed", EntityID: id, Version: version + 1, Coefficient: input.Value,
	}, nil
}

func decodeEmployeeDocument(raw json.RawMessage) (map[string]any, error) {
	var document map[string]any
	if err := json.Unmarshal(raw, &document); err != nil {
		return nil, fmt.Errorf("decode employee document: %w", err)
	}
	return document, nil
}

func ensureObject(document map[string]any, key string) map[string]any {
	if existing, ok := document[key].(map[string]any); ok {
		return existing
	}
	created := make(map[string]any)
	document[key] = created
	return created
}

func ensureArray(document map[string]any, key string) []any {
	if existing, ok := document[key].([]any); ok {
		return existing
	}
	created := make([]any, 0)
	document[key] = created
	return created
}

func jsonInteger(value any) int {
	switch number := value.(type) {
	case float64:
		return int(number)
	case int:
		return number
	default:
		return 0
	}
}

func (store *EmployeeStore) replaceEmployeeLocked(index int, document map[string]any) error {
	payload, err := json.Marshal(document)
	if err != nil {
		return fmt.Errorf("encode employee document: %w", err)
	}
	var projection employeeProjection
	if err := json.Unmarshal(payload, &projection); err != nil {
		return fmt.Errorf("project employee document: %w", err)
	}
	store.employees[index] = employeeRecord{raw: payload, projection: projection}
	return nil
}

func matchesQuery(employee employeeProjection, query string) bool {
	return strings.Contains(strings.ToLower(employee.ID), query) ||
		strings.Contains(strings.ToLower(employee.DisplayName), query) ||
		strings.Contains(strings.ToLower(employee.BranchID), query) ||
		strings.Contains(strings.ToLower(employee.Stage.Title), query) ||
		strings.Contains(strings.ToLower(employee.NextStep.Scenario), query)
}
