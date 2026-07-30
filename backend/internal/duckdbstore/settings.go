package duckdbstore

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func (store *Store) ensureTenantSettings(ctx context.Context) error {
	var count int
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM tenant_settings WHERE tenant_id = ?", store.tenantID).Scan(&count); err != nil {
		return fmt.Errorf("count tenant settings: %w", err)
	}
	if count == 0 {
		defaults := fixture.DefaultTenantSettings(store.tenantID)
		if err := store.writeTenantSettings(ctx, defaults); err != nil {
			return err
		}
		store.settings.ReplaceSettings(defaults)
		return nil
	}
	var payload string
	if err := store.db.QueryRowContext(ctx, "SELECT CAST(payload AS VARCHAR) FROM tenant_settings WHERE tenant_id = ?", store.tenantID).Scan(&payload); err != nil {
		return fmt.Errorf("load tenant settings: %w", err)
	}
	var settings fixture.TenantSettings
	if err := json.Unmarshal([]byte(payload), &settings); err != nil {
		return fmt.Errorf("decode tenant settings: %w", err)
	}
	if settings.TenantID == "" {
		settings.TenantID = store.tenantID
	}
	store.settings.ReplaceSettings(settings)
	return nil
}

func (store *Store) writeTenantSettings(ctx context.Context, settings fixture.TenantSettings) error {
	payload, err := json.Marshal(settings)
	if err != nil {
		return fmt.Errorf("encode tenant settings: %w", err)
	}
	updatedAt := settings.UpdatedAt
	if updatedAt == "" {
		updatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	}
	parsed, err := time.Parse(time.RFC3339Nano, updatedAt)
	if err != nil {
		parsed = time.Now().UTC()
	}
	_, err = store.db.ExecContext(ctx, `
		INSERT INTO tenant_settings(tenant_id, version, payload, updated_at)
		VALUES (?, ?, CAST(? AS JSON), ?)
		ON CONFLICT (tenant_id) DO UPDATE SET
			version = excluded.version,
			payload = excluded.payload,
			updated_at = excluded.updated_at`,
		store.tenantID, settings.Version, string(payload), parsed)
	if err != nil {
		return fmt.Errorf("persist tenant settings: %w", err)
	}
	return nil
}

func (store *Store) GetSettings() (fixture.TenantSettings, error) {
	return store.settings.GetSettings()
}

func (store *Store) UpdateSettings(input fixture.SettingsUpdateInput, actor fixture.ReviewActor, now time.Time) (fixture.SettingsOperationResult, error) {
	result, err := store.settings.UpdateSettings(input, actor, now)
	if err != nil {
		return result, err
	}
	settings, err := store.settings.GetSettings()
	if err != nil {
		return result, err
	}
	store.writeMu.Lock()
	defer store.writeMu.Unlock()
	if err := store.writeTenantSettings(context.Background(), settings); err != nil {
		return fixture.SettingsOperationResult{}, err
	}
	return result, nil
}
