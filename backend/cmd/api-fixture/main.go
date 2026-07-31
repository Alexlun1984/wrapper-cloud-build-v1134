package main

import (
	"log"
	"os"

	"github.com/wearminsk-collab/wrapper/backend/internal/config"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
	"github.com/wearminsk-collab/wrapper/backend/internal/handler"
	"github.com/wearminsk-collab/wrapper/backend/internal/rag"
	"github.com/wearminsk-collab/wrapper/backend/internal/server"
)

const defaultMaterialEmbeddingsPath = "../data/embeddings/materials.json"

// loadMaterialIndex loads the embeddings file produced by cmd/embed-materials,
// if one exists. Its absence just means /api/v1/ai/materials/search stays
// unregistered — run `go run ./cmd/embed-materials` once to enable it.
func loadMaterialIndex() *rag.Index {
	path := os.Getenv("MATERIAL_EMBEDDINGS_PATH")
	if path == "" {
		path = defaultMaterialEmbeddingsPath
	}
	provider := rag.NewProviderFromEnv()
	index, err := rag.LoadIndex(path, provider)
	if err != nil {
		log.Printf("material search disabled: %v (run `go run ./cmd/embed-materials` to enable)", err)
		return nil
	}
	return index
}

// api-fixture starts the real HTTP handlers with in-memory fixture storage.
// It is intended for offline frontend/API acceptance when DuckDB modules are
// unavailable. Persistent and transactional behavior remains covered by the
// regular cmd/api binary and its integration tests.
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if cfg.StorageMode != "fixture" {
		log.Fatalf("api-fixture requires STORAGE_MODE=fixture, got %q", cfg.StorageMode)
	}

	employees, err := fixture.LoadEmployees(cfg.EmployeesFixturePath)
	if err != nil {
		log.Fatalf("employees fixture: %v", err)
	}
	tasks, err := fixture.LoadPracticalTasks(cfg.PracticalTasksFixturePath)
	if err != nil {
		log.Fatalf("practical tasks fixture: %v", err)
	}

	workflow := fixture.NewPracticeWorkflow(tasks, employees)
	catalog := fixture.NewCatalogStore(employees, tasks)
	teams := fixture.NewTeamStore(employees, tasks)
	notifications := fixture.NewNotificationStore()
	practiceRequests := fixture.NewPracticeRequestWorkflow(fixture.NewEmptyPracticeRequestStore(), workflow)
	practiceRequests.Notifications = notifications
	users := fixture.NewUserStore(tasks)
	news := fixture.NewNewsStore(tasks)
	settings := fixture.NewSettingsStore(cfg.TenantID, tasks)
	students := fixture.NewStudentStore(tasks)
	materialIndex := loadMaterialIndex()
	chat := rag.NewChatServiceFromEnv(materialIndex)
	chatHistory := handler.NewMemoryChatHistoryStore()
	srv, err := server.New(cfg, employees, tasks, workflow, workflow, catalog, teams, practiceRequests, users, news, settings, students, notifications, materialIndex, chat, chatHistory)

	if err != nil {
		log.Fatalf("build HTTP server: %v", err)
	}

	log.Printf("offline fixture API listening on http://localhost:%d (version=%s)", cfg.Port, cfg.Version)
	if err := server.ListenAndServe(srv); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
