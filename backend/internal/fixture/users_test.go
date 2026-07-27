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
		DisplayName: "Новый мастер", LinkedEmployeeID: "MASTER-03",
		Reason: "Создание учётной записи мастера для филиала №2",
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

func TestCanActAsHRIncludesAdmin(t *testing.T) {
	if !CanActAsHR(RoleAdmin) || CanActAsHR(RoleMaster) {
		t.Fatal("admin must inherit HR access")
	}
}
