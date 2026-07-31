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
	if cfg.AuthMode != "dev_static" || cfg.DevMasterID != "EMP-040" || cfg.DevMasterToken == "" {
		t.Fatalf("unexpected auth defaults: %+v", cfg)
	}
	if cfg.DevHRID != "HR-01" || cfg.DevHRToken == "" || cfg.DevHRToken == cfg.DevMasterToken {
		t.Fatalf("unexpected HR auth defaults: %+v", cfg)
	}
	if cfg.DevEmployeeID != "EMP-011" || cfg.DevEmployeeToken == "" || cfg.DevEmployeeToken == cfg.DevMasterToken || cfg.UploadDirectory != "../data/uploads" {
		t.Fatalf("unexpected employee/media defaults: %+v", cfg)
	}
	if cfg.StorageMode != "duckdb" || cfg.DatabasePath != "../data/wrapper.duckdb" || !cfg.SeedFixtures || cfg.TenantID != "TENANT-DEMO" {
		t.Fatalf("unexpected storage defaults: %+v", cfg)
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
		"AUTH_MODE":                    "dev_static",
		"DEV_MASTER_TOKEN":             "test-master-token-123",
		"DEV_MASTER_ID":                "MASTER-TEST",
		"DEV_MASTER_NAME":              "Тестовый мастер",
		"DEV_HR_TOKEN":                 "test-hr-token-123456",
		"DEV_HR_ID":                    "HR-TEST",
		"DEV_HR_NAME":                  "Тестовый HR",
		"DEV_EMPLOYEE_TOKEN":           "test-employee-token-123",
		"DEV_EMPLOYEE_ID":              "EMP-TEST",
		"DEV_EMPLOYEE_NAME":            "Тестовый сотрудник",
		"STORAGE_MODE":                 "fixture",
		"DATABASE_PATH":                "test.duckdb",
		"UPLOAD_DIRECTORY":             "test-uploads",
		"TENANT_ID":                    "TENANT-TEST",
		"SEED_FIXTURES":                "false",
	}
	cfg, err := load(func(key string) string { return values[key] })
	if err != nil {
		t.Fatalf("load overrides: %v", err)
	}
	if cfg.Port != 9090 || cfg.ContractVersion != "contract-test" || cfg.AllowedOrigin != "http://example.test" || cfg.PracticalTasksFixturePath != "tasks-test.json" || cfg.DevMasterID != "MASTER-TEST" || cfg.DevHRID != "HR-TEST" || cfg.DevEmployeeID != "EMP-TEST" || cfg.UploadDirectory != "test-uploads" || cfg.StorageMode != "fixture" || cfg.SeedFixtures {
		t.Fatalf("unexpected overrides: %+v", cfg)
	}
}

func TestLoadRejectsUnsafeAuthenticationConfiguration(t *testing.T) {
	tests := []map[string]string{
		{"AUTH_MODE": "unknown"},
		{"DEV_MASTER_TOKEN": "short"},
		{"ENV": "production"},
		{"DEV_MASTER_ID": " "},
		{"DEV_HR_TOKEN": "short"},
		{"DEV_HR_ID": " "},
		{"DEV_HR_TOKEN": "local-master-02-token"},
		{"DEV_EMPLOYEE_TOKEN": "short"},
		{"DEV_EMPLOYEE_ID": " "},
		{"DEV_EMPLOYEE_TOKEN": "local-master-02-token"},
		{"DEV_EMPLOYEE_TOKEN": "local-hr-01-token"},
		{"UPLOAD_DIRECTORY": " "},
		{"STORAGE_MODE": "unknown"},
		{"TENANT_ID": " "},
		{"SEED_FIXTURES": "sometimes"},
		{"ALLOWED_ORIGIN": "*"},
		{"ALLOWED_ORIGIN": "https://example.test/application"},
	}
	for _, values := range tests {
		_, err := load(func(key string) string { return values[key] })
		if err == nil {
			t.Fatalf("configuration must fail: %+v", values)
		}
	}
}

func TestLoadAcceptsLocalAccountsForPilot(t *testing.T) {
	values := map[string]string{
		"AUTH_MODE":                "local_accounts",
		"AUTH_SIGNING_SECRET":      "test-signing-secret-with-more-than-32-characters",
		"AUTH_SESSION_TTL":         "8h",
		"BOOTSTRAP_ADMIN_ID":       "ADMIN-PILOT",
		"BOOTSTRAP_ADMIN_EMAIL":    "admin@example.test",
		"BOOTSTRAP_ADMIN_NAME":     "Администратор пилота",
		"BOOTSTRAP_ADMIN_PASSWORD": "StrongPilot2026!",
		"STORAGE_MODE":             "duckdb",
		"SEED_FIXTURES":            "false",
		"TENANT_ID":                "TENANT-PILOT",
	}
	cfg, err := load(func(key string) string { return values[key] })
	if err != nil {
		t.Fatalf("load local accounts: %v", err)
	}
	if cfg.AuthMode != "local_accounts" || cfg.AuthSessionTTL.String() != "8h0m0s" {
		t.Fatalf("unexpected local auth config: %+v", cfg)
	}
}

func TestLoadAcceptsHardenedProductionConfiguration(t *testing.T) {
	values := map[string]string{
		"ENV":                      "production",
		"AUTH_MODE":                "local_accounts",
		"AUTH_SIGNING_SECRET":      "production-signing-secret-with-32-plus-characters",
		"BOOTSTRAP_ADMIN_ID":       "ADMIN-PROD",
		"BOOTSTRAP_ADMIN_EMAIL":    "admin@example.com",
		"BOOTSTRAP_ADMIN_NAME":     "Администратор",
		"BOOTSTRAP_ADMIN_PASSWORD": "StrongProduction2026!",
		"STORAGE_MODE":             "duckdb",
		"SEED_FIXTURES":            "false",
		"TENANT_ID":                "TENANT-PROD",
		"ALLOWED_ORIGIN":           "https://team.example.com",
		"REGISTRATION_INVITE_CODE": "pilot-invite-secret",
	}
	if _, err := load(func(key string) string { return values[key] }); err != nil {
		t.Fatalf("load production config: %v", err)
	}
}

func TestLoadRejectsHTTPOriginInProduction(t *testing.T) {
	values := map[string]string{
		"ENV":                      "production",
		"AUTH_MODE":                "local_accounts",
		"AUTH_SIGNING_SECRET":      "production-signing-secret-with-32-plus-characters",
		"BOOTSTRAP_ADMIN_ID":       "ADMIN-PROD",
		"BOOTSTRAP_ADMIN_EMAIL":    "admin@example.com",
		"BOOTSTRAP_ADMIN_NAME":     "Администратор",
		"BOOTSTRAP_ADMIN_PASSWORD": "StrongProduction2026!",
		"STORAGE_MODE":             "duckdb",
		"SEED_FIXTURES":            "false",
		"TENANT_ID":                "TENANT-PROD",
		"ALLOWED_ORIGIN":           "http://team.example.com",
		"REGISTRATION_INVITE_CODE": "pilot-invite-secret",
	}
	if _, err := load(func(key string) string { return values[key] }); err == nil {
		t.Fatal("production HTTP origin must fail")
	}
}
