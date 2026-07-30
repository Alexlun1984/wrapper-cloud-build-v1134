package fixture

import (
	"testing"
	"time"
)

func TestRegistrationRequiresPasswordPolicyAndUniqueEmail(t *testing.T) {
	store := NewRegistrationStore(NewStudentStore(nil), nil)
	now := time.Date(2026, 7, 30, 10, 0, 0, 0, time.UTC)
	if _, err := store.CreateRegistration(RegistrationCreateInput{Email: "new@example.com", FullName: "Новый Студент", Password: "weakpass"}, now); err == nil {
		t.Fatal("expected password policy error")
	}
	input := RegistrationCreateInput{Email: "New@example.com", FullName: "Новый Студент", Password: "Student8"}
	if _, err := store.CreateRegistration(input, now); err != nil {
		t.Fatalf("create registration: %v", err)
	}
	if _, err := store.CreateRegistration(input, now.Add(time.Minute)); err == nil {
		t.Fatal("expected duplicate email error")
	}
}

func TestRegistrationApprovalRequiresCuratorAndEnrollsStudent(t *testing.T) {
	students := NewStudentStore(nil)
	store := NewRegistrationStore(students, nil)
	now := time.Date(2026, 7, 30, 10, 0, 0, 0, time.UTC)
	created, err := store.CreateRegistration(RegistrationCreateInput{
		Email: "approved@example.com", FullName: "Будущий Студент", Password: "Student8",
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	hr := ReviewActor{ID: "HR-01", Role: RoleHR, DisplayName: "HR"}
	if _, err := store.ApproveRegistration(created.EntityID, RegistrationDecisionInput{}, hr, now.Add(time.Minute)); err == nil {
		t.Fatal("expected curator validation error")
	}
	if _, err := store.ApproveRegistration(created.EntityID, RegistrationDecisionInput{
		CuratorID: "CURATOR-01", CuratorName: "Куратор",
	}, hr, now.Add(time.Minute)); err != nil {
		t.Fatalf("approve registration: %v", err)
	}
	student, ok, err := students.GetStudent("STUDENT-000001")
	if err != nil || !ok {
		t.Fatalf("approved student not created: ok=%v err=%v", ok, err)
	}
	if student.Stage != StudentStageTheory || student.Status != StudentStatusInProgress {
		t.Fatalf("unexpected student lifecycle: %#v", student)
	}
}

func TestRejectedRegistrationNeedsReasonAndHRMayAllowRetry(t *testing.T) {
	store := NewRegistrationStore(NewStudentStore(nil), nil)
	now := time.Date(2026, 7, 30, 10, 0, 0, 0, time.UTC)
	created, _ := store.CreateRegistration(RegistrationCreateInput{
		Email: "retry@example.com", FullName: "Повторный Студент", Password: "Student8",
	}, now)
	hr := ReviewActor{ID: "HR-01", Role: RoleHR}
	if _, err := store.RejectRegistration(created.EntityID, RegistrationDecisionInput{}, hr, now); err == nil {
		t.Fatal("expected mandatory internal reason")
	}
	if _, err := store.RejectRegistration(created.EntityID, RegistrationDecisionInput{Reason: "Не завершено входное задание"}, hr, now); err != nil {
		t.Fatal(err)
	}
	if _, err := store.AllowRetry(created.EntityID, hr, now); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateRegistration(RegistrationCreateInput{
		Email: "retry@example.com", FullName: "Повторный Студент", Password: "Student8",
	}, now.Add(time.Hour)); err != nil {
		t.Fatalf("retry should be allowed: %v", err)
	}
}

func TestCuratorRecommendationDoesNotFinalizeEmployment(t *testing.T) {
	store := NewStudentStore(nil)
	student, _, _ := store.GetStudent("STUDENT-01")
	hr := ReviewActor{ID: "HR-01", Role: RoleHR}
	if _, err := store.UpdateStudent(student.ID, StudentUpdateInput{
		Stage: StudentStageDecision, ExpectedVersion: student.Version,
	}, hr, time.Now()); err != nil {
		t.Fatal(err)
	}
	student, _, _ = store.GetStudent(student.ID)
	curator := ReviewActor{ID: student.CuratorID, Role: RoleCurator}
	if _, err := store.UpdateStudent(student.ID, StudentUpdateInput{
		CuratorRecommendation: StudentRecommendationHire, ExpectedVersion: student.Version,
	}, curator, time.Now()); err != nil {
		t.Fatal(err)
	}
	student, _, _ = store.GetStudent(student.ID)
	if student.Status != StudentStatusInProgress || student.CuratorRecommendation != StudentRecommendationHire {
		t.Fatalf("recommendation must not finalize status: %#v", student)
	}
}
