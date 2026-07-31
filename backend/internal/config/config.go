package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultPort                  = 8080
	defaultEnv                   = "development"
	defaultVersion               = "1.5.0"
	defaultContractVersion       = "development-draft-2026-07-24-v15"
	defaultEmployeesFixture      = "../data/fixtures/employees.json"
	defaultPracticalTasksFixture = "../data/fixtures/practical-tasks.json"
	defaultAllowedOrigin         = "http://localhost:3000"
	defaultAuthMode              = "dev_static"
	defaultAuthSessionTTL        = 12 * time.Hour
	defaultStorageMode           = "duckdb"
	defaultDatabasePath          = "../data/wrapper.duckdb"
	defaultTenantID              = "TENANT-DEMO"
	defaultSeedFixtures          = true
	defaultDevMasterToken        = "local-master-02-token"
	defaultDevMasterID           = "EMP-040"
	defaultDevMasterName         = "Орлов Денис Сергеевич"
	defaultDevHRToken            = "local-hr-01-token"
	defaultDevHRID               = "HR-01"
	defaultDevHRName             = "HR-01"
	defaultDevEmployeeToken      = "local-employee-02-token"
	defaultDevEmployeeID         = "EMP-011"
	defaultDevEmployeeName       = "Смирнов Вячеслав Игоревич"
	defaultDevAdminToken         = "local-admin-01-token"
	defaultDevAdminID            = "ADMIN-01"
	defaultDevAdminName          = "Администратор"
	defaultDevStudentToken       = "local-student-01-token"
	defaultDevStudentID          = "STUDENT-01"
	defaultDevStudentName        = "Волков Дмитрий Алексеевич"
	defaultDevCuratorToken       = "local-curator-01-token"
	defaultDevCuratorID          = "EMP-036"
	defaultDevCuratorName        = "Козлов Денис Васильевич"
	defaultUploadDirectory       = "../data/uploads"
	defaultBootstrapAdminID      = "ADMIN-01"
	defaultBootstrapAdminName    = "Администратор"
	defaultRegistrationApprover  = "marsianinp6@gmail.com"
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
	AuthMode                  string
	AuthSigningSecret         string
	AuthSessionTTL            time.Duration
	BootstrapAdminID          string
	BootstrapAdminEmail       string
	BootstrapAdminName        string
	BootstrapAdminPassword    string
	DevMasterToken            string
	DevMasterID               string
	DevMasterName             string
	DevHRToken                string
	DevHRID                   string
	DevHRName                 string
	DevEmployeeToken          string
	DevEmployeeID             string
	DevEmployeeName           string
	DevAdminToken             string
	DevAdminID                string
	DevAdminName              string
	DevStudentToken           string
	DevStudentID              string
	DevStudentName            string
	DevCuratorToken           string
	DevCuratorID              string
	DevCuratorName            string
	StorageMode               string
	DatabasePath              string
	UploadDirectory           string
	TenantID                  string
	SeedFixtures              bool
	RegistrationInviteCode    string
	RegistrationApproverEmails []string
	GoogleOAuthClientID       string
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

	cfg := Config{
		Port:                      port,
		Env:                       valueOrDefault(getenv("ENV"), defaultEnv),
		Version:                   valueOrDefault(getenv("APP_VERSION"), defaultVersion),
		ContractVersion:           valueOrDefault(getenv("CONTRACT_VERSION"), defaultContractVersion),
		EmployeesFixturePath:      valueOrDefault(getenv("EMPLOYEES_FIXTURE_PATH"), defaultEmployeesFixture),
		PracticalTasksFixturePath: valueOrDefault(getenv("PRACTICAL_TASKS_FIXTURE_PATH"), defaultPracticalTasksFixture),
		AllowedOrigin:             valueOrDefault(getenv("ALLOWED_ORIGIN"), defaultAllowedOrigin),
		AuthMode:                  valueOrDefault(getenv("AUTH_MODE"), defaultAuthMode),
		AuthSigningSecret:         strings.TrimSpace(getenv("AUTH_SIGNING_SECRET")),
		AuthSessionTTL:            defaultAuthSessionTTL,
		BootstrapAdminID:          valueOrDefault(getenv("BOOTSTRAP_ADMIN_ID"), defaultBootstrapAdminID),
		BootstrapAdminEmail:       strings.ToLower(strings.TrimSpace(getenv("BOOTSTRAP_ADMIN_EMAIL"))),
		BootstrapAdminName:        valueOrDefault(getenv("BOOTSTRAP_ADMIN_NAME"), defaultBootstrapAdminName),
		BootstrapAdminPassword:    getenv("BOOTSTRAP_ADMIN_PASSWORD"),
		DevMasterToken:            valueOrDefault(getenv("DEV_MASTER_TOKEN"), defaultDevMasterToken),
		DevMasterID:               valueOrDefault(getenv("DEV_MASTER_ID"), defaultDevMasterID),
		DevMasterName:             valueOrDefault(getenv("DEV_MASTER_NAME"), defaultDevMasterName),
		DevHRToken:                valueOrDefault(getenv("DEV_HR_TOKEN"), defaultDevHRToken),
		DevHRID:                   valueOrDefault(getenv("DEV_HR_ID"), defaultDevHRID),
		DevHRName:                 valueOrDefault(getenv("DEV_HR_NAME"), defaultDevHRName),
		DevEmployeeToken:          valueOrDefault(getenv("DEV_EMPLOYEE_TOKEN"), defaultDevEmployeeToken),
		DevEmployeeID:             valueOrDefault(getenv("DEV_EMPLOYEE_ID"), defaultDevEmployeeID),
		DevEmployeeName:           valueOrDefault(getenv("DEV_EMPLOYEE_NAME"), defaultDevEmployeeName),
		DevAdminToken:             valueOrDefault(getenv("DEV_ADMIN_TOKEN"), defaultDevAdminToken),
		DevAdminID:                valueOrDefault(getenv("DEV_ADMIN_ID"), defaultDevAdminID),
		DevAdminName:              valueOrDefault(getenv("DEV_ADMIN_NAME"), defaultDevAdminName),
		DevStudentToken:           valueOrDefault(getenv("DEV_STUDENT_TOKEN"), defaultDevStudentToken),
		DevStudentID:              valueOrDefault(getenv("DEV_STUDENT_ID"), defaultDevStudentID),
		DevStudentName:            valueOrDefault(getenv("DEV_STUDENT_NAME"), defaultDevStudentName),
		DevCuratorToken:           valueOrDefault(getenv("DEV_CURATOR_TOKEN"), defaultDevCuratorToken),
		DevCuratorID:              valueOrDefault(getenv("DEV_CURATOR_ID"), defaultDevCuratorID),
		DevCuratorName:            valueOrDefault(getenv("DEV_CURATOR_NAME"), defaultDevCuratorName),
		StorageMode:               valueOrDefault(getenv("STORAGE_MODE"), defaultStorageMode),
		DatabasePath:              valueOrDefault(getenv("DATABASE_PATH"), defaultDatabasePath),
		UploadDirectory:           valueOrDefault(getenv("UPLOAD_DIRECTORY"), defaultUploadDirectory),
		TenantID:                  valueOrDefault(getenv("TENANT_ID"), defaultTenantID),
		SeedFixtures:              defaultSeedFixtures,
		RegistrationInviteCode:    strings.TrimSpace(getenv("REGISTRATION_INVITE_CODE")),
		RegistrationApproverEmails: splitCSV(getenv("REGISTRATION_APPROVER_EMAILS")),
		GoogleOAuthClientID:       strings.TrimSpace(getenv("GOOGLE_OAUTH_CLIENT_ID")),
	}
	if len(cfg.RegistrationApproverEmails) == 0 {
		cfg.RegistrationApproverEmails = []string{defaultRegistrationApprover}
	}
	if raw := strings.TrimSpace(getenv("AUTH_SESSION_TTL")); raw != "" {
		parsed, err := time.ParseDuration(raw)
		if err != nil {
			return Config{}, fmt.Errorf("invalid AUTH_SESSION_TTL %q: %w", raw, err)
		}
		cfg.AuthSessionTTL = parsed
	}
	if raw := getenv("SEED_FIXTURES"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("invalid SEED_FIXTURES %q: %w", raw, err)
		}
		cfg.SeedFixtures = parsed
	}
	if err := validate(cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func validate(cfg Config) error {
	allowedOrigin, err := url.Parse(cfg.AllowedOrigin)
	if err != nil ||
		(allowedOrigin.Scheme != "http" && allowedOrigin.Scheme != "https") ||
		allowedOrigin.Host == "" ||
		allowedOrigin.User != nil ||
		allowedOrigin.Path != "" ||
		allowedOrigin.RawQuery != "" ||
		allowedOrigin.Fragment != "" {
		return fmt.Errorf("ALLOWED_ORIGIN must be one exact http(s) origin without path, query or wildcard")
	}
	if cfg.StorageMode != "duckdb" && cfg.StorageMode != "fixture" {
		return fmt.Errorf("STORAGE_MODE %q is unsupported; expected duckdb or fixture", cfg.StorageMode)
	}
	if cfg.StorageMode == "duckdb" && strings.TrimSpace(cfg.DatabasePath) == "" {
		return fmt.Errorf("DATABASE_PATH must not be empty when STORAGE_MODE=duckdb")
	}
	if strings.TrimSpace(cfg.TenantID) == "" {
		return fmt.Errorf("TENANT_ID must not be empty")
	}
	if cfg.AuthMode != "dev_static" && cfg.AuthMode != "local_accounts" {
		return fmt.Errorf("AUTH_MODE %q is unsupported; expected dev_static or local_accounts", cfg.AuthMode)
	}
	if cfg.AuthMode == "local_accounts" {
		if cfg.StorageMode != "duckdb" {
			return fmt.Errorf("AUTH_MODE local_accounts requires STORAGE_MODE=duckdb")
		}
		if cfg.SeedFixtures {
			return fmt.Errorf("SEED_FIXTURES must be false when AUTH_MODE=local_accounts")
		}
		if len(cfg.AuthSigningSecret) < 32 {
			return fmt.Errorf("AUTH_SIGNING_SECRET must contain at least 32 characters when AUTH_MODE=local_accounts")
		}
		if cfg.AuthSessionTTL < 15*time.Minute || cfg.AuthSessionTTL > 7*24*time.Hour {
			return fmt.Errorf("AUTH_SESSION_TTL must be between 15m and 168h")
		}
		if strings.TrimSpace(cfg.BootstrapAdminID) == "" ||
			strings.TrimSpace(cfg.BootstrapAdminName) == "" ||
			strings.TrimSpace(cfg.BootstrapAdminEmail) == "" {
			return fmt.Errorf("BOOTSTRAP_ADMIN_ID, BOOTSTRAP_ADMIN_EMAIL and BOOTSTRAP_ADMIN_NAME are required when AUTH_MODE=local_accounts")
		}
		if len(cfg.BootstrapAdminPassword) < 12 {
			return fmt.Errorf("BOOTSTRAP_ADMIN_PASSWORD must contain at least 12 characters when AUTH_MODE=local_accounts")
		}
	}
	if strings.EqualFold(cfg.Env, "production") {
		if cfg.AuthMode != "local_accounts" {
			return fmt.Errorf("AUTH_MODE dev_static is not allowed when ENV=production")
		}
		if cfg.SeedFixtures {
			return fmt.Errorf("SEED_FIXTURES must be false when ENV=production")
		}
		if cfg.TenantID == defaultTenantID {
			return fmt.Errorf("TENANT_ID must not use the demo value when ENV=production")
		}
		if allowedOrigin.Scheme != "https" || strings.Contains(strings.ToLower(allowedOrigin.Hostname()), "localhost") {
			return fmt.Errorf("ALLOWED_ORIGIN must use HTTPS and must not use localhost when ENV=production")
		}
	}
	if cfg.AuthMode == "dev_static" && len(cfg.DevMasterToken) < 16 {
		return fmt.Errorf("DEV_MASTER_TOKEN must contain at least 16 characters")
	}
	if cfg.AuthMode == "dev_static" {
		if err := validateDevelopmentActors(cfg); err != nil {
			return err
		}
	}
	if strings.TrimSpace(cfg.UploadDirectory) == "" {
		return fmt.Errorf("UPLOAD_DIRECTORY must not be empty")
	}
	if registrationInviteRequired(cfg.Env) && cfg.RegistrationInviteCode == "" {
		return fmt.Errorf("REGISTRATION_INVITE_CODE is required when ENV=%s", cfg.Env)
	}
	return nil
}

func registrationInviteRequired(env string) bool {
	switch strings.ToLower(strings.TrimSpace(env)) {
	case "production", "pilot":
		return true
	default:
		return false
	}
}

func validateDevelopmentActors(cfg Config) error {
	if fields := strings.Fields(cfg.DevMasterToken); len(fields) != 1 || fields[0] != cfg.DevMasterToken {
		return fmt.Errorf("DEV_MASTER_TOKEN must not contain whitespace")
	}
	if strings.TrimSpace(cfg.DevMasterID) == "" || strings.TrimSpace(cfg.DevMasterName) == "" {
		return fmt.Errorf("DEV_MASTER_ID and DEV_MASTER_NAME must not be empty")
	}
	if len(cfg.DevHRToken) < 16 {
		return fmt.Errorf("DEV_HR_TOKEN must contain at least 16 characters")
	}
	if fields := strings.Fields(cfg.DevHRToken); len(fields) != 1 || fields[0] != cfg.DevHRToken {
		return fmt.Errorf("DEV_HR_TOKEN must not contain whitespace")
	}
	if cfg.DevHRToken == cfg.DevMasterToken {
		return fmt.Errorf("DEV_HR_TOKEN and DEV_MASTER_TOKEN must be different")
	}
	if strings.TrimSpace(cfg.DevHRID) == "" || strings.TrimSpace(cfg.DevHRName) == "" {
		return fmt.Errorf("DEV_HR_ID and DEV_HR_NAME must not be empty")
	}
	if len(cfg.DevEmployeeToken) < 16 {
		return fmt.Errorf("DEV_EMPLOYEE_TOKEN must contain at least 16 characters")
	}
	if fields := strings.Fields(cfg.DevEmployeeToken); len(fields) != 1 || fields[0] != cfg.DevEmployeeToken {
		return fmt.Errorf("DEV_EMPLOYEE_TOKEN must not contain whitespace")
	}
	if cfg.DevEmployeeToken == cfg.DevMasterToken || cfg.DevEmployeeToken == cfg.DevHRToken {
		return fmt.Errorf("DEV_EMPLOYEE_TOKEN must be different from master and HR tokens")
	}
	if strings.TrimSpace(cfg.DevEmployeeID) == "" || strings.TrimSpace(cfg.DevEmployeeName) == "" {
		return fmt.Errorf("DEV_EMPLOYEE_ID and DEV_EMPLOYEE_NAME must not be empty")
	}
	if len(cfg.DevAdminToken) < 16 {
		return fmt.Errorf("DEV_ADMIN_TOKEN must contain at least 16 characters")
	}
	if fields := strings.Fields(cfg.DevAdminToken); len(fields) != 1 || fields[0] != cfg.DevAdminToken {
		return fmt.Errorf("DEV_ADMIN_TOKEN must not contain whitespace")
	}
	if cfg.DevAdminToken == cfg.DevMasterToken || cfg.DevAdminToken == cfg.DevHRToken || cfg.DevAdminToken == cfg.DevEmployeeToken {
		return fmt.Errorf("DEV_ADMIN_TOKEN must be different from other dev tokens")
	}
	if strings.TrimSpace(cfg.DevAdminID) == "" || strings.TrimSpace(cfg.DevAdminName) == "" {
		return fmt.Errorf("DEV_ADMIN_ID and DEV_ADMIN_NAME must not be empty")
	}
	if len(cfg.DevStudentToken) < 16 {
		return fmt.Errorf("DEV_STUDENT_TOKEN must contain at least 16 characters")
	}
	if fields := strings.Fields(cfg.DevStudentToken); len(fields) != 1 || fields[0] != cfg.DevStudentToken {
		return fmt.Errorf("DEV_STUDENT_TOKEN must not contain whitespace")
	}
	if cfg.DevStudentToken == cfg.DevMasterToken || cfg.DevStudentToken == cfg.DevHRToken || cfg.DevStudentToken == cfg.DevEmployeeToken || cfg.DevStudentToken == cfg.DevAdminToken {
		return fmt.Errorf("DEV_STUDENT_TOKEN must be different from other dev tokens")
	}
	if strings.TrimSpace(cfg.DevStudentID) == "" || strings.TrimSpace(cfg.DevStudentName) == "" {
		return fmt.Errorf("DEV_STUDENT_ID and DEV_STUDENT_NAME must not be empty")
	}
	if len(cfg.DevCuratorToken) < 16 {
		return fmt.Errorf("DEV_CURATOR_TOKEN must contain at least 16 characters")
	}
	if fields := strings.Fields(cfg.DevCuratorToken); len(fields) != 1 || fields[0] != cfg.DevCuratorToken {
		return fmt.Errorf("DEV_CURATOR_TOKEN must not contain whitespace")
	}
	if cfg.DevCuratorToken == cfg.DevMasterToken || cfg.DevCuratorToken == cfg.DevHRToken || cfg.DevCuratorToken == cfg.DevEmployeeToken || cfg.DevCuratorToken == cfg.DevAdminToken || cfg.DevCuratorToken == cfg.DevStudentToken {
		return fmt.Errorf("DEV_CURATOR_TOKEN must be different from other dev tokens")
	}
	if strings.TrimSpace(cfg.DevCuratorID) == "" || strings.TrimSpace(cfg.DevCuratorName) == "" {
		return fmt.Errorf("DEV_CURATOR_ID and DEV_CURATOR_NAME must not be empty")
	}
	return nil
}

func valueOrDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
