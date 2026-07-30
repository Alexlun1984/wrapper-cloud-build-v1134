//go:build cgo

package main

import (
	"context"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/config"
	"github.com/wearminsk-collab/wrapper/backend/internal/duckdbstore"
	"github.com/wearminsk-collab/wrapper/backend/internal/handler"
)

func openDuckDBStorage(ctx context.Context, cfg config.Config) (
	handler.EmployeeRepository,
	handler.PracticalTaskRepository,
	handler.PracticeWorkflow,
	handler.EmployeeWorkflow,
	handler.CatalogService,
	handler.TeamService,
	handler.UserService,
	handler.NewsService,
	handler.SettingsService,
	handler.StudentService,
	handler.ChatHistoryRepository,
	func() error,
	error,
) {
	store, err := duckdbstore.Open(ctx, duckdbstore.Options{
		DatabasePath:     cfg.DatabasePath,
		TenantID:         cfg.TenantID,
		RequirePasswords: cfg.AuthMode == "local_accounts",
	})
	if err != nil {
		return nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, err
	}
	if cfg.SeedFixtures {
		if err := store.SeedFixtures(ctx, cfg.EmployeesFixturePath, cfg.PracticalTasksFixturePath); err != nil {
			_ = store.Close()
			return nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, err
		}
		if err := store.SeedDefaultUsers(ctx); err != nil {
			_ = store.Close()
			return nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, err
		}
	}
	if cfg.AuthMode == "local_accounts" {
		if err := store.EnsureBootstrapAdmin(
			ctx,
			cfg.BootstrapAdminID,
			cfg.BootstrapAdminEmail,
			cfg.BootstrapAdminName,
			cfg.BootstrapAdminPassword,
			time.Now().UTC(),
		); err != nil {
			_ = store.Close()
			return nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, err
		}
	}
	return store, store, store, store, store, store, store, store, store, store, store, store.Close, nil
}
