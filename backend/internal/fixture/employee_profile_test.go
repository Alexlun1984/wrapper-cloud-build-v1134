package fixture

import (
	"encoding/json"
	"testing"
	"time"
)

func TestEmployeeProfileUpdateReassignsOnlyOpenTasksAndBlocksAccess(t *testing.T) {
	employees, err := NewEmployeeStore([]byte(`[
	  {"id":"EMP-1","displayName":"Иванов Иван","lastName":"Иванов","firstName":"Иван","patronymic":"",
	   "branchId":"MSQ-01","teamId":"TEAM-MSQ-01","employmentStatus":"active","jobTitle":"wrapper","version":1,
	   "access":{"blocked":false},"practice":{"operationsBlocked":false}}
	]`))
	if err != nil {
		t.Fatalf("employees: %v", err)
	}
	_ = NewTeamStore(employees, nil)
	tasks, err := NewPracticalTaskStore([]byte(`[
	  {"id":"PT-OPEN","employee":{"id":"EMP-1"},"attemptNumber":1,"status":"assigned",
	   "assignedReviewer":{"id":"MASTER-01","role":"master","displayName":"Мастер-01"},"auditTrail":[],"version":1},
	  {"id":"PT-CLOSED","employee":{"id":"EMP-1"},"attemptNumber":2,"status":"closed",
	   "assignedReviewer":{"id":"MASTER-01","role":"master","displayName":"Мастер-01"},"auditTrail":[],"version":2}
	]`))
	if err != nil {
		t.Fatalf("tasks: %v", err)
	}
	workflow := NewPracticeWorkflow(tasks, employees)
	now := time.Date(2026, 7, 24, 9, 0, 0, 0, time.UTC)
	result, err := workflow.UpdateEmployeeProfile("EMP-1", EmployeeProfileUpdateInput{
		LastName: "Петров", FirstName: "Пётр", Patronymic: "Иванович",
		BranchID: "MSQ-02", TeamID: "TEAM-MSQ-02", EmploymentStatus: "suspended", JobTitle: "senior_wrapper",
		Reason: "Перевод в другой филиал", ExpectedVersion: 1,
	}, ReviewActor{ID: "HR-01", Role: "hr", DisplayName: "HR-01"}, now)
	if err != nil {
		t.Fatalf("update profile: %v", err)
	}
	if result.Version != 2 || result.MasterID != "MASTER-02" || !result.AccessBlocked {
		t.Fatalf("unexpected result: %+v", result)
	}
	raw, _ := employees.Get("EMP-1")
	var employee map[string]any
	if err := json.Unmarshal(raw, &employee); err != nil {
		t.Fatalf("decode employee: %v", err)
	}
	if employee["displayName"] != "Петров Пётр Иванович" || employee["teamId"] != "TEAM-MSQ-02" || !EmployeeAccessBlocked(raw) {
		t.Fatalf("unexpected employee: %#v", employee)
	}
	openRaw, _ := tasks.Get("PT-OPEN")
	closedRaw, _ := tasks.Get("PT-CLOSED")
	var openTask, closedTask PracticalTask
	_ = json.Unmarshal(openRaw, &openTask)
	_ = json.Unmarshal(closedRaw, &closedTask)
	if openTask.AssignedReviewer.ID != "MASTER-02" || openTask.Version != 2 {
		t.Fatalf("open task was not reassigned: %+v", openTask)
	}
	if closedTask.AssignedReviewer.ID != "MASTER-01" || closedTask.Version != 2 {
		t.Fatalf("closed task changed: %+v", closedTask)
	}
	events, err := tasks.ListAuditEvents(AuditEventFilter{Action: "employee_profile_updated"})
	if err != nil || len(events) != 1 {
		t.Fatalf("profile audit: len=%d err=%v", len(events), err)
	}
	if events[0].Metadata["reassignedOpenTaskCount"] != 1 {
		t.Fatalf("unexpected audit metadata: %#v", events[0].Metadata)
	}
}

func TestEmployeeProfileUpdateRequiresHRReasonAndCurrentVersion(t *testing.T) {
	employees, err := NewEmployeeStore([]byte(`[
	  {"id":"EMP-1","displayName":"Иванов Иван","branchId":"MSQ-01","employmentStatus":"active","jobTitle":"wrapper","version":2}
	]`))
	if err != nil {
		t.Fatalf("employees: %v", err)
	}
	input := EmployeeProfileUpdateInput{
		LastName: "Иванов", FirstName: "Иван", BranchID: "MSQ-01", TeamID: "TEAM-MSQ-01",
		EmploymentStatus: "active", JobTitle: "wrapper", Reason: "Достаточное основание", ExpectedVersion: 2,
	}
	if _, err := employees.UpdateEmployeeProfile("EMP-1", input, ReviewActor{ID: "MASTER-01", Role: "master"}, time.Now()); practiceErrorCode(err) != "forbidden" {
		t.Fatalf("master error = %v", err)
	}
	input.Reason = "Коротко"
	if _, err := employees.UpdateEmployeeProfile("EMP-1", input, ReviewActor{ID: "HR-01", Role: "hr"}, time.Now()); practiceErrorCode(err) != "validation_error" {
		t.Fatalf("reason error = %v", err)
	}
	input.Reason = "Достаточное основание"
	input.ExpectedVersion = 1
	if _, err := employees.UpdateEmployeeProfile("EMP-1", input, ReviewActor{ID: "HR-01", Role: "hr"}, time.Now()); practiceErrorCode(err) != "version_conflict" {
		t.Fatalf("version error = %v", err)
	}
}

func TestEmployeeArchiveSoftDeletesAndBlocksWrites(t *testing.T) {
	employees, err := NewEmployeeStore([]byte(`[
	  {"id":"EMP-1","displayName":"Иванов Иван","branchId":"MSQ-01","employmentStatus":"active","jobTitle":"wrapper","version":1,"archived":false}
	]`))
	if err != nil {
		t.Fatalf("employees: %v", err)
	}
	tasks := NewEmptyPracticalTaskStore()
	workflow := NewPracticeWorkflow(tasks, employees)
	now := time.Date(2026, 7, 24, 12, 0, 0, 0, time.UTC)

	items, summary, err := employees.ListEmployees(EmployeeFilter{})
	if err != nil || len(items) != 1 || summary.Total != 1 {
		t.Fatalf("active list before archive: len=%d summary=%+v err=%v", len(items), summary, err)
	}

	result, err := workflow.ArchiveEmployee("EMP-1", EmployeeArchiveInput{
		Reason: "Дубликат карточки после миграции", ExpectedVersion: 1,
	}, ReviewActor{ID: "HR-01", Role: "hr", DisplayName: "HR-01"}, now)
	if err != nil {
		t.Fatalf("archive: %v", err)
	}
	if !result.Archived || result.Version != 2 {
		t.Fatalf("unexpected archive result: %+v", result)
	}

	items, summary, err = employees.ListEmployees(EmployeeFilter{})
	if err != nil || len(items) != 0 || summary.Total != 0 {
		t.Fatalf("active list after archive: len=%d summary=%+v err=%v", len(items), summary, err)
	}
	archivedItems, _, err := employees.ListEmployees(EmployeeFilter{IncludeArchived: true})
	if err != nil || len(archivedItems) != 1 {
		t.Fatalf("archived list: len=%d err=%v", len(archivedItems), err)
	}

	raw, ok := employees.Get("EMP-1")
	if !ok || !EmployeeArchived(raw) || !EmployeeAccessBlocked(raw) {
		t.Fatalf("employee not archived/blocked")
	}
	if _, err := employees.UpdateEmployeeProfile("EMP-1", EmployeeProfileUpdateInput{
		LastName: "Иванов", FirstName: "Иван", BranchID: "MSQ-01",
		EmploymentStatus: "active", JobTitle: "wrapper", Reason: "Попытка изменить удалённого", ExpectedVersion: 2,
	}, ReviewActor{ID: "HR-01", Role: "hr"}, now); practiceErrorCode(err) != "employee_archived" {
		t.Fatalf("update archived error = %v", err)
	}
	if _, err := workflow.ArchiveEmployee("EMP-1", EmployeeArchiveInput{
		Reason: "Повторное удаление карточки", ExpectedVersion: 2,
	}, ReviewActor{ID: "HR-01", Role: "hr"}, now); practiceErrorCode(err) != "version_conflict" {
		t.Fatalf("re-archive error = %v", err)
	}
	events, err := tasks.ListAuditEvents(AuditEventFilter{Action: "employee_archived"})
	if err != nil || len(events) != 1 {
		t.Fatalf("archive audit: len=%d err=%v", len(events), err)
	}
}

func practiceErrorCode(err error) string {
	if domain, ok := err.(*PracticeError); ok {
		return domain.Code
	}
	return ""
}
