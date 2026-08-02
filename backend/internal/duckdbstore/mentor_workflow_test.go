package duckdbstore

import (
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func TestMentorAssignmentPersistsMenteesSupplementAndEmployeeCapabilities(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "mentor-workflow.duckdb")
	store := openSeededStore(t, databasePath)
	now := time.Date(2026, 8, 2, 12, 0, 0, 0, time.UTC)
	hr := fixture.ReviewActor{ID: "HR-01", Role: fixture.RoleHR, DisplayName: "HR-01"}

	result, err := store.SetMentorStatus("EMP-040", fixture.MentorAssignmentInput{
		IsMentor: true, MenteeIDs: []string{"EMP-013"},
		Reason: "Обновление закрепления наставника", ExpectedVersion: 1,
	}, hr, now)
	if err != nil {
		t.Fatalf("set mentor status: %v", err)
	}
	if result.Version != 2 {
		t.Fatalf("mentor version = %d, want 2", result.Version)
	}

	mentor := decodeMentorEmployee(t, store, "EMP-040")
	if !mentor.IsMentor || mentor.MentorSupplementByn != fixture.MentorSupplementByn {
		t.Fatalf("persisted mentor capability = %+v", mentor)
	}
	if len(mentor.MenteeIDs) != 1 || mentor.MenteeIDs[0] != "EMP-013" {
		t.Fatalf("persisted mentees = %v", mentor.MenteeIDs)
	}
	assigned := decodeMentorEmployee(t, store, "EMP-013")
	if assigned.AssignedMaster.ID != "EMP-040" || assigned.AssignedMaster.Role != fixture.RoleEmployee {
		t.Fatalf("assigned mentor = %+v", assigned.AssignedMaster)
	}
	removed := decodeMentorEmployee(t, store, "EMP-011")
	if removed.AssignedMaster.ID != "" {
		t.Fatalf("removed mentee still assigned to %q", removed.AssignedMaster.ID)
	}
	if got := scalarCount(t, store, "SELECT COUNT(*) FROM operations WHERE operation_id = ? AND status = 'completed'", result.OperationID); got != 1 {
		t.Fatalf("completed operation count = %d, want 1", got)
	}
	if got := scalarCount(t, store, "SELECT COUNT(*) FROM audit_events WHERE operation_id = ?", result.OperationID); got < 2 {
		t.Fatalf("audit event count = %d, want at least 2", got)
	}

	attestation, err := store.RecordAttestation("EMP-013", fixture.AttestationInput{
		Status: fixture.AttestationStatusPassed, Score: 90, Comment: "Аттестация пройдена",
		ExpectedVersion: 1,
	}, fixture.ReviewActor{ID: "EMP-040", Role: fixture.RoleEmployee, DisplayName: mentor.DisplayName}, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("mentor employee records attestation: %v", err)
	}
	if attestation.AttestationStatus != fixture.AttestationStatusPassed {
		t.Fatalf("attestation result = %+v", attestation)
	}

	assignment, err := store.AssignTask("EMP-013", fixture.PracticalTaskAssignmentInput{
		Title: "Проверка наставником", KitCode: "MENTOR-TEST",
		DueAt: now.Add(48 * time.Hour).Format(time.RFC3339), CriteriaVersion: "v1",
		Criteria:        []fixture.PracticeCriterionDefinition{{ID: "quality", Label: "Качество", Required: true}},
		ExpectedVersion: assigned.Version,
	}, fixture.ReviewActor{ID: "EMP-040", Role: fixture.RoleEmployee, DisplayName: mentor.DisplayName}, now.Add(2*time.Minute))
	if err != nil {
		t.Fatalf("mentor employee assigns task: %v", err)
	}
	taskPayload, ok, err := store.GetPracticalTask(assignment.EntityID)
	if err != nil || !ok {
		t.Fatalf("get assigned task: ok=%v err=%v", ok, err)
	}
	var task struct {
		AssignedReviewer struct {
			ID   string `json:"id"`
			Role string `json:"role"`
		} `json:"assignedReviewer"`
	}
	if err := json.Unmarshal(taskPayload, &task); err != nil {
		t.Fatalf("decode assigned task: %v", err)
	}
	if task.AssignedReviewer.ID != "EMP-040" || task.AssignedReviewer.Role != fixture.RoleEmployee {
		t.Fatalf("assigned reviewer = %+v", task.AssignedReviewer)
	}
}

type mentorEmployeeDocument struct {
	ID                  string   `json:"id"`
	DisplayName         string   `json:"displayName"`
	Version             int      `json:"version"`
	IsMentor            bool     `json:"isMentor"`
	MentorSupplementByn int      `json:"mentorSupplementByn"`
	MenteeIDs           []string `json:"menteeIds"`
	AssignedMaster      struct {
		ID   string `json:"id"`
		Role string `json:"role"`
	} `json:"assignedMaster"`
}

func decodeMentorEmployee(t *testing.T, store *Store, id string) mentorEmployeeDocument {
	t.Helper()
	payload, ok, err := store.GetEmployee(id)
	if err != nil || !ok {
		t.Fatalf("get employee %s: ok=%v err=%v", id, ok, err)
	}
	var document mentorEmployeeDocument
	if err := json.Unmarshal(payload, &document); err != nil {
		t.Fatalf("decode employee %s: %v", id, err)
	}
	return document
}
