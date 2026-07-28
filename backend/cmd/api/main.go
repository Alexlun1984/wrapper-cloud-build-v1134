package main

import (
	"context"
	"log"

	"github.com/wearminsk-collab/wrapper/backend/internal/config"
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
	var teams handler.TeamService
	var practiceRequests handler.PracticeRequestService
	var users handler.UserService
	var news handler.NewsService
	var settings handler.SettingsService
	var students handler.StudentService
	var closeStorage func() error

	switch cfg.StorageMode {
	case "duckdb":
		employees, tasks, workflow, employeeWorkflow, catalog, teams, users, news, settings, students, closeStorage, err = openDuckDBStorage(context.Background(), cfg)
		if err != nil {
			log.Fatalf("duckdb storage: %v", err)
		}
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
		teams = fixture.NewTeamStore(employeeFixtures, taskFixtures)
		practiceRequests = fixture.NewPracticeRequestWorkflow(fixture.NewEmptyPracticeRequestStore(), fixtureWorkflow)
		users = fixture.NewUserStore(taskFixtures)
		news = fixture.NewNewsStore(taskFixtures)
		settings = fixture.NewSettingsStore(cfg.TenantID, taskFixtures)
		students = fixture.NewStudentStore(taskFixtures)
		closeStorage = func() error { return nil }
	default:
		log.Fatalf("unsupported storage mode %q", cfg.StorageMode)
	}
	defer func() {
		if err := closeStorage(); err != nil {
			log.Printf("close storage: %v", err)
		}
	}()

	notifications := fixture.NewNotificationStore()
	srv, err := server.New(cfg, employees, tasks, workflow, employeeWorkflow, catalog, teams, practiceRequests, users, news, settings, students, notifications)
	if err != nil {
		log.Fatalf("build HTTP server: %v", err)
	}
	log.Printf("api listening on http://localhost:%d (env=%s, version=%s, storage=%s)", cfg.Port, cfg.Env, cfg.Version, cfg.StorageMode)
	if err := server.ListenAndServe(srv); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
