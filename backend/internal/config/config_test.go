package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	cfg, err := load(func(string) string { return "" })
	if err != nil {
		t.Fatalf("load defaults: %v", err)
	}
	if cfg.Port != 8080 || cfg.Env != "development" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.EmployeesFixturePath != "../data/fixtures/employees.json" {
		t.Fatalf("fixture path = %q", cfg.EmployeesFixturePath)
	}
	if cfg.PracticalTasksFixturePath != "../data/fixtures/practical-tasks.json" {
		t.Fatalf("task fixture path = %q", cfg.PracticalTasksFixturePath)
	}
}

func TestLoadRejectsInvalidPort(t *testing.T) {
	for _, value := range []string{"not-a-number", "0", "65536", "-1"} {
		t.Run(value, func(t *testing.T) {
			_, err := load(func(key string) string {
				if key == "PORT" {
					return value
				}
				return ""
			})
			if err == nil {
				t.Fatalf("PORT %q must fail", value)
			}
		})
	}
}

func TestLoadReadsOverrides(t *testing.T) {
	values := map[string]string{
		"PORT":                         "9090",
		"ENV":                          "test",
		"APP_VERSION":                  "1.0.0",
		"CONTRACT_VERSION":             "contract-test",
		"EMPLOYEES_FIXTURE_PATH":       "employees-test.json",
		"PRACTICAL_TASKS_FIXTURE_PATH": "tasks-test.json",
		"ALLOWED_ORIGIN":               "http://example.test",
	}
	cfg, err := load(func(key string) string { return values[key] })
	if err != nil {
		t.Fatalf("load overrides: %v", err)
	}
	if cfg.Port != 9090 || cfg.ContractVersion != "contract-test" || cfg.AllowedOrigin != "http://example.test" || cfg.PracticalTasksFixturePath != "tasks-test.json" {
		t.Fatalf("unexpected overrides: %+v", cfg)
	}
}
