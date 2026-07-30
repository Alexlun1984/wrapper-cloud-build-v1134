//go:build !cgo

package main

import (
	"context"
	"fmt"

	"github.com/wearminsk-collab/wrapper/backend/internal/config"
	"github.com/wearminsk-collab/wrapper/backend/internal/handler"
)

func openDuckDBStorage(_ context.Context, _ config.Config) (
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
	return nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, fmt.Errorf(
		"STORAGE_MODE=duckdb requires CGO and a C toolchain. Use STORAGE_MODE=fixture on this machine, or install gcc and rebuild with CGO_ENABLED=1",
	)
}
