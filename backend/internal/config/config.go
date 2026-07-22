package config

import (
	"fmt"
	"os"
	"strconv"
)

const (
	defaultPort                  = 8080
	defaultEnv                   = "development"
	defaultVersion               = "0.2.0"
	defaultContractVersion       = "development-draft-2026-07-22-v2"
	defaultEmployeesFixture      = "../data/fixtures/employees.json"
	defaultPracticalTasksFixture = "../data/fixtures/practical-tasks.json"
	defaultAllowedOrigin         = "http://localhost:3000"
)

// Config holds runtime settings loaded from environment variables.
type Config struct {
	Port                      int
	Env                       string
	Version                   string
	ContractVersion           string
	EmployeesFixturePath      string
	PracticalTasksFixturePath string
	AllowedOrigin             string
}

// Load reads configuration from the process environment.
func Load() (Config, error) {
	return load(os.Getenv)
}

func load(getenv func(string) string) (Config, error) {
	port := defaultPort
	if raw := getenv("PORT"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("invalid PORT %q: %w", raw, err)
		}
		port = parsed
	}
	if port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("PORT must be between 1 and 65535, got %d", port)
	}

	return Config{
		Port:                      port,
		Env:                       valueOrDefault(getenv("ENV"), defaultEnv),
		Version:                   valueOrDefault(getenv("APP_VERSION"), defaultVersion),
		ContractVersion:           valueOrDefault(getenv("CONTRACT_VERSION"), defaultContractVersion),
		EmployeesFixturePath:      valueOrDefault(getenv("EMPLOYEES_FIXTURE_PATH"), defaultEmployeesFixture),
		PracticalTasksFixturePath: valueOrDefault(getenv("PRACTICAL_TASKS_FIXTURE_PATH"), defaultPracticalTasksFixture),
		AllowedOrigin:             valueOrDefault(getenv("ALLOWED_ORIGIN"), defaultAllowedOrigin),
	}, nil
}

func valueOrDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
