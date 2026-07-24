package fixture

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

func TestTeamStoreCRUDAndProtectsUsedTeam(t *testing.T) {
	employees, err := NewEmployeeStore([]byte(`[
	  {"id":"EMP-1","displayName":"Сотрудник-01","teamId":"TEAM-MSQ-01","branchId":"MSQ-01"}
	]`))
	if err != nil {
		t.Fatal(err)
	}
	tasks, err := NewPracticalTaskStore([]byte(`[
	  {"id":"PT-1","employee":{"id":"EMP-1"},"attemptNumber":1,"status":"closed","version":1}
	]`))
	if err != nil {
		t.Fatal(err)
	}
	store := NewTeamStore(employees, tasks)
	actor := ReviewActor{ID: "HR-01", Role: "hr", DisplayName: "HR-01"}
	now := time.Date(2026, 7, 24, 12, 0, 0, 0, time.UTC)

	created, err := store.CreateTeam(TeamCreateInput{
		ID: "TEAM-ALPHA", Title: "Команда Альфа", BranchID: "MSQ-01", MasterID: "MASTER-03",
		Reason: "Создание новой команды филиала",
	}, actor, now)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	updated, err := store.UpdateTeam(created.EntityID, TeamUpdateInput{
		Title: "Команда Альфа+", BranchID: "MSQ-01", MasterID: "MASTER-01", Status: TeamCatalogActive,
		Reason: "Смена мастера команды", ExpectedVersion: 1,
	}, actor, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	archived, err := store.ArchiveTeam(created.EntityID, TeamArchiveInput{
		Reason: "Команда расформирована после пилота", ExpectedVersion: updated.Version,
	}, actor, now.Add(2*time.Minute))
	if err != nil {
		t.Fatalf("archive: %v", err)
	}
	if !archived.Archived || archived.Version != 3 {
		t.Fatalf("archived: %+v", archived)
	}
	if _, err := store.ArchiveTeam("TEAM-MSQ-01", TeamArchiveInput{
		Reason: "Попытка архивировать занятую команду", ExpectedVersion: 1,
	}, actor, now); practiceErrorCode(err) != "team_in_use" {
		t.Fatalf("usage error=%v", err)
	}
	events, _ := tasks.ListAuditEvents(AuditEventFilter{EntityType: "team"})
	if len(events) != 3 {
		t.Fatalf("audit events=%d", len(events))
	}
}

func TestUpdateTeamSyncsMemberMaster(t *testing.T) {
	employees, err := NewEmployeeStore([]byte(`[
	  {"id":"EMP-1","displayName":"Иванов Иван","lastName":"Иванов","firstName":"Иван","patronymic":"",
	   "branchId":"MSQ-01","teamId":"TEAM-MSQ-01","employmentStatus":"active","jobTitle":"wrapper","version":1,
	   "assignedMaster":{"id":"MASTER-01","role":"master","displayName":"Мастер-01"}}
	]`))
	if err != nil {
		t.Fatal(err)
	}
	tasks, err := NewPracticalTaskStore([]byte(`[
	  {"id":"PT-1","employee":{"id":"EMP-1"},"attemptNumber":1,"status":"submitted","version":1,
	   "assignedReviewer":{"id":"MASTER-01","role":"master","displayName":"Мастер-01"}}
	]`))
	if err != nil {
		t.Fatal(err)
	}
	store := NewTeamStore(employees, tasks)
	actor := ReviewActor{ID: "HR-01", Role: "hr", DisplayName: "HR-01"}
	now := time.Date(2026, 7, 24, 12, 0, 0, 0, time.UTC)
	if _, err := store.UpdateTeam("TEAM-MSQ-01", TeamUpdateInput{
		Title: "Команда филиала №1", BranchID: "MSQ-01", MasterID: "MASTER-03", Status: TeamCatalogActive,
		Reason: "Смена мастера с синхронизацией состава", ExpectedVersion: 1,
	}, actor, now); err != nil {
		t.Fatalf("update: %v", err)
	}
	raw, ok := employees.Get("EMP-1")
	if !ok {
		t.Fatal("employee missing")
	}
	document, err := decodeEmployeeDocument(raw)
	if err != nil {
		t.Fatal(err)
	}
	master, _ := document["assignedMaster"].(map[string]any)
	if fmt.Sprint(master["id"]) != "MASTER-03" {
		t.Fatalf("assignedMaster=%v", master)
	}
	taskRaw, ok := tasks.Get("PT-1")
	if !ok {
		t.Fatal("task missing")
	}
	var task PracticalTask
	if err := json.Unmarshal(taskRaw, &task); err != nil {
		t.Fatal(err)
	}
	if task.AssignedReviewer.ID != "MASTER-03" {
		t.Fatalf("reviewer=%s", task.AssignedReviewer.ID)
	}
}

func TestEmployeeProfileAssignsTeamMaster(t *testing.T) {
	employees, err := NewEmployeeStore([]byte(`[
	  {"id":"EMP-1","displayName":"Иванов Иван","lastName":"Иванов","firstName":"Иван","patronymic":"",
	   "branchId":"MSQ-01","teamId":"TEAM-MSQ-01","employmentStatus":"active","jobTitle":"wrapper","version":1,
	   "assignedMaster":{"id":"MASTER-01","role":"master","displayName":"Мастер-01"}}
	]`))
	if err != nil {
		t.Fatal(err)
	}
	tasks := NewEmptyPracticalTaskStore()
	_ = NewTeamStore(employees, tasks)
	now := time.Date(2026, 7, 24, 12, 0, 0, 0, time.UTC)
	result, err := employees.UpdateEmployeeProfile("EMP-1", EmployeeProfileUpdateInput{
		LastName: "Иванов", FirstName: "Иван", BranchID: "MSQ-01", TeamID: "TEAM-MSQ-02",
		EmploymentStatus: "active", JobTitle: "wrapper", Reason: "Перевод в другую команду", ExpectedVersion: 1,
	}, ReviewActor{ID: "HR-01", Role: "hr"}, now)
	if practiceErrorCode(err) != "validation_error" {
		t.Fatalf("expected branch/team mismatch, got %v result=%+v", err, result)
	}
	result, err = employees.UpdateEmployeeProfile("EMP-1", EmployeeProfileUpdateInput{
		LastName: "Иванов", FirstName: "Иван", BranchID: "MSQ-02", TeamID: "TEAM-MSQ-02",
		EmploymentStatus: "active", JobTitle: "wrapper", Reason: "Перевод в другую команду", ExpectedVersion: 1,
	}, ReviewActor{ID: "HR-01", Role: "hr"}, now)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if result.TeamID != "TEAM-MSQ-02" || result.MasterID != "MASTER-02" {
		t.Fatalf("unexpected assignment: %+v", result)
	}
}
