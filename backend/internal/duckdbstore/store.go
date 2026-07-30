package duckdbstore

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "github.com/duckdb/duckdb-go/v2"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

type Options struct {
	DatabasePath     string
	TenantID         string
	RequirePasswords bool
}

// Store is the single-process DuckDB operational store described by the pilot architecture.
type Store struct {
	db               *sql.DB
	tenantID         string
	writeMu          sync.Mutex
	requirePasswords bool
	news             *fixture.NewsStore
	settings         *fixture.SettingsStore
	students         *fixture.StudentStore
}

func Open(ctx context.Context, options Options) (*Store, error) {
	if strings.TrimSpace(options.DatabasePath) == "" {
		return nil, fmt.Errorf("database path must not be empty")
	}
	if strings.TrimSpace(options.TenantID) == "" {
		return nil, fmt.Errorf("tenant id must not be empty")
	}
	if options.DatabasePath != ":memory:" {
		parent := filepath.Dir(options.DatabasePath)
		if parent != "." {
			if err := os.MkdirAll(parent, 0o750); err != nil {
				return nil, fmt.Errorf("create database directory: %w", err)
			}
		}
	}
	db, err := sql.Open("duckdb", options.DatabasePath)
	if err != nil {
		return nil, fmt.Errorf("open DuckDB: %w", err)
	}
	// The architecture deliberately has one controlled writer process.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping DuckDB: %w", err)
	}
	store := &Store{
		db: db, tenantID: options.TenantID,
		requirePasswords: options.RequirePasswords,
	}
	if err := store.migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := store.ensureDefaultStages(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := store.ensureDefaultTeams(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := store.ensureDefaultSkillsAndKits(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := store.ensureDefaultCoefficients(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := store.ensureDefaultLearningMaterials(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := store.ensureDefaultLearningCatalog(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := store.ensureDefaultLearningProgress(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	store.news = fixture.NewNewsStore(store)
	store.settings = fixture.NewSettingsStore(options.TenantID, store)
	if err := store.ensureTenantSettings(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	store.students = fixture.NewStudentStore(store)
	return store, nil
}

func (store *Store) ensureDefaultLearningCatalog(ctx context.Context) error {
	var count int
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM learning_course_catalog WHERE tenant_id = ?", store.tenantID).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	courses, lessons := fixture.DefaultLearningCatalog()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, item := range courses {
		payload, _ := json.Marshal(item)
		if _, err := tx.ExecContext(ctx, `INSERT INTO learning_course_catalog(tenant_id,id,position,version,payload,updated_at) VALUES(?,?,?,?,CAST(? AS JSON),?)`, store.tenantID, item.ID, item.Position, item.Version, string(payload), time.Date(2026, 7, 24, 0, 0, 0, 0, time.UTC)); err != nil {
			return err
		}
	}
	for _, item := range lessons {
		payload, _ := json.Marshal(item)
		if _, err := tx.ExecContext(ctx, `INSERT INTO learning_lesson_catalog(tenant_id,id,course_id,material_id,position,version,payload,updated_at) VALUES(?,?,?,?,?,?,CAST(? AS JSON),?)`, store.tenantID, item.ID, item.CourseID, item.MaterialID, item.Position, item.Version, string(payload), time.Date(2026, 7, 24, 0, 0, 0, 0, time.UTC)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (store *Store) ensureDefaultLearningMaterials(ctx context.Context) error {
	var count int
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM learning_material_catalog WHERE tenant_id = ? AND id LIKE 'WRAP-%'", store.tenantID).Scan(&count); err != nil {
		return fmt.Errorf("count learning materials: %w", err)
	}
	if count >= len(fixture.DefaultLearningMaterials()) {
		return nil
	}
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin learning material seed: %w", err)
	}
	defer tx.Rollback()
	// Remove only untouched v14 seed rows. User-created or edited records are
	// preserved, while the reviewed wrapping core becomes available on upgrade.
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM learning_material_catalog
		WHERE tenant_id = ? AND version = 1 AND id IN (
			'COURSE-ORG-MAT-01','COURSE-ORG-MAT-02','COURSE-ORG-MAT-03',
			'COURSE-PROBATION-MAT-01','COURSE-PROBATION-MAT-02','COURSE-PROBATION-MAT-03',
			'COURSE-TOOLS-MAT-01','COURSE-TOOLS-MAT-02','COURSE-TOOLS-MAT-03',
			'COURSE-SAFETY-MAT-01','COURSE-SAFETY-MAT-02','COURSE-SAFETY-MAT-03',
			'COURSE-QUALITY-MAT-01','COURSE-QUALITY-MAT-02','COURSE-QUALITY-MAT-03',
			'COURSE-QUALIFICATION-MAT-01','COURSE-QUALIFICATION-MAT-02','COURSE-QUALIFICATION-MAT-03'
		)`, store.tenantID); err != nil {
		return fmt.Errorf("retire legacy learning material seed: %w", err)
	}
	for _, item := range fixture.DefaultLearningMaterials() {
		payload, err := json.Marshal(item)
		if err != nil {
			return fmt.Errorf("encode learning material: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO learning_material_catalog(tenant_id, id, course_id, position, status, version, payload, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, CAST(? AS JSON), ?, ?)
			ON CONFLICT (tenant_id, id) DO NOTHING`,
			store.tenantID, item.ID, item.CourseID, item.Position, item.Status, item.Version, string(payload),
			time.Date(2026, 7, 24, 0, 0, 0, 0, time.UTC), time.Date(2026, 7, 24, 0, 0, 0, 0, time.UTC)); err != nil {
			return fmt.Errorf("seed learning material: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit learning material seed: %w", err)
	}
	return nil
}

func (store *Store) ensureDefaultCoefficients(ctx context.Context) error {
	var count int
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM coefficient_catalog WHERE tenant_id = ?", store.tenantID).Scan(&count); err != nil {
		return fmt.Errorf("count coefficient levels: %w", err)
	}
	if count > 0 {
		return nil
	}
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin coefficient catalog seed: %w", err)
	}
	defer tx.Rollback()
	for _, item := range fixture.DefaultCoefficientLevels() {
		payload, err := json.Marshal(item)
		if err != nil {
			return fmt.Errorf("encode default coefficient: %w", err)
		}
		createdAt, _ := time.Parse(time.RFC3339Nano, item.CreatedAt)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO coefficient_catalog(tenant_id, id, value, position, version, payload, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, CAST(? AS JSON), ?, ?)`,
			store.tenantID, item.ID, item.Value, item.Position, item.Version, string(payload), createdAt, createdAt); err != nil {
			return fmt.Errorf("seed default coefficient: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit coefficient catalog seed: %w", err)
	}
	return nil
}

func (store *Store) ensureDefaultStages(ctx context.Context) error {
	var count int
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM development_stages WHERE tenant_id = ?", store.tenantID).Scan(&count); err != nil {
		return fmt.Errorf("count development stages: %w", err)
	}
	if count > 0 {
		return nil
	}
	items, _ := fixture.NewStageStore(nil, nil).ListStages(true)
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin default stage seed: %w", err)
	}
	defer tx.Rollback()
	for _, stage := range items {
		payload, err := json.Marshal(stage)
		if err != nil {
			return fmt.Errorf("encode default stage: %w", err)
		}
		createdAt, _ := time.Parse(time.RFC3339Nano, stage.CreatedAt)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO development_stages(tenant_id, id, code, position, status, version, payload, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, CAST(? AS JSON), ?, ?)`,
			store.tenantID, stage.ID, stage.Code, stage.Position, stage.Status, stage.Version, string(payload), createdAt, createdAt); err != nil {
			return fmt.Errorf("seed default stage: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit default stage seed: %w", err)
	}
	return nil
}

func (store *Store) ensureDefaultTeams(ctx context.Context) error {
	var count int
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM teams WHERE tenant_id = ?", store.tenantID).Scan(&count); err != nil {
		return fmt.Errorf("count teams: %w", err)
	}
	if count > 0 {
		return nil
	}
	items, _ := fixture.NewTeamStore(nil, nil).ListTeams(true)
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin default team seed: %w", err)
	}
	defer tx.Rollback()
	for _, team := range items {
		payload, err := json.Marshal(team)
		if err != nil {
			return fmt.Errorf("encode default team: %w", err)
		}
		createdAt, _ := time.Parse(time.RFC3339Nano, team.CreatedAt)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO teams(tenant_id, id, branch_id, master_id, status, version, payload, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, CAST(? AS JSON), ?, ?)`,
			store.tenantID, team.ID, team.BranchID, team.MasterID, team.Status, team.Version, string(payload), createdAt, createdAt); err != nil {
			return fmt.Errorf("seed default team: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit default team seed: %w", err)
	}
	return nil
}

func (store *Store) ensureDefaultSkillsAndKits(ctx context.Context) error {
	var skillCount, kitCount int
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM skill_catalog WHERE tenant_id = ?", store.tenantID).Scan(&skillCount); err != nil {
		return fmt.Errorf("count skills: %w", err)
	}
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM skill_kits WHERE tenant_id = ?", store.tenantID).Scan(&kitCount); err != nil {
		return fmt.Errorf("count skill kits: %w", err)
	}
	if skillCount > 0 && kitCount > 0 {
		return nil
	}
	seed := fixture.NewSkillStore(nil, nil)
	skills, _ := seed.ListSkills(true)
	kits, _ := seed.ListSkillKits()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin skill catalog seed: %w", err)
	}
	defer tx.Rollback()
	if skillCount == 0 {
		for _, skill := range skills {
			payload, err := json.Marshal(skill)
			if err != nil {
				return fmt.Errorf("encode default skill: %w", err)
			}
			createdAt, _ := time.Parse(time.RFC3339Nano, skill.CreatedAt)
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO skill_catalog(tenant_id, id, code, position, status, version, payload, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, CAST(? AS JSON), ?, ?)`,
				store.tenantID, skill.ID, skill.Code, skill.Position, skill.Status, skill.Version, string(payload), createdAt, createdAt); err != nil {
				return fmt.Errorf("seed default skill: %w", err)
			}
		}
	}
	if kitCount == 0 {
		for _, kit := range kits {
			payload, err := json.Marshal(kit)
			if err != nil {
				return fmt.Errorf("encode default skill kit: %w", err)
			}
			createdAt, _ := time.Parse(time.RFC3339Nano, kit.CreatedAt)
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO skill_kits(tenant_id, id, code, position, status, version, payload, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, CAST(? AS JSON), ?, ?)`,
				store.tenantID, kit.ID, kit.Code, kit.Position, kit.Status, kit.Version, string(payload), createdAt, createdAt); err != nil {
				return fmt.Errorf("seed default skill kit: %w", err)
			}
			for position, skillID := range kit.SkillIDs {
				if _, err := tx.ExecContext(ctx, `
					INSERT INTO skill_kit_items(tenant_id, kit_id, skill_id, position, required)
					VALUES (?, ?, ?, ?, TRUE)`,
					store.tenantID, kit.ID, skillID, position+1); err != nil {
					return fmt.Errorf("seed skill kit item: %w", err)
				}
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit skill catalog seed: %w", err)
	}
	return nil
}

func (store *Store) Close() error {
	if store == nil || store.db == nil {
		return nil
	}
	return store.db.Close()
}

func (store *Store) Ping(ctx context.Context) error {
	return store.db.PingContext(ctx)
}

func (store *Store) migrate(ctx context.Context) error {
	if _, err := store.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			name VARCHAR NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL
		)`); err != nil {
		return fmt.Errorf("create migration table: %w", err)
	}
	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		return fmt.Errorf("read embedded migrations: %w", err)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		prefix, _, ok := strings.Cut(entry.Name(), "_")
		if !ok {
			return fmt.Errorf("migration %q has no numeric prefix", entry.Name())
		}
		version, err := strconv.Atoi(prefix)
		if err != nil {
			return fmt.Errorf("migration %q has invalid version: %w", entry.Name(), err)
		}
		var applied int
		err = store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE version = ?", version).Scan(&applied)
		if err != nil {
			return fmt.Errorf("check migration %q: %w", entry.Name(), err)
		}
		if applied > 0 {
			continue
		}
		payload, err := migrationFiles.ReadFile("migrations/" + entry.Name())
		if err != nil {
			return fmt.Errorf("read migration %q: %w", entry.Name(), err)
		}
		tx, err := store.db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin migration %q: %w", entry.Name(), err)
		}
		for _, statement := range strings.Split(string(payload), ";") {
			statement = strings.TrimSpace(statement)
			if statement == "" {
				continue
			}
			if _, err := tx.ExecContext(ctx, statement); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("apply migration %q: %w", entry.Name(), err)
			}
		}
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO schema_migrations(version, name, applied_at) VALUES (?, ?, ?)",
			version, entry.Name(), time.Now().UTC()); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("record migration %q: %w", entry.Name(), err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %q: %w", entry.Name(), err)
		}
	}
	return nil
}
