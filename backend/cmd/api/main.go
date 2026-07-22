package main

import (
	"log"

	"github.com/wearminsk-collab/wrapper/backend/internal/config"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
	"github.com/wearminsk-collab/wrapper/backend/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	employees, err := fixture.LoadEmployees(cfg.EmployeesFixturePath)
	if err != nil {
		log.Fatalf("employees fixture: %v", err)
	}
	tasks, err := fixture.LoadPracticalTasks(cfg.PracticalTasksFixturePath)
	if err != nil {
		log.Fatalf("practical tasks fixture: %v", err)
	}

	srv := server.New(cfg, employees, tasks)
	log.Printf("api listening on http://localhost:%d (env=%s, version=%s)", cfg.Port, cfg.Env, cfg.Version)
	if err := server.ListenAndServe(srv); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
