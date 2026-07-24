package fixture

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const employeeProfileReasonMinLength = 10

type EmployeeProfileUpdateInput struct {
	LastName         string `json:"lastName"`
	FirstName        string `json:"firstName"`
	Patronymic       string `json:"patronymic"`
	BranchID         string `json:"branchId"`
	EmploymentStatus string `json:"employmentStatus"`
	JobTitle         string `json:"jobTitle"`
	Reason           string `json:"reason"`
	ExpectedVersion  int    `json:"expectedVersion"`
}

type EmployeeBranch struct {
	ID          string      `json:"id"`
	Title       string      `json:"title"`
	TeamID      string      `json:"teamId"`
	Master      ReviewActor `json:"master"`
	DisplayRank int         `json:"-"`
}

type EmployeeReferenceItem struct {
	Code  string `json:"code"`
	Title string `json:"title"`
}

var employeeBranches = map[string]EmployeeBranch{
	"MSQ-01": {
		ID: "MSQ-01", Title: "Филиал №1", TeamID: "TEAM-MSQ-01", DisplayRank: 1,
		Master: ReviewActor{ID: "MASTER-01", Role: "master", DisplayName: "Мастер-01"},
	},
	"MSQ-02": {
		ID: "MSQ-02", Title: "Филиал №2", TeamID: "TEAM-MSQ-02", DisplayRank: 2,
		Master: ReviewActor{ID: "MASTER-02", Role: "master", DisplayName: "Мастер-02"},
	},
}

var employeeStatusTitles = map[string]string{
	"new":       "Новый",
	"probation": "На испытательном сроке",
	"active":    "Активный",
	"suspended": "Приостановлен",
	"dismissed": "Уволен",
}

var employeeJobTitles = map[string]string{
	"candidate":      "Кандидат",
	"trainee":        "Стажёр",
	"wrapper":        "Оклейщик",
	"senior_wrapper": "Старший оклейщик",
	"master":         "Мастер",
	"curator":        "Куратор",
	"hr":             "HR",
	"planner":        "Планировщик",
}

func EmployeeBranches() []EmployeeBranch {
	return []EmployeeBranch{employeeBranches["MSQ-01"], employeeBranches["MSQ-02"]}
}

func EmployeeStatuses() []EmployeeReferenceItem {
	return []EmployeeReferenceItem{
		{Code: "new", Title: employeeStatusTitles["new"]},
		{Code: "probation", Title: employeeStatusTitles["probation"]},
		{Code: "active", Title: employeeStatusTitles["active"]},
		{Code: "suspended", Title: employeeStatusTitles["suspended"]},
		{Code: "dismissed", Title: employeeStatusTitles["dismissed"]},
	}
}

func EmployeeJobTitles() []EmployeeReferenceItem {
	order := []string{"candidate", "trainee", "wrapper", "senior_wrapper", "master", "curator", "hr", "planner"}
	items := make([]EmployeeReferenceItem, 0, len(order))
	for _, code := range order {
		items = append(items, EmployeeReferenceItem{Code: code, Title: employeeJobTitles[code]})
	}
	return items
}

func EmployeeBranchByID(id string) (EmployeeBranch, bool) {
	branch, ok := employeeBranches[strings.TrimSpace(id)]
	return branch, ok
}

func EmployeeStatusTitle(status string) (string, bool) {
	title, ok := employeeStatusTitles[strings.TrimSpace(status)]
	return title, ok
}

func EmployeeJobTitle(code string) (string, bool) {
	title, ok := employeeJobTitles[strings.TrimSpace(code)]
	return title, ok
}

func EmployeeStatusBlocksAccess(status string) bool {
	return status == "suspended" || status == "dismissed"
}

// EmployeeAccessBlocked reads the persisted access policy from an employee DTO.
func EmployeeAccessBlocked(raw json.RawMessage) bool {
	var document map[string]any
	if json.Unmarshal(raw, &document) != nil {
		return false
	}
	if access, ok := document["access"].(map[string]any); ok {
		if blocked, ok := access["blocked"].(bool); ok {
			return blocked
		}
	}
	if blocked, ok := document["learningAccessBlocked"].(bool); ok {
		return blocked
	}
	status, _ := document["employmentStatus"].(string)
	return EmployeeStatusBlocksAccess(status)
}

// IsAccessBlocked reports whether an employee is blocked by HR status.
func (store *EmployeeStore) IsAccessBlocked(id string) (bool, bool) {
	raw, ok := store.Get(id)
	if !ok {
		return false, false
	}
	return EmployeeAccessBlocked(raw), true
}

func (store *EmployeeStore) UpdateEmployeeProfile(id string, input EmployeeProfileUpdateInput, actor ReviewActor, now time.Time) (EmployeeOperationResult, error) {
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
		return EmployeeOperationResult{}, practiceError("forbidden", "Редактировать анкету сотрудника может только HR.")
	}

	lastName := strings.TrimSpace(input.LastName)
	firstName := strings.TrimSpace(input.FirstName)
	patronymic := strings.TrimSpace(input.Patronymic)
	reason := strings.TrimSpace(input.Reason)
	if err := validateEmployeeNamePart("Фамилия", lastName, true); err != nil {
		return EmployeeOperationResult{}, err
	}
	if err := validateEmployeeNamePart("Имя", firstName, true); err != nil {
		return EmployeeOperationResult{}, err
	}
	if err := validateEmployeeNamePart("Отчество", patronymic, false); err != nil {
		return EmployeeOperationResult{}, err
	}
	branch, ok := EmployeeBranchByID(input.BranchID)
	if !ok {
		return EmployeeOperationResult{}, practiceError("validation_error", "Неизвестный филиал. Допустимы MSQ-01 и MSQ-02.")
	}
	statusTitle, ok := EmployeeStatusTitle(input.EmploymentStatus)
	if !ok {
		return EmployeeOperationResult{}, practiceError("validation_error", "Неизвестный статус сотрудника.")
	}
	jobTitle, ok := EmployeeJobTitle(input.JobTitle)
	if !ok {
		return EmployeeOperationResult{}, practiceError("validation_error", "Неизвестная должность сотрудника.")
	}
	if utf8.RuneCountInString(reason) < employeeProfileReasonMinLength {
		return EmployeeOperationResult{}, practiceError("validation_error", "Укажите основание изменения не короче 10 символов.")
	}
	if utf8.RuneCountInString(reason) > 1000 {
		return EmployeeOperationResult{}, practiceError("validation_error", "Основание изменения не должно превышать 1000 символов.")
	}

	document, err := decodeEmployeeDocument(store.employees[index].raw)
	if err != nil {
		return EmployeeOperationResult{}, err
	}
	version := jsonInteger(document["version"])
	if version < 1 {
		version = 1
	}
	if input.ExpectedVersion != version {
		return EmployeeOperationResult{}, practiceError("version_conflict", "Карточка сотрудника была изменена. Обновите данные и повторите действие.")
	}

	displayName := strings.Join(nonEmptyStrings(lastName, firstName, patronymic), " ")
	changed := false
	changed = assignIfChanged(document, "lastName", lastName) || changed
	changed = assignIfChanged(document, "firstName", firstName) || changed
	changed = assignIfChanged(document, "patronymic", patronymic) || changed
	changed = assignIfChanged(document, "displayName", displayName) || changed
	changed = assignIfChanged(document, "branchId", branch.ID) || changed
	changed = assignIfChanged(document, "branchTitle", branch.Title) || changed
	changed = assignIfChanged(document, "teamId", branch.TeamID) || changed
	changed = assignIfChanged(document, "employmentStatus", input.EmploymentStatus) || changed
	changed = assignIfChanged(document, "employmentStatusLabel", statusTitle) || changed
	changed = assignIfChanged(document, "jobTitle", input.JobTitle) || changed
	changed = assignIfChanged(document, "jobTitleLabel", jobTitle) || changed

	assignedMaster := map[string]any{
		"id": branch.Master.ID, "role": branch.Master.Role, "displayName": branch.Master.DisplayName,
	}
	previousMaster, _ := json.Marshal(document["assignedMaster"])
	nextMaster, _ := json.Marshal(assignedMaster)
	if string(previousMaster) != string(nextMaster) {
		document["assignedMaster"] = assignedMaster
		changed = true
	}

	blocked := EmployeeStatusBlocksAccess(input.EmploymentStatus)
	access := ensureObject(document, "access")
	changed = assignIfChanged(access, "blocked", blocked) || changed
	changed = assignIfChanged(access, "reason", blockedAccessReason(input.EmploymentStatus)) || changed
	access["updatedAt"] = now.UTC().Format(time.RFC3339Nano)
	practice := ensureObject(document, "practice")
	changed = assignIfChanged(practice, "operationsBlocked", blocked) || changed
	changed = assignIfChanged(document, "learningAccessBlocked", blocked) || changed

	if !changed {
		return EmployeeOperationResult{}, practiceError("validation_error", "В анкете нет изменений для сохранения.")
	}
	document["version"] = version + 1
	document["updatedAt"] = now.UTC().Format(time.RFC3339Nano)
	if err := store.replaceEmployeeLocked(index, document); err != nil {
		return EmployeeOperationResult{}, err
	}
	return EmployeeOperationResult{
		OperationID: fmt.Sprintf("employee-profile-update-%d", now.UnixNano()),
		Status:      "completed", EntityID: id, Version: version + 1,
		EmploymentStatus: input.EmploymentStatus, BranchID: branch.ID,
		TeamID: branch.TeamID, MasterID: branch.Master.ID, AccessBlocked: blocked,
	}, nil
}

func validateEmployeeNamePart(label, value string, required bool) error {
	length := utf8.RuneCountInString(value)
	if required && length == 0 {
		return practiceError("validation_error", label+" обязательна.")
	}
	if length > 100 {
		return practiceError("validation_error", label+" не должна превышать 100 символов.")
	}
	for _, symbol := range value {
		if symbol < 32 || symbol == 127 {
			return practiceError("validation_error", label+" содержит недопустимые символы.")
		}
	}
	return nil
}

func nonEmptyStrings(values ...string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value != "" {
			result = append(result, value)
		}
	}
	return result
}

func assignIfChanged(document map[string]any, key string, value any) bool {
	previous, _ := json.Marshal(document[key])
	next, _ := json.Marshal(value)
	if string(previous) == string(next) {
		return false
	}
	document[key] = value
	return true
}

func blockedAccessReason(status string) string {
	switch status {
	case "suspended":
		return "Доступ приостановлен HR."
	case "dismissed":
		return "Сотрудник уволен."
	default:
		return ""
	}
}
