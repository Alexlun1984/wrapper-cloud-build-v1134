package fixture

import (
	"testing"
	"time"
)

func TestUserStoreCreateAndBlock(t *testing.T) {
	audit := &PracticalTaskStore{}
	store := NewUserStore(audit)
	now := time.Date(2026, 7, 27, 12, 0, 0, 0, time.UTC)
	actor := ReviewActor{ID: "ADMIN-01", Role: RoleAdmin, DisplayName: "Admin"}

	_, err := store.CreateUser(UserCreateInput{
		ID: "USER-NEW-01", Email: "new@wrapper.local", Role: RoleMaster,
		DisplayName: "Новый мастер",
		Reason:      "Создание учётной записи мастера для филиала №2",
	}, actor, now)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	_, err = store.UpdateUser("USER-NEW-01", UserUpdateInput{
		Status: UserStatusBlocked, Reason: "Блокировка после увольнения сотрудника из системы", ExpectedVersion: 1,
	}, actor, now)
	if err != nil {
		t.Fatalf("block user: %v", err)
	}

	events, err := audit.ListAuditEvents(AuditEventFilter{EntityType: "user_account"})
	if err != nil || len(events) < 2 {
		t.Fatalf("expected user audit events, got %d err=%v", len(events), err)
	}
}

func TestUserStoreListFilters(t *testing.T) {
	store := NewUserStore(nil)

	byEmail, err := store.ListUsers(UserListFilter{Query: "employee@"})
	if err != nil || len(byEmail) != 1 || byEmail[0].ID != "EMP-011" {
		t.Fatalf("query by email: %+v err=%v", byEmail, err)
	}

	blocked, err := store.ListUsers(UserListFilter{Status: UserStatusBlocked})
	if err != nil || len(blocked) != 0 {
		t.Fatalf("blocked filter should be empty, got %d err=%v", len(blocked), err)
	}

	hrOnly, err := store.ListUsers(UserListFilter{Role: RoleHR})
	if err != nil || len(hrOnly) != 1 || hrOnly[0].ID != "HR-01" {
		t.Fatalf("role filter: %+v err=%v", hrOnly, err)
	}

	all, err := store.ListUsers(UserListFilter{})
	if err != nil || len(all) != 6 {
		t.Fatalf("unfiltered list: %d err=%v", len(all), err)
	}
}

func TestCanApproveRegistrationsIsIndependentFromHRRole(t *testing.T) {
	hr := ReviewActor{ID: "HR-01", Role: RoleHR, DisplayName: "HR", Email: "hr@wrapper.local"}
	owner := ReviewActor{
		ID: "STUDENT-OWNER", Role: RoleApprover, DisplayName: "Owner",
		Email: DefaultRegistrationApproverEmail,
	}
	if CanApproveRegistrations(hr, []string{DefaultRegistrationApproverEmail}) {
		t.Fatal("HR role alone must not approve")
	}
	if !CanApproveRegistrations(owner, []string{DefaultRegistrationApproverEmail}) {
		t.Fatal("allowlisted email must approve")
	}
	if CanApproveRegistrations(owner, []string{"other@example.com"}) {
		t.Fatal("non-listed email must not approve")
	}
}

func TestCanActAsHRIncludesAdmin(t *testing.T) {
	if !CanActAsHR(RoleAdmin) || CanActAsHR(RoleMaster) {
		t.Fatal("admin must inherit HR access")
	}
}
