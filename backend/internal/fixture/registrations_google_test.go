package fixture

import (
	"testing"
	"time"
)

func TestSignInWithGoogleRequiresHRApproval(t *testing.T) {
	store := NewRegistrationStore(NewStudentStore(nil), nil)
	now := time.Date(2026, 7, 31, 12, 0, 0, 0, time.UTC)

	first, err := store.SignInWithGoogle("user@gmail.com", "Тест Юзер", "google-sub-1", now)
	if err != nil {
		t.Fatalf("first google sign-in: %v", err)
	}
	if first.Status != RegistrationStatusPending || first.RegistrationID == "" {
		t.Fatalf("expected pending registration, got %+v", first)
	}

	again, err := store.SignInWithGoogle("user@gmail.com", "Тест Юзер", "google-sub-1", now.Add(time.Minute))
	if err != nil || again.Status != RegistrationStatusPending || again.RegistrationID != first.RegistrationID {
		t.Fatalf("repeat pending: %+v err=%v", again, err)
	}

	hr := ReviewActor{ID: "HR-01", Role: RoleHR, DisplayName: "HR"}
	if _, err := store.ApproveRegistration(first.RegistrationID, RegistrationDecisionInput{
		CuratorID: "EMP-036", CuratorName: "Куратор",
	}, hr, now.Add(2*time.Minute)); err != nil {
		t.Fatalf("approve: %v", err)
	}

	approved, err := store.SignInWithGoogle("user@gmail.com", "Тест Юзер", "google-sub-1", now.Add(3*time.Minute))
	if err != nil || approved.Status != RegistrationStatusApproved || approved.StudentID == "" {
		t.Fatalf("expected approved access, got %+v err=%v", approved, err)
	}
}
