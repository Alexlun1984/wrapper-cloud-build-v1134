package fixture

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

var ErrInvalidScope = errors.New("scope must be one of: all, risk, ready")

// EmployeeFilter contains supported query parameters for the HR list.
type EmployeeFilter struct {
	Query           string
	Scope           string
	IncludeArchived bool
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
	minimumReasonLength     = 10
	// MentorSupplementByn is the fixed monthly supplement granted while an
	// employee has the mentor capability.
	MentorSupplementByn = 720
)

var employeeIDPattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]{2,31}$`)

type CreateEmployeeInput struct {
	ID                 string  `json:"id"`
	DisplayName        string  `json:"displayName"`
	BranchID           string  `json:"branchId"`
	EmploymentStatus   string  `json:"employmentStatus"`
	JobTitle           string  `json:"jobTitle"`
	InitialCoefficient float64 `json:"initialCoefficient"`
}

type AssignDevelopmentPlanInput struct {
	PlanID          string `json:"planId"`
	PlanTitle       string `json:"planTitle"`
	StageID         string `json:"stageId"`
	StageTitle      string `json:"stageTitle"`
	PlannedEndDate  string `json:"plannedEndDate"`
	Position        int    `json:"position"`
	Total           int    `json:"total"`
	ExpectedVersion int    `json:"expectedVersion"`
}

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

// MentorAssignmentInput toggles the "Наставник" attribute on an employee's own
// card. A mentor is still the same employee; this only marks that they also
// curate other already-hired staff.
type MentorAssignmentInput struct {
	IsMentor        bool     `json:"isMentor"`
	MenteeIDs       []string `json:"menteeIds,omitempty"`
	Reason          string   `json:"reason"`
	ExpectedVersion int      `json:"expectedVersion"`
}

type CuratorAssignmentInput struct {
	IsCurator       bool     `json:"isCurator"`
	StudentIDs      []string `json:"studentIds,omitempty"`
	Reason          string   `json:"reason"`
	ExpectedVersion int      `json:"expectedVersion"`
}

// ApplyPracticeAssignment updates the employee card after a master creates a task.
func (store *EmployeeStore) ApplyPracticeAssignment(id string, input PracticalTaskAssignmentInput, actor ReviewActor, now time.Time) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	index, exists := store.byID[id]
	if !exists {
		return practiceError("not_found", fmt.Sprintf("employee %q not found", id))
	}
	if actor.Role != "master" && actor.Role != "employee" {
		return practiceError("forbidden", "Назначать практическое задание может только наставник.")
	}
	document, err := decodeEmployeeDocument(store.employees[index].raw)
	if err != nil {
		return err
	}
	version := jsonInteger(document["version"])
	if version < 1 {
		version = 1
	}
	if input.ExpectedVersion != version {
		return practiceError("version_conflict", "Карточка сотрудника была изменена. Обновите данные и повторите действие.")
	}
	practice := ensureObject(document, "practice")
	practice["summary"] = strings.TrimSpace(input.Title)
	practice["status"] = "assigned"
	practice["statusLabel"] = "Назначено"
	document["nextStep"] = map[string]any{
		"description": "Выполнить практическое задание и отправить фотографии",
		"owner":       "Сотрудник", "scenario": "Назначена практика",
	}
	document["version"] = version + 1
	document["updatedAt"] = now.UTC().Format(time.RFC3339Nano)
	return store.replaceEmployeeLocked(index, document)
}

// ApplyPracticeSubmission updates the employee card after its immutable submission.
func (store *EmployeeStore) ApplyPracticeSubmission(id string) error {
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
	document["nextStep"] = map[string]any{
		"description": "Дождаться проверки практики наставником",
		"owner":       "Наставник", "scenario": "Практика отправлена",
	}
	return store.replaceEmployeeLocked(index, document)
}

type EmployeeOperationResult struct {
	OperationID       string  `json:"operationId"`
	Status            string  `json:"status"`
	EntityID          string  `json:"entityId"`
	Version           int     `json:"version"`
	AttestationStatus string  `json:"attestationStatus,omitempty"`
	Coefficient       float64 `json:"coefficient,omitempty"`
	StageStatus       string  `json:"stageStatus,omitempty"`
	RiskStatus        string  `json:"riskStatus,omitempty"`
	EmploymentStatus  string  `json:"employmentStatus,omitempty"`
	BranchID          string  `json:"branchId,omitempty"`
	TeamID            string  `json:"teamId,omitempty"`
	MasterID          string  `json:"masterId,omitempty"`
	AccessBlocked     bool    `json:"accessBlocked"`
	Archived          bool    `json:"archived,omitempty"`
}

type employeeProjection struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	BranchID    string `json:"branchId"`
	Archived    bool   `json:"archived"`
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
	learning  map[string]EmployeeLearningProgress
	teams     *TeamStore
}

// IsMentorOf reports whether an active employee has the mentor capability and
// the target employee is explicitly assigned to them.
func (store *EmployeeStore) IsMentorOf(mentorID, employeeID string) bool {
	store.mu.RLock()
	defer store.mu.RUnlock()
	index, exists := store.byID[mentorID]
	if !exists {
		return false
	}
	document, err := decodeEmployeeDocument(store.employees[index].raw)
	if err != nil || !jsonBool(document["isMentor"]) || employeeDocumentArchived(document) {
		return false
	}
	return containsString(jsonStringSlice(document["menteeIds"]), employeeID)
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

	return &EmployeeStore{employees: records, byID: byID, learning: make(map[string]EmployeeLearningProgress)}, nil
}

// NewEmptyEmployeeStore creates a valid mutable employee collection without fixture rows.
func NewEmptyEmployeeStore() *EmployeeStore {
	return &EmployeeStore{employees: make([]employeeRecord, 0), byID: make(map[string]int), learning: make(map[string]EmployeeLearningProgress)}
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

	sorted := append([]employeeRecord(nil), store.employees...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].projection.DisplayName < sorted[j].projection.DisplayName })

	query := strings.ToLower(strings.TrimSpace(filter.Query))
	result := make([]json.RawMessage, 0, len(sorted))
	for _, employee := range sorted {
		if employee.projection.Archived && !filter.IncludeArchived {
			continue
		}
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

// Summary calculates counters for active (non-archived) employees.
func (store *EmployeeStore) Summary() EmployeeSummary {
	store.mu.RLock()
	defer store.mu.RUnlock()
	summary := EmployeeSummary{}
	for _, employee := range store.employees {
		if employee.projection.Archived {
			continue
		}
		summary.Total++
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

// CreateEmployee creates a complete employee card that is ready for later plan assignment.
func (store *EmployeeStore) CreateEmployee(input CreateEmployeeInput, actor ReviewActor, now time.Time) (EmployeeOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if actor.ID == "" || actor.Role == "" {
		return EmployeeOperationResult{}, practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	if !CanActAsHR(actor.Role) {
		return EmployeeOperationResult{}, practiceError("forbidden", "Создавать карточки сотрудников может только HR.")
	}
	id := strings.TrimSpace(input.ID)
	if !employeeIDPattern.MatchString(id) {
		return EmployeeOperationResult{}, practiceError("validation_error", "ID должен содержать 3–32 символа: заглавные латинские буквы, цифры, дефис или подчёркивание.")
	}
	if _, exists := store.byID[id]; exists {
		return EmployeeOperationResult{}, practiceError("already_exists", fmt.Sprintf("employee %q already exists", id))
	}
	displayName := strings.TrimSpace(input.DisplayName)
	branchID := strings.TrimSpace(input.BranchID)
	employmentStatus := strings.TrimSpace(input.EmploymentStatus)
	jobTitle := strings.TrimSpace(input.JobTitle)
	if displayName == "" || branchID == "" || employmentStatus == "" || jobTitle == "" {
		return EmployeeOperationResult{}, practiceError("validation_error", "Имя, филиал, статус занятости и должность обязательны.")
	}
	if input.InitialCoefficient < 0 || input.InitialCoefficient > 10 {
		return EmployeeOperationResult{}, practiceError("validation_error", "Начальный коэффициент должен быть числом от 0 до 10.")
	}

	timestamp := now.UTC().Format(time.RFC3339Nano)
	nameParts := strings.Fields(displayName)
	lastName, firstName, patronymic := displayName, "", ""
	if len(nameParts) > 0 {
		lastName = nameParts[0]
	}
	if len(nameParts) > 1 {
		firstName = nameParts[1]
	}
	if len(nameParts) > 2 {
		patronymic = strings.Join(nameParts[2:], " ")
	}
	document := map[string]any{
		"id": id, "displayName": displayName, "lastName": lastName, "firstName": firstName, "patronymic": patronymic, "branchId": branchID,
		"employmentStatus": employmentStatus, "jobTitle": jobTitle, "version": 1, "archived": false,
		"developmentPlan": map[string]any{
			"id": "", "title": "Не назначена", "status": "not_assigned", "version": 0,
		},
		"stage": map[string]any{
			"title": "Этап не назначен", "status": "not_started", "statusLabel": "Не назначен",
			"progressPercent": 0, "plannedEndDate": nil, "position": 0, "total": 0,
		},
		"coefficient": map[string]any{
			"current": input.InitialCoefficient, "target": input.InitialCoefficient, "version": 1,
			"history": []any{}, "eligibleAfterAttestation": false,
			"attestation": map[string]any{
				"status": "not_ready", "statusLabel": "Не готов", "score": nil, "comment": "",
				"recordedBy": nil, "version": 1, "history": []any{},
			},
		},
		"practice": map[string]any{
			"summary": "Не назначена", "status": "not_required", "statusLabel": "Не требуется", "failedChecks": 0,
		},
		"shift": map[string]any{"statusLabel": "Не открыта"},
		"risk": map[string]any{
			"status": "no_risk", "statusLabel": "Без риска", "severity": "safe", "reason": "—",
			"owner": "HR", "isInRiskZone": false, "source": "none",
		},
		"nextStep": map[string]any{
			"description": "Назначить программу развития", "owner": "HR", "scenario": "Новый сотрудник",
		},
		"skills": []any{}, "reviewHistory": []any{}, "createdAt": timestamp, "updatedAt": timestamp,
	}
	if branch, ok := EmployeeBranchByID(branchID); ok {
		document["branchTitle"] = branch.Title
		document["teamId"] = branch.TeamID
		document["assignedMaster"] = branch.Master
	}
	if label, ok := EmployeeStatusTitle(employmentStatus); ok {
		document["employmentStatusLabel"] = label
	}
	if label, ok := EmployeeJobTitle(jobTitle); ok {
		document["jobTitleLabel"] = label
	}
	blocked := EmployeeStatusBlocksAccess(employmentStatus)
	document["access"] = map[string]any{"blocked": blocked, "reason": blockedAccessReason(employmentStatus), "updatedAt": timestamp}
	document["learningAccessBlocked"] = blocked
	payload, err := json.Marshal(document)
	if err != nil {
		return EmployeeOperationResult{}, fmt.Errorf("encode employee document: %w", err)
	}
	var projection employeeProjection
	if err := json.Unmarshal(payload, &projection); err != nil {
		return EmployeeOperationResult{}, fmt.Errorf("project employee document: %w", err)
	}
	store.byID[id] = len(store.employees)
	store.employees = append(store.employees, employeeRecord{raw: payload, projection: projection})
	return EmployeeOperationResult{
		OperationID: fmt.Sprintf("employee-create-%d", now.UnixNano()),
		Status:      "completed", EntityID: id, Version: 1, StageStatus: "not_started", RiskStatus: "no_risk",
	}, nil
}

// AssignDevelopmentPlan assigns the first/current stage and recalculates stage-overdue risk.
func (store *EmployeeStore) AssignDevelopmentPlan(id string, input AssignDevelopmentPlanInput, actor ReviewActor, now time.Time) (EmployeeOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	index, exists := store.byID[id]
	if !exists {
		return EmployeeOperationResult{}, practiceError("not_found", fmt.Sprintf("employee %q not found", id))
	}
	if actor.ID == "" || actor.Role == "" {
		return EmployeeOperationResult{}, practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	if !CanActAsHR(actor.Role) {
		return EmployeeOperationResult{}, practiceError("forbidden", "Назначать программу развития может только HR.")
	}
	planID := strings.TrimSpace(input.PlanID)
	planTitle := strings.TrimSpace(input.PlanTitle)
	stageTitle := strings.TrimSpace(input.StageTitle)
	if planID == "" || planTitle == "" || stageTitle == "" {
		return EmployeeOperationResult{}, practiceError("validation_error", "ID и название программы, а также название этапа обязательны.")
	}
	plannedEnd, err := time.Parse("2006-01-02", input.PlannedEndDate)
	if err != nil {
		return EmployeeOperationResult{}, practiceError("validation_error", "Плановая дата должна быть в формате YYYY-MM-DD.")
	}
	if input.Position < 1 || input.Total < input.Position {
		return EmployeeOperationResult{}, practiceError("validation_error", "Номер этапа должен быть не меньше 1 и не больше общего числа этапов.")
	}

	document, err := decodeEmployeeDocument(store.employees[index].raw)
	if err != nil {
		return EmployeeOperationResult{}, err
	}
	if employeeDocumentArchived(document) {
		return EmployeeOperationResult{}, practiceError("employee_archived", "Карточка сотрудника удалена и недоступна для изменений.")
	}
	version := jsonInteger(document["version"])
	if version < 1 {
		version = 1
	}
	if input.ExpectedVersion != version {
		return EmployeeOperationResult{}, practiceError("version_conflict", "Карточка сотрудника была изменена. Обновите данные и повторите действие.")
	}

	stageStatus := "in_progress"
	stageStatusLabel := "В работе"
	riskStatus := "no_risk"
	today, _ := time.Parse("2006-01-02", now.UTC().Format("2006-01-02"))
	isOverdue := plannedEnd.Before(today)
	if isOverdue {
		stageStatus = "overdue"
		stageStatusLabel = "Просрочен"
		riskStatus = "at_risk"
	}
	document["developmentPlan"] = map[string]any{
		"id": planID, "title": planTitle, "status": "active", "assignedBy": actor.ID,
		"assignedAt": now.UTC().Format(time.RFC3339Nano), "version": 1,
	}
	document["stage"] = map[string]any{
		"id": strings.TrimSpace(input.StageID), "title": stageTitle, "status": stageStatus, "statusLabel": stageStatusLabel,
		"progressPercent": 0, "plannedEndDate": input.PlannedEndDate,
		"position": input.Position, "total": input.Total,
	}
	risk := ensureObject(document, "risk")
	if isOverdue {
		risk["status"] = "at_risk"
		risk["statusLabel"] = "В зоне риска"
		risk["severity"] = "high"
		risk["reason"] = "Просрочена плановая дата этапа"
		risk["owner"] = "HR"
		risk["isInRiskZone"] = true
		risk["source"] = "stage_overdue"
		document["nextStep"] = map[string]any{
			"description": "Пересмотреть срок и план этапа", "owner": "HR", "scenario": "Просрочил этап",
		}
	} else {
		if risk["source"] == nil || risk["source"] == "none" || risk["source"] == "stage_overdue" {
			risk["status"] = "no_risk"
			risk["statusLabel"] = "Без риска"
			risk["severity"] = "safe"
			risk["reason"] = "—"
			risk["owner"] = "HR"
			risk["isInRiskZone"] = false
			risk["source"] = "none"
			riskStatus = "no_risk"
		} else if current, ok := risk["status"].(string); ok {
			riskStatus = current
		}
		document["nextStep"] = map[string]any{
			"description": "Открыть первый обязательный модуль", "owner": "Сотрудник", "scenario": "Идёт по плану",
		}
	}
	document["version"] = version + 1
	document["updatedAt"] = now.UTC().Format(time.RFC3339Nano)
	if err := store.replaceEmployeeLocked(index, document); err != nil {
		return EmployeeOperationResult{}, err
	}
	return EmployeeOperationResult{
		OperationID: fmt.Sprintf("development-plan-assignment-%d", now.UnixNano()),
		Status:      "completed", EntityID: id, Version: version + 1,
		StageStatus: stageStatus, RiskStatus: riskStatus,
	}, nil
}

// ListEmployees returns the filtered items and the unfiltered HR counters together.
func (store *EmployeeStore) ListEmployees(filter EmployeeFilter) ([]json.RawMessage, EmployeeSummary, error) {
	items, err := store.List(filter)
	if err != nil {
		return nil, EmployeeSummary{}, err
	}
	return items, store.Summary(), nil
}

// ApplyPracticeReview closes the task projection and appends an immutable entry
// to the employee reviewHistory so HR sees the same master checks.
func (store *EmployeeStore) ApplyPracticeReview(id string, result PracticeOperationResult) error {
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
	practice["status"] = "closed"
	practice["statusLabel"] = "Закрыто"
	practice["decision"] = result.EffectiveDecision
	decisionLabel := ""
	switch result.EffectiveDecision {
	case PracticeDecisionAccepted:
		decisionLabel = "Принято"
	case PracticeDecisionAcceptedWithComments:
		decisionLabel = "Принято с замечаниями"
	case PracticeDecisionNotAccepted:
		decisionLabel = "Не принято"
	default:
		return fmt.Errorf("unsupported practice decision %q", result.EffectiveDecision)
	}
	practice["decisionLabel"] = decisionLabel

	historyID := strings.TrimSpace(result.AssessmentID)
	if historyID == "" {
		historyID = fmt.Sprintf("%s-REVIEW-%d", result.EntityID, len(ensureArray(document, "reviewHistory"))+1)
	}
	taskTitle := strings.TrimSpace(result.TaskTitle)
	if taskTitle == "" {
		taskTitle = result.EntityID
	}
	entry := map[string]any{
		"id":            historyID,
		"taskId":        result.EntityID,
		"reviewedAt":    result.ReviewedAt,
		"taskTitle":     taskTitle,
		"decision":      result.EffectiveDecision,
		"decisionLabel": decisionLabel,
		"score":         result.EffectiveScore,
		"reviewerId":    result.ReviewerID,
	}
	if comment := strings.TrimSpace(result.Comment); comment != "" {
		entry["comment"] = comment
	}
	history := ensureArray(document, "reviewHistory")
	history = append(history, entry)
	document["reviewHistory"] = history
	document["updatedAt"] = result.ReviewedAt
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
	isAssignedMentor := false
	if actor.Role == "employee" {
		if mentorIndex, ok := store.byID[actor.ID]; ok {
			mentorDocument, decodeErr := decodeEmployeeDocument(store.employees[mentorIndex].raw)
			isAssignedMentor = decodeErr == nil && jsonBool(mentorDocument["isMentor"]) && containsString(jsonStringSlice(mentorDocument["menteeIds"]), id)
		}
	}
	if actor.Role != "master" && !isAssignedMentor {
		return EmployeeOperationResult{}, practiceError("forbidden", "Результат аттестации может фиксировать только наставник.")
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
	if employeeDocumentArchived(document) {
		return EmployeeOperationResult{}, practiceError("employee_archived", "Карточка сотрудника удалена и недоступна для изменений.")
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
		Status:      "completed", EntityID: id, Version: version + 1, AttestationStatus: input.Status,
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
	if !CanActAsHR(actor.Role) {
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
	if employeeDocumentArchived(document) {
		return EmployeeOperationResult{}, practiceError("employee_archived", "Карточка сотрудника удалена и недоступна для изменений.")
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
		Status:      "completed", EntityID: id, Version: version + 1, Coefficient: input.Value,
	}, nil
}

// SetMentorStatus turns the "Наставник" attribute on or off for an already-hired
// employee. Only HR/admin may assign it, directly on the employee's own card.
func (store *EmployeeStore) SetMentorStatus(id string, input MentorAssignmentInput, actor ReviewActor, now time.Time) (EmployeeOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	index, exists := store.byID[id]
	if !exists {
		return EmployeeOperationResult{}, practiceError("not_found", fmt.Sprintf("employee %q not found", id))
	}
	if actor.ID == "" || actor.Role == "" {
		return EmployeeOperationResult{}, practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	if !CanActAsHR(actor.Role) {
		return EmployeeOperationResult{}, practiceError("forbidden", "Назначать наставника может только HR или администратор.")
	}
	reason := strings.TrimSpace(input.Reason)
	if utf8.RuneCountInString(reason) < minimumReasonLength {
		return EmployeeOperationResult{}, practiceError("validation_error", "Укажите основание изменения не короче 10 символов.")
	}

	document, err := decodeEmployeeDocument(store.employees[index].raw)
	if err != nil {
		return EmployeeOperationResult{}, err
	}
	if employeeDocumentArchived(document) {
		return EmployeeOperationResult{}, practiceError("employee_archived", "Карточка сотрудника удалена и недоступна для изменений.")
	}
	version := jsonInteger(document["version"])
	if version < 1 {
		version = 1
	}
	if input.ExpectedVersion != version {
		return EmployeeOperationResult{}, practiceError("version_conflict", "Карточка сотрудника была изменена. Обновите данные и повторите действие.")
	}

	mentorName := strings.TrimSpace(jsonString(document["displayName"]))
	previousMenteeIDs := jsonStringSlice(document["menteeIds"])
	normalizedMenteeIDs := make([]string, 0, len(input.MenteeIDs))
	seenMenteeIDs := make(map[string]struct{}, len(input.MenteeIDs))
	if input.IsMentor {
		for _, rawMenteeID := range input.MenteeIDs {
			menteeID := strings.TrimSpace(rawMenteeID)
			if menteeID == "" {
				continue
			}
			if menteeID == id {
				return EmployeeOperationResult{}, practiceError("validation_error", "Сотрудник не может быть закреплён сам за собой.")
			}
			if _, duplicate := seenMenteeIDs[menteeID]; duplicate {
				continue
			}
			menteeIndex, exists := store.byID[menteeID]
			if !exists {
				return EmployeeOperationResult{}, practiceError("validation_error", fmt.Sprintf("Сотрудник %q не найден.", menteeID))
			}
			menteeDocument, err := decodeEmployeeDocument(store.employees[menteeIndex].raw)
			if err != nil {
				return EmployeeOperationResult{}, err
			}
			if employeeDocumentArchived(menteeDocument) {
				return EmployeeOperationResult{}, practiceError("validation_error", fmt.Sprintf("Сотрудник %q архивирован.", menteeID))
			}
			for otherIndex := range store.employees {
				otherDocument, err := decodeEmployeeDocument(store.employees[otherIndex].raw)
				if err != nil {
					return EmployeeOperationResult{}, err
				}
				otherID := strings.TrimSpace(jsonString(otherDocument["id"]))
				if otherID == id || !jsonBool(otherDocument["isMentor"]) {
					continue
				}
				if containsString(jsonStringSlice(otherDocument["menteeIds"]), menteeID) {
					return EmployeeOperationResult{}, practiceError("mentee_already_assigned", fmt.Sprintf("Сотрудник %q уже закреплён за другим наставником.", menteeID))
				}
			}
			seenMenteeIDs[menteeID] = struct{}{}
			normalizedMenteeIDs = append(normalizedMenteeIDs, menteeID)
		}
	}

	document["isMentor"] = input.IsMentor
	document["menteeIds"] = normalizedMenteeIDs
	if input.IsMentor {
		document["mentorSupplementByn"] = MentorSupplementByn
	} else {
		document["mentorSupplementByn"] = 0
	}
	document["mentorAssignedBy"] = actor.ID
	document["mentorAssignedAt"] = now.UTC().Format(time.RFC3339Nano)
	document["version"] = version + 1
	document["updatedAt"] = now.UTC().Format(time.RFC3339Nano)
	if err := store.replaceEmployeeLocked(index, document); err != nil {
		return EmployeeOperationResult{}, err
	}

	selected := make(map[string]struct{}, len(normalizedMenteeIDs))
	for _, menteeID := range normalizedMenteeIDs {
		selected[menteeID] = struct{}{}
	}
	affectedMenteeIDs := make(map[string]struct{}, len(previousMenteeIDs)+len(normalizedMenteeIDs))
	for _, menteeID := range previousMenteeIDs {
		affectedMenteeIDs[menteeID] = struct{}{}
	}
	for _, menteeID := range normalizedMenteeIDs {
		affectedMenteeIDs[menteeID] = struct{}{}
	}
	for menteeID := range affectedMenteeIDs {
		menteeIndex, exists := store.byID[menteeID]
		if !exists {
			continue
		}
		menteeDocument, err := decodeEmployeeDocument(store.employees[menteeIndex].raw)
		if err != nil {
			return EmployeeOperationResult{}, err
		}
		assignedMaster := ensureObject(menteeDocument, "assignedMaster")
		changed := false
		if _, keep := selected[menteeID]; keep {
			changed = strings.TrimSpace(jsonString(assignedMaster["id"])) != id ||
				strings.TrimSpace(jsonString(assignedMaster["role"])) != RoleEmployee ||
				strings.TrimSpace(jsonString(assignedMaster["displayName"])) != mentorName
			assignedMaster["id"] = id
			assignedMaster["role"] = RoleEmployee
			assignedMaster["displayName"] = mentorName
		} else if strings.TrimSpace(jsonString(assignedMaster["id"])) == id {
			menteeDocument["assignedMaster"] = map[string]any{}
			changed = true
		}
		if !changed {
			continue
		}
		menteeVersion := jsonInteger(menteeDocument["version"])
		if menteeVersion < 1 {
			menteeVersion = 1
		}
		menteeDocument["version"] = menteeVersion + 1
		menteeDocument["updatedAt"] = now.UTC().Format(time.RFC3339Nano)
		if err := store.replaceEmployeeLocked(menteeIndex, menteeDocument); err != nil {
			return EmployeeOperationResult{}, err
		}
	}
	return EmployeeOperationResult{
		OperationID: fmt.Sprintf("mentor-assignment-%d", now.UnixNano()),
		Status:      "completed", EntityID: id, Version: version + 1,
	}, nil
}

// SetCuratorStatus toggles curator duties for an existing employee.
func (store *EmployeeStore) SetCuratorStatus(id string, input CuratorAssignmentInput, actor ReviewActor, now time.Time) (EmployeeOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	index, exists := store.byID[id]
	if !exists {
		return EmployeeOperationResult{}, practiceError("not_found", fmt.Sprintf("employee %q not found", id))
	}
	if actor.ID == "" || actor.Role == "" {
		return EmployeeOperationResult{}, practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	if !CanActAsHR(actor.Role) {
		return EmployeeOperationResult{}, practiceError("forbidden", "Назначать куратора может только HR или администратор.")
	}
	reason := strings.TrimSpace(input.Reason)
	if utf8.RuneCountInString(reason) < minimumReasonLength {
		return EmployeeOperationResult{}, practiceError("validation_error", "Укажите основание изменения не короче 10 символов.")
	}
	document, err := decodeEmployeeDocument(store.employees[index].raw)
	if err != nil {
		return EmployeeOperationResult{}, err
	}
	if employeeDocumentArchived(document) {
		return EmployeeOperationResult{}, practiceError("employee_archived", "Карточка сотрудника удалена и недоступна для изменений.")
	}
	version := jsonInteger(document["version"])
	if version < 1 {
		version = 1
	}
	if input.ExpectedVersion != version {
		return EmployeeOperationResult{}, practiceError("version_conflict", "Карточка сотрудника была изменена. Обновите данные и повторите действие.")
	}
	document["isCurator"] = input.IsCurator
	document["curatedStudentIds"] = input.StudentIDs
	document["curatorAssignedBy"] = actor.ID
	document["curatorAssignedAt"] = now.UTC().Format(time.RFC3339Nano)
	document["version"] = version + 1
	document["updatedAt"] = now.UTC().Format(time.RFC3339Nano)
	if err := store.replaceEmployeeLocked(index, document); err != nil {
		return EmployeeOperationResult{}, err
	}
	return EmployeeOperationResult{
		OperationID: fmt.Sprintf("curator-assignment-%d", now.UnixNano()),
		Status:      "completed", EntityID: id, Version: version + 1,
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

func jsonString(value any) string {
	text, _ := value.(string)
	return text
}

func jsonBool(value any) bool {
	flag, _ := value.(bool)
	return flag
}

func jsonStringSlice(value any) []string {
	items, ok := value.([]any)
	if !ok {
		if strings, ok := value.([]string); ok {
			return append([]string(nil), strings...)
		}
		return nil
	}
	result := make([]string, 0, len(items))
	for _, item := range items {
		if text := strings.TrimSpace(jsonString(item)); text != "" {
			result = append(result, text)
		}
	}
	return result
}

func containsString(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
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

// SyncTeamMaster updates assignedMaster for every active employee on the team.
func (store *EmployeeStore) SyncTeamMaster(teamID string, master ReviewActor, now time.Time) ([]string, error) {
	if store == nil {
		return nil, nil
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	updated := make([]string, 0)
	timestamp := now.UTC().Format(time.RFC3339Nano)
	for index := range store.employees {
		document, err := decodeEmployeeDocument(store.employees[index].raw)
		if err != nil {
			return nil, err
		}
		if employeeDocumentArchived(document) {
			continue
		}
		if strings.TrimSpace(fmt.Sprint(document["teamId"])) != teamID {
			continue
		}
		assignedMaster := map[string]any{
			"id": master.ID, "role": master.Role, "displayName": master.DisplayName,
		}
		previous, _ := json.Marshal(document["assignedMaster"])
		next, _ := json.Marshal(assignedMaster)
		if string(previous) == string(next) {
			continue
		}
		document["assignedMaster"] = assignedMaster
		version := jsonInteger(document["version"])
		if version < 1 {
			version = 1
		}
		document["version"] = version + 1
		document["updatedAt"] = timestamp
		if err := store.replaceEmployeeLocked(index, document); err != nil {
			return nil, err
		}
		updated = append(updated, fmt.Sprint(document["id"]))
	}
	return updated, nil
}

func matchesQuery(employee employeeProjection, query string) bool {
	return strings.Contains(strings.ToLower(employee.ID), query) ||
		strings.Contains(strings.ToLower(employee.DisplayName), query) ||
		strings.Contains(strings.ToLower(employee.BranchID), query) ||
		strings.Contains(strings.ToLower(employee.Stage.Title), query) ||
		strings.Contains(strings.ToLower(employee.NextStep.Scenario), query)
}
