package duckdbstore

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func TestLocalAccountCredentialsPersistAndBlockedUserCannotAuthenticate(t *testing.T) {
	ctx := context.Background()
	databasePath := filepath.Join(t.TempDir(), "pilot-accounts.duckdb")
	now := time.Date(2026, 7, 29, 12, 0, 0, 0, time.UTC)
	store, err := Open(ctx, Options{
		DatabasePath:     databasePath,
		TenantID:         "TENANT-PILOT",
		RequirePasswords: true,
	})
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	if err := store.EnsureBootstrapAdmin(
		ctx,
		"ADMIN-PILOT",
		"admin@pilot.example",
		"Pilot Administrator",
		"AdminPilot9!Secure",
		now,
	); err != nil {
		store.Close()
		t.Fatalf("bootstrap administrator: %v", err)
	}
	account, ok, err := store.AuthenticateCredentials(" ADMIN@PILOT.EXAMPLE ", "AdminPilot9!Secure")
	if err != nil || !ok {
		store.Close()
		t.Fatalf("authenticate bootstrap administrator: ok=%v err=%v", ok, err)
	}
	if account.ID != "ADMIN-PILOT" || account.Role != fixture.RoleAdmin {
		store.Close()
		t.Fatalf("unexpected bootstrap account: %+v", account)
	}
	if _, ok, err := store.AuthenticateCredentials("admin@pilot.example", "wrong password"); err != nil || ok {
		store.Close()
		t.Fatalf("wrong password accepted: ok=%v err=%v", ok, err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}

	reopened, err := Open(ctx, Options{
		DatabasePath:     databasePath,
		TenantID:         "TENANT-PILOT",
		RequirePasswords: true,
	})
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	defer reopened.Close()
	if _, ok, err := reopened.AuthenticateCredentials("admin@pilot.example", "AdminPilot9!Secure"); err != nil || !ok {
		t.Fatalf("persisted credentials unavailable: ok=%v err=%v", ok, err)
	}
	if _, err := reopened.UpdateUser("ADMIN-PILOT", fixture.UserUpdateInput{
		Status:          fixture.UserStatusBlocked,
		Reason:          "Account blocked by pilot security check.",
		ExpectedVersion: 1,
	}, fixture.ReviewActor{
		ID: "ADMIN-PILOT", Role: fixture.RoleAdmin, DisplayName: "Pilot Administrator",
	}, now.Add(time.Minute)); err != nil {
		t.Fatalf("block administrator: %v", err)
	}
	if _, ok, err := reopened.AuthenticateCredentials("admin@pilot.example", "AdminPilot9!Secure"); err != nil || ok {
		t.Fatalf("blocked account authenticated: ok=%v err=%v", ok, err)
	}
}
