package fixture

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	TeamCatalogActive   = "active"
	TeamCatalogInactive = "inactive"
	TeamCatalogArchived = "archived"
)

var teamIDPattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]{2,63}$`)

type Team struct {
	ID          string      `json:"id"`
	Title       string      `json:"title"`
	BranchID    string      `json:"branchId"`
	BranchTitle string      `json:"branchTitle"`
	MasterID    string      `json:"masterId"`
	Master      ReviewActor `json:"master"`
	Status      string      `json:"status"`
	Version     int         `json:"version"`
	CreatedAt   string      `json:"createdAt"`
	UpdatedAt   string      `json:"updatedAt"`
}

type TeamCreateInput struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	BranchID string `json:"branchId"`
	MasterID string `json:"masterId"`
	Reason   string `json:"reason"`
}

type TeamUpdateInput struct {
	Title           string `json:"title"`
	BranchID        string `json:"branchId"`
	MasterID        string `json:"masterId"`
	Status          string `json:"status"`
	Reason          string `json:"reason"`
	ExpectedVersion int    `json:"expectedVersion"`
}

type TeamArchiveInput struct {
	Reason          string `json:"reason"`
	ExpectedVersion int    `json:"expectedVersion"`
}

type TeamOperationResult struct {
	OperationID string `json:"operationId"`
	Status      string `json:"status"`
	EntityID    string `json:"entityId"`
	Version     int    `json:"version"`
	Archived    bool   `json:"archived,omitempty"`
}

type TeamStore struct {
	mu        sync.RWMutex
	teams     map[string]Team
	employees *EmployeeStore
	audit     *PracticalTaskStore
}

var knownMasters = map[string]ReviewActor{
	"MASTER-01": {ID: "MASTER-01", Role: "master", DisplayName: "Александр Петров"},
	"MASTER-02": {ID: "MASTER-02", Role: "master", DisplayName: "Михаил Смирнов"},
	"MASTER-03": {ID: "MASTER-03", Role: "master", DisplayName: "Евгений Ковалёв"},
}

func KnownMasters() []ReviewActor {
	order := []string{"MASTER-01", "MASTER-02", "MASTER-03"}
	items := make([]ReviewActor, 0, len(order))
	for _, id := range order {
		items = append(items, knownMasters[id])
	}
	return items
}

func MasterByID(id string) (ReviewActor, bool) {
	master, ok := knownMasters[strings.TrimSpace(id)]
	return master, ok
}

func NewTeamStore(employees *EmployeeStore, audit *PracticalTaskStore) *TeamStore {
	now := time.Date(2026, 7, 24, 0, 0, 0, 0, time.UTC).Format(time.RFC3339Nano)
	items := []Team{
		defaultTeam("TEAM-MSQ-01", "Команда филиала №1", "MSQ-01", "MASTER-01", now),
		defaultTeam("TEAM-MSQ-02", "Команда филиала №2", "MSQ-02", "MASTER-02", now),
	}
	teams := make(map[string]Team, len(items))
	for _, item := range items {
		teams[item.ID] = item
	}
	store := &TeamStore{teams: teams, employees: employees, audit: audit}
	if employees != nil {
		employees.SetTeams(store)
	}
	return store
}

func NewTeamStoreWithItems(items []Team) *TeamStore {
	teams := make(map[string]Team, len(items))
	for _, item := range items {
		teams[item.ID] = item
	}
	return &TeamStore{teams: teams}
}

func defaultTeam(id, title, branchID, masterID, timestamp string) Team {
	branch, _ := EmployeeBranchByID(branchID)
	master, _ := MasterByID(masterID)
	return Team{
		ID: id, Title: title, BranchID: branchID, BranchTitle: branch.Title,
		MasterID: masterID, Master: master, Status: TeamCatalogActive,
		Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp,
	}
}

func (store *TeamStore) BindEmployees(employees *EmployeeStore) {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.employees = employees
	if employees != nil {
		employees.SetTeams(store)
	}
}

func (store *TeamStore) ListTeams(includeArchived bool) ([]Team, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	items := make([]Team, 0, len(store.teams))
	for _, team := range store.teams {
		if !includeArchived && team.Status == TeamCatalogArchived {
			continue
		}
		items = append(items, team)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].BranchID == items[j].BranchID {
			return items[i].ID < items[j].ID
		}
		return items[i].BranchID < items[j].BranchID
	})
	return items, nil
}

func (store *TeamStore) GetTeam(id string) (Team, bool, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	team, ok := store.teams[id]
	return team, ok, nil
}

func (store *TeamStore) CreateTeam(input TeamCreateInput, actor ReviewActor, now time.Time) (TeamOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateTeamActor(actor); err != nil {
		return TeamOperationResult{}, err
	}
	id := strings.ToUpper(strings.TrimSpace(input.ID))
	title := strings.TrimSpace(input.Title)
	reason := strings.TrimSpace(input.Reason)
	if !teamIDPattern.MatchString(id) {
		return TeamOperationResult{}, practiceError("validation_error", "ID команды обязателен: 3–64 заглавных латинских символа, цифры, дефис или подчёркивание.")
	}
	if _, exists := store.teams[id]; exists {
		return TeamOperationResult{}, practiceError("already_exists", "Команда с таким ID уже существует.")
	}
	branch, master, err := validateTeamFields(title, input.BranchID, input.MasterID, reason)
	if err != nil {
		return TeamOperationResult{}, err
	}
	timestamp := now.UTC().Format(time.RFC3339Nano)
	team := Team{
		ID: id, Title: title, BranchID: branch.ID, BranchTitle: branch.Title,
		MasterID: master.ID, Master: master, Status: TeamCatalogActive,
		Version: 1, CreatedAt: timestamp, UpdatedAt: timestamp,
	}
	store.teams[id] = team
	result := TeamOperationResult{OperationID: fmt.Sprintf("team-create-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: 1}
	store.appendAudit(result, "team_created", actor, nil, team, reason, now)
	return result, nil
}

func (store *TeamStore) UpdateTeam(id string, input TeamUpdateInput, actor ReviewActor, now time.Time) (TeamOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateTeamActor(actor); err != nil {
		return TeamOperationResult{}, err
	}
	team, exists := store.teams[id]
	if !exists {
		return TeamOperationResult{}, practiceError("not_found", fmt.Sprintf("team %q not found", id))
	}
	if team.Status == TeamCatalogArchived {
		return TeamOperationResult{}, practiceError("version_conflict", "Архивную команду нельзя редактировать.")
	}
	if input.ExpectedVersion != team.Version {
		return TeamOperationResult{}, practiceError("version_conflict", "Команда была изменена. Обновите данные и повторите действие.")
	}
	status := strings.TrimSpace(input.Status)
	if status != TeamCatalogActive && status != TeamCatalogInactive {
		return TeamOperationResult{}, practiceError("validation_error", "Статус команды должен быть active или inactive.")
	}
	branch, master, err := validateTeamFields(strings.TrimSpace(input.Title), input.BranchID, input.MasterID, strings.TrimSpace(input.Reason))
	if err != nil {
		return TeamOperationResult{}, err
	}
	before := team
	team.Title = strings.TrimSpace(input.Title)
	team.BranchID = branch.ID
	team.BranchTitle = branch.Title
	team.MasterID = master.ID
	team.Master = master
	team.Status = status
	if before.Title == team.Title && before.BranchID == team.BranchID && before.MasterID == team.MasterID && before.Status == team.Status {
		return TeamOperationResult{}, practiceError("validation_error", "В команде нет изменений для сохранения.")
	}
	team.Version++
	team.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	store.teams[id] = team
	result := TeamOperationResult{OperationID: fmt.Sprintf("team-update-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: team.Version}
	store.appendAudit(result, "team_updated", actor, before, team, input.Reason, now)
	if before.MasterID != team.MasterID && store.employees != nil {
		employeeIDs, err := store.employees.SyncTeamMaster(id, master, now)
		if err != nil {
			return TeamOperationResult{}, err
		}
		if store.audit != nil {
			for _, employeeID := range employeeIDs {
				store.audit.ReassignOpenTasks(employeeID, master, actor, now)
			}
		}
	}
	return result, nil
}

func (store *TeamStore) ArchiveTeam(id string, input TeamArchiveInput, actor ReviewActor, now time.Time) (TeamOperationResult, error) {
	if err := validateTeamActor(actor); err != nil {
		return TeamOperationResult{}, err
	}
	reason := strings.TrimSpace(input.Reason)
	if utf8.RuneCountInString(reason) < minimumReasonLength {
		return TeamOperationResult{}, practiceError("validation_error", "Укажите основание архивирования не короче 10 символов.")
	}

	store.mu.RLock()
	team, exists := store.teams[id]
	store.mu.RUnlock()
	if !exists {
		return TeamOperationResult{}, practiceError("not_found", fmt.Sprintf("team %q not found", id))
	}
	if store.teamInUse(team) {
		return TeamOperationResult{}, practiceError("team_in_use", "Команда используется в карточках сотрудников и не может быть архивирована.")
	}

	store.mu.Lock()
	defer store.mu.Unlock()
	team, exists = store.teams[id]
	if !exists {
		return TeamOperationResult{}, practiceError("not_found", fmt.Sprintf("team %q not found", id))
	}
	if input.ExpectedVersion != team.Version {
		return TeamOperationResult{}, practiceError("version_conflict", "Команда была изменена. Обновите данные и повторите действие.")
	}
	if team.Status == TeamCatalogArchived {
		return TeamOperationResult{}, practiceError("version_conflict", "Команда уже находится в архиве.")
	}
	before := team
	team.Status = TeamCatalogArchived
	team.Version++
	team.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	store.teams[id] = team
	result := TeamOperationResult{OperationID: fmt.Sprintf("team-archive-%d", now.UnixNano()), Status: "completed", EntityID: id, Version: team.Version, Archived: true}
	store.appendAudit(result, "team_archived", actor, before, team, reason, now)
	return result, nil
}

func validateTeamActor(actor ReviewActor) error {
	if actor.ID == "" || actor.Role == "" {
		return practiceError("unauthorized", "Для операции нужен аутентифицированный пользователь.")
	}
	if !CanActAsHR(actor.Role) {
		return practiceError("forbidden", "Управлять командами может только HR.")
	}
	return nil
}

func validateTeamFields(title, branchID, masterID, reason string) (EmployeeBranch, ReviewActor, error) {
	if title == "" || utf8.RuneCountInString(title) > 200 {
		return EmployeeBranch{}, ReviewActor{}, practiceError("validation_error", "Название команды обязательно и не должно превышать 200 символов.")
	}
	branch, ok := EmployeeBranchByID(branchID)
	if !ok {
		return EmployeeBranch{}, ReviewActor{}, practiceError("validation_error", "Неизвестный филиал. Допустимы MSQ-01 и MSQ-02.")
	}
	master, ok := MasterByID(masterID)
	if !ok {
		return EmployeeBranch{}, ReviewActor{}, practiceError("validation_error", "Неизвестный наставник.")
	}
	if utf8.RuneCountInString(reason) < minimumReasonLength || utf8.RuneCountInString(reason) > 1000 {
		return EmployeeBranch{}, ReviewActor{}, practiceError("validation_error", "Основание изменения должно содержать 10–1000 символов.")
	}
	return branch, master, nil
}

func (store *TeamStore) teamInUse(team Team) bool {
	if store.employees == nil {
		return false
	}
	items, err := store.employees.List(EmployeeFilter{Scope: "all", IncludeArchived: true})
	if err != nil {
		return false
	}
	for _, raw := range items {
		var document struct {
			TeamID string `json:"teamId"`
		}
		if json.Unmarshal(raw, &document) == nil && document.TeamID == team.ID {
			return true
		}
	}
	return false
}

func (store *TeamStore) appendAudit(result TeamOperationResult, action string, actor ReviewActor, before, after any, reason string, now time.Time) {
	if store.audit == nil {
		return
	}
	store.audit.AppendAuditEvent(AuditEvent{
		EventID: result.OperationID + "-team", OperationID: result.OperationID,
		EntityType: "team", EntityID: result.EntityID, Action: action,
		Actor:      AuditActor{ID: actor.ID, Role: actor.Role, DisplayName: actor.DisplayName},
		OccurredAt: now.UTC().Format(time.RFC3339Nano),
		Metadata:   map[string]any{"reason": strings.TrimSpace(reason), "before": before, "after": after},
	})
}
