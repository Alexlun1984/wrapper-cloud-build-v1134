package main

import (
	"fmt"
	"log"

	"github.com/wearminsk-collab/wrapper/backend/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("pilot configuration is invalid: %v", err)
	}
	fmt.Printf(
		"configuration ok: env=%s storage=%s auth=%s tenant=%s seedFixtures=%t\n",
		cfg.Env,
		cfg.StorageMode,
		cfg.AuthMode,
		cfg.TenantID,
		cfg.SeedFixtures,
	)
}
