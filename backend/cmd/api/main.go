package main

import (
	"context"
	"log"

	"github.com/wearminsk-collab/wrapper/backend/internal/config"
	"github.com/wearminsk-collab/wrapper/backend/internal/duckdbstore"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
	"github.com/wearminsk-collab/wrapper/backend/internal/handler"
	"github.com/wearminsk-collab/wrapper/backend/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	var employees handler.EmployeeRepository
	var tasks handler.PracticalTaskRepository
	var workflow handler.PracticeWorkflow
	var employeeWorkflow handler.EmployeeWorkflow
	var catalog handler.CatalogService
	var closeStorage func() error

	switch cfg.StorageMode {
	case "duckdb":
		store, err := duckdbstore.Open(context.Background(), duckdbstore.Options{
			DatabasePath: cfg.DatabasePath,
			TenantID:     cfg.TenantID,
		})
		if err != nil {
			log.Fatalf("duckdb storage: %v", err)
		}
		if cfg.SeedFixtures {
			if err := store.SeedFixtures(context.Background(), cfg.EmployeesFixturePath, cfg.PracticalTasksFixturePath); err != nil {
				_ = store.Close()
				log.Fatalf("seed duckdb storage: %v", err)
			}
		}
		employees, tasks, workflow, employeeWorkflow, catalog = store, store, store, store, store
		closeStorage = store.Close
	case "fixture":
		employeeFixtures, err := fixture.LoadEmployees(cfg.EmployeesFixturePath)
		if err != nil {
			log.Fatalf("employees fixture: %v", err)
		}
		taskFixtures, err := fixture.LoadPracticalTasks(cfg.PracticalTasksFixturePath)
		if err != nil {
			log.Fatalf("practical tasks fixture: %v", err)
		}
		employees, tasks = employeeFixtures, taskFixtures
		fixtureWorkflow := fixture.NewPracticeWorkflow(taskFixtures, employeeFixtures)
		workflow = fixtureWorkflow
		employeeWorkflow = fixtureWorkflow
		catalog = fixture.NewCatalogStore(employeeFixtures, taskFixtures)
		closeStorage = func() error { return nil }
	default:
		log.Fatalf("unsupported storage mode %q", cfg.StorageMode)
	}
	defer func() {
		if err := closeStorage(); err != nil {
			log.Printf("close storage: %v", err)
		}
	}()

	srv, err := server.New(cfg, employees, tasks, workflow, employeeWorkflow, catalog)
	if err != nil {
		log.Fatalf("build HTTP server: %v", err)
	}
	log.Printf("api listening on http://localhost:%d (env=%s, version=%s, storage=%s)", cfg.Port, cfg.Env, cfg.Version, cfg.StorageMode)
	if err := server.ListenAndServe(srv); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
