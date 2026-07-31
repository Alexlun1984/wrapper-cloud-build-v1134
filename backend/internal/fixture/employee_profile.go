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
	LastName             string `json:"lastName"`
	FirstName            string `json:"firstName"`
	Patronymic           string `json:"patronymic"`
	BranchID             string `json:"branchId"`
	TeamID               string `json:"teamId"`
	EmploymentStatus     string `json:"employmentStatus"`
	JobTitle             string `json:"jobTitle"`
	ManagerComment       string `json:"managerComment"`
	ExpertAssessment     string `json:"expertAssessment"`
	WorkQualities        string `json:"workQualities"`
	PlannedEndDate       string `json:"plannedEndDate"`
	HRDevelopmentComment string `json:"hrDevelopmentComment"`
	Comments             string `json:"comments"`
	Reason               string `json:"reason"`
	ExpectedVersion      int    `json:"expectedVersion"`
}

// EmployeeArchiveInput soft-deletes an employee card (archive) without hard delete.
type EmployeeArchiveInput struct {
	Reason          string `json:"reason"`
	ExpectedVersion int    `json:"expectedVersion"`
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
		ID: "MSQ-01", Title: "Производство", TeamID: "TEAM-PRODUCTION", DisplayRank: 1,
		Master: ReviewActor{ID: "EMP-040", Role: "master", DisplayName: "Шабан Денис Александрович"},
	},
	"MSQ-02": {
		ID: "MSQ-02", Title: "Филиал №2", TeamID: "TEAM-MSQ-02", DisplayRank: 2,
		Master: ReviewActor{ID: "EMP-036", Role: "master", DisplayName: "Трачум Денис Васильевич"},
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
	"master":         "Наставник",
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
	if employeeDocumentArchived(document) {
		return true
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

// EmployeeArchived reports whether the employee card was soft-deleted.
func EmployeeArchived(raw json.RawMessage) bool {
	var document map[string]any
	if json.Unmarshal(raw, &document) != nil {
		return false
	}
	return employeeDocumentArchived(document)
}

func employeeDocumentArchived(document map[string]any) bool {
	archived, _ := document["archived"].(bool)
	return archived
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
	if actor.ID == "" || actor.Role == "" {
		return EmployeeOperationResult{}, practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	if !CanActAsHR(actor.Role) {
		return EmployeeOperationResult{}, practiceError("forbidden", "Редактировать анкету сотрудника может только HR.")
	}

	lastName := strings.TrimSpace(input.LastName)
	firstName := strings.TrimSpace(input.FirstName)
	patronymic := strings.TrimSpace(input.Patronymic)
	managerComment := strings.TrimSpace(input.ManagerComment)
	expertAssessment := strings.TrimSpace(input.ExpertAssessment)
	workQualities := strings.TrimSpace(input.WorkQualities)
	plannedEndDate := strings.TrimSpace(input.PlannedEndDate)
	hrDevelopmentComment := strings.TrimSpace(input.HRDevelopmentComment)
	comments := strings.TrimSpace(input.Comments)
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
	teamID := strings.TrimSpace(input.TeamID)
	if teamID == "" {
		teamID = branch.TeamID
	}
	team, err := store.resolveTeamForProfile(teamID, branch.ID)
	if err != nil {
		return EmployeeOperationResult{}, err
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
	for label, value := range map[string]string{
		"Комментарий руководителя": managerComment,
		"Экспертная оценка":        expertAssessment,
		"Рабочие качества":         workQualities,
		"Комментарий HR":           hrDevelopmentComment,
	} {
		if utf8.RuneCountInString(value) > 3000 {
			return EmployeeOperationResult{}, practiceError("validation_error", label+" не должен превышать 3000 символов.")
		}
	}
	// Комментарии hold a running log of dated meeting notes (imported from source
	// plans), which can legitimately run well past the 3000-char cap used for the
	// other single-purpose assessment fields above.
	if utf8.RuneCountInString(comments) > 10000 {
		return EmployeeOperationResult{}, practiceError("validation_error", "Комментарии не должны превышать 10000 символов.")
	}
	if plannedEndDate != "" {
		if _, err := time.Parse("2006-01-02", plannedEndDate); err != nil {
			return EmployeeOperationResult{}, practiceError("validation_error", "Срок плана развития должен быть датой.")
		}
	}

	store.mu.Lock()
	defer store.mu.Unlock()

	index, exists := store.byID[id]
	if !exists {
		return EmployeeOperationResult{}, practiceError("not_found", fmt.Sprintf("employee %q not found", id))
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

	displayName := strings.Join(nonEmptyStrings(lastName, firstName, patronymic), " ")
	changed := false
	changed = assignIfChanged(document, "lastName", lastName) || changed
	changed = assignIfChanged(document, "firstName", firstName) || changed
	changed = assignIfChanged(document, "patronymic", patronymic) || changed
	changed = assignIfChanged(document, "displayName", displayName) || changed
	changed = assignIfChanged(document, "branchId", branch.ID) || changed
	changed = assignIfChanged(document, "branchTitle", branch.Title) || changed
	changed = assignIfChanged(document, "teamId", team.ID) || changed
	changed = assignIfChanged(document, "teamTitle", team.Title) || changed
	changed = assignIfChanged(document, "employmentStatus", input.EmploymentStatus) || changed
	changed = assignIfChanged(document, "employmentStatusLabel", statusTitle) || changed
	changed = assignIfChanged(document, "jobTitle", input.JobTitle) || changed
	changed = assignIfChanged(document, "jobTitleLabel", jobTitle) || changed
	changed = assignIfChanged(document, "managerComment", managerComment) || changed
	changed = assignIfChanged(document, "expertAssessment", expertAssessment) || changed
	changed = assignIfChanged(document, "workQualities", workQualities) || changed
	changed = assignIfChanged(document, "hrDevelopmentComment", hrDevelopmentComment) || changed
	changed = assignIfChanged(document, "comments", comments) || changed
	stage := ensureObject(document, "stage")
	if plannedEndDate == "" {
		changed = assignIfChanged(stage, "plannedEndDate", nil) || changed
	} else {
		changed = assignIfChanged(stage, "plannedEndDate", plannedEndDate) || changed
	}

	assignedMaster := map[string]any{
		"id": team.Master.ID, "role": team.Master.Role, "displayName": team.Master.DisplayName,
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
		TeamID: team.ID, MasterID: team.Master.ID, AccessBlocked: blocked,
	}, nil
}

func (store *EmployeeStore) resolveTeamForProfile(teamID, branchID string) (Team, error) {
	teams := store.teamsCatalog()
	if teams == nil {
		branch, ok := EmployeeBranchByID(branchID)
		if !ok {
			return Team{}, practiceError("validation_error", "Неизвестный филиал.")
		}
		if teamID != "" && teamID != branch.TeamID {
			return Team{}, practiceError("validation_error", "Справочник команд недоступен для выбранной команды.")
		}
		return Team{
			ID: branch.TeamID, Title: branch.Title, BranchID: branch.ID, BranchTitle: branch.Title,
			MasterID: branch.Master.ID, Master: branch.Master, Status: TeamCatalogActive,
		}, nil
	}
	team, ok, err := teams.GetTeam(teamID)
	if err != nil {
		return Team{}, err
	}
	if !ok {
		return Team{}, practiceError("validation_error", "Неизвестная команда.")
	}
	if team.Status == TeamCatalogArchived {
		return Team{}, practiceError("validation_error", "Нельзя назначить архивную команду.")
	}
	if team.BranchID != branchID {
		return Team{}, practiceError("validation_error", "Команда должна относиться к выбранному филиалу.")
	}
	return team, nil
}

func (store *EmployeeStore) teamsCatalog() *TeamStore {
	store.mu.RLock()
	defer store.mu.RUnlock()
	return store.teams
}

// SetTeams wires the team catalog used for employee assignment.
func (store *EmployeeStore) SetTeams(teams *TeamStore) {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.teams = teams
}

// TeamByID looks up a team from the bound catalog.
func (store *EmployeeStore) TeamByID(id string) (Team, bool, error) {
	teams := store.teamsCatalog()
	if teams == nil {
		return Team{}, false, nil
	}
	return teams.GetTeam(id)
}

// ArchiveEmployee soft-deletes an employee card: hides it from the default HR list,
// blocks access and further mutations, and keeps history for audit.
func (store *EmployeeStore) ArchiveEmployee(id string, input EmployeeArchiveInput, actor ReviewActor, now time.Time) (EmployeeOperationResult, error) {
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
		return EmployeeOperationResult{}, practiceError("forbidden", "Удалять карточки сотрудников может только HR.")
	}
	reason := strings.TrimSpace(input.Reason)
	if utf8.RuneCountInString(reason) < employeeProfileReasonMinLength {
		return EmployeeOperationResult{}, practiceError("validation_error", "Укажите основание удаления не короче 10 символов.")
	}
	if utf8.RuneCountInString(reason) > 1000 {
		return EmployeeOperationResult{}, practiceError("validation_error", "Основание удаления не должно превышать 1000 символов.")
	}

	document, err := decodeEmployeeDocument(store.employees[index].raw)
	if err != nil {
		return EmployeeOperationResult{}, err
	}
	if employeeDocumentArchived(document) {
		return EmployeeOperationResult{}, practiceError("version_conflict", "Карточка сотрудника уже удалена.")
	}
	version := jsonInteger(document["version"])
	if version < 1 {
		version = 1
	}
	if input.ExpectedVersion != version {
		return EmployeeOperationResult{}, practiceError("version_conflict", "Карточка сотрудника была изменена. Обновите данные и повторите действие.")
	}

	timestamp := now.UTC().Format(time.RFC3339Nano)
	document["archived"] = true
	document["archivedAt"] = timestamp
	document["archivedReason"] = reason
	access := ensureObject(document, "access")
	access["blocked"] = true
	access["reason"] = "Карточка сотрудника удалена."
	access["updatedAt"] = timestamp
	practice := ensureObject(document, "practice")
	practice["operationsBlocked"] = true
	document["learningAccessBlocked"] = true
	document["version"] = version + 1
	document["updatedAt"] = timestamp
	if err := store.replaceEmployeeLocked(index, document); err != nil {
		return EmployeeOperationResult{}, err
	}
	return EmployeeOperationResult{
		OperationID: fmt.Sprintf("employee-archive-%d", now.UnixNano()),
		Status:      "completed", EntityID: id, Version: version + 1,
		AccessBlocked: true, Archived: true,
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
