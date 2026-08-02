package fixture

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

const mentorAssignmentEmployees = `[
  {"id":"EMP-MENTOR","displayName":"Наставник Один","branchId":"MSQ-01","version":1,"isMentor":false,"menteeIds":[],"archived":false},
  {"id":"EMP-OTHER","displayName":"Наставник Два","branchId":"MSQ-01","version":1,"isMentor":false,"menteeIds":[],"archived":false},
  {"id":"EMP-MENTEE","displayName":"Сотрудник","branchId":"MSQ-01","version":1,"isMentor":false,"menteeIds":[],"archived":false}
]`

func employeeDocumentForTest(t *testing.T, store *EmployeeStore, id string) map[string]any {
	t.Helper()
	raw, ok := store.Get(id)
	if !ok {
		t.Fatalf("employee %s not found", id)
	}
	var document map[string]any
	if err := json.Unmarshal(raw, &document); err != nil {
		t.Fatalf("decode employee %s: %v", id, err)
	}
	return document
}

func TestSetMentorStatusSynchronizesMenteesAndSupplement(t *testing.T) {
	store, err := NewEmployeeStore([]byte(mentorAssignmentEmployees))
	if err != nil {
		t.Fatalf("new employee store: %v", err)
	}
	now := time.Date(2026, 8, 2, 12, 0, 0, 0, time.UTC)
	actor := ReviewActor{ID: "HR-01", Role: RoleHR, DisplayName: "HR"}

	result, err := store.SetMentorStatus("EMP-MENTOR", MentorAssignmentInput{
		IsMentor: true, MenteeIDs: []string{"EMP-MENTEE", "EMP-MENTEE"},
		Reason: "Назначение наставником", ExpectedVersion: 1,
	}, actor, now)
	if err != nil {
		t.Fatalf("assign mentor: %v", err)
	}
	if result.Version != 2 {
		t.Fatalf("mentor version = %d, want 2", result.Version)
	}
	mentor := employeeDocumentForTest(t, store, "EMP-MENTOR")
	if !jsonBool(mentor["isMentor"]) || jsonInteger(mentor["mentorSupplementByn"]) != MentorSupplementByn {
		t.Fatalf("unexpected mentor projection: %#v", mentor)
	}
	if got := jsonStringSlice(mentor["menteeIds"]); len(got) != 1 || got[0] != "EMP-MENTEE" {
		t.Fatalf("mentee ids = %#v", got)
	}
	mentee := employeeDocumentForTest(t, store, "EMP-MENTEE")
	assignedMaster := ensureObject(mentee, "assignedMaster")
	if jsonString(assignedMaster["id"]) != "EMP-MENTOR" || jsonString(assignedMaster["role"]) != RoleEmployee {
		t.Fatalf("assigned master = %#v", assignedMaster)
	}
	if !store.IsMentorOf("EMP-MENTOR", "EMP-MENTEE") {
		t.Fatal("mentor relationship was not persisted")
	}

	_, err = store.SetMentorStatus("EMP-OTHER", MentorAssignmentInput{
		IsMentor: true, MenteeIDs: []string{"EMP-MENTEE"},
		Reason: "Повторное назначение", ExpectedVersion: 1,
	}, actor, now)
	if err == nil || !strings.Contains(err.Error(), "другим наставником") {
		t.Fatalf("duplicate assignment error = %v", err)
	}

	_, err = store.SetMentorStatus("EMP-MENTOR", MentorAssignmentInput{
		IsMentor: false, Reason: "Снятие полномочий", ExpectedVersion: 2,
	}, actor, now)
	if err != nil {
		t.Fatalf("remove mentor: %v", err)
	}
	mentor = employeeDocumentForTest(t, store, "EMP-MENTOR")
	if jsonBool(mentor["isMentor"]) || jsonInteger(mentor["mentorSupplementByn"]) != 0 {
		t.Fatalf("mentor was not removed: %#v", mentor)
	}
	mentee = employeeDocumentForTest(t, store, "EMP-MENTEE")
	if assigned := ensureObject(mentee, "assignedMaster"); jsonString(assigned["id"]) != "" {
		t.Fatalf("mentee assignment was not cleared: %#v", assigned)
	}
}

func TestSetMentorStatusRejectsSelfAndUnknownMentees(t *testing.T) {
	store, err := NewEmployeeStore([]byte(mentorAssignmentEmployees))
	if err != nil {
		t.Fatalf("new employee store: %v", err)
	}
	actor := ReviewActor{ID: "HR-01", Role: RoleHR}
	for _, menteeID := range []string{"EMP-MENTOR", "EMP-MISSING"} {
		_, err := store.SetMentorStatus("EMP-MENTOR", MentorAssignmentInput{
			IsMentor: true, MenteeIDs: []string{menteeID},
			Reason: "Проверка назначения", ExpectedVersion: 1,
		}, actor, time.Now())
		if err == nil {
			t.Fatalf("mentee %s must be rejected", menteeID)
		}
	}
}
