package fixture

import (
	"fmt"
	"reflect"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

type SettingsBranch struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	TeamID     string `json:"teamId"`
	MasterID   string `json:"masterId"`
	MasterName string `json:"masterName"`
}

type SettingsMaster struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
}

type TenantSettings struct {
	TenantID     string           `json:"tenantId"`
	TenantName   string           `json:"tenantName"`
	Branches     []SettingsBranch `json:"branches"`
	Masters      []SettingsMaster `json:"masters"`
	FeatureFlags map[string]bool  `json:"featureFlags"`
	Version      int              `json:"version"`
	UpdatedAt    string           `json:"updatedAt"`
}

type SettingsUpdateInput struct {
	TenantName      string           `json:"tenantName"`
	Branches        []SettingsBranch `json:"branches"`
	Masters         []SettingsMaster `json:"masters"`
	FeatureFlags    map[string]bool  `json:"featureFlags"`
	Reason          string           `json:"reason"`
	ExpectedVersion int              `json:"expectedVersion"`
}

type SettingsOperationResult struct {
	OperationID string `json:"operationId"`
	Status      string `json:"status"`
	EntityID    string `json:"entityId"`
	Version     int    `json:"version"`
}

type SettingsStore struct {
	mu    sync.RWMutex
	value TenantSettings
	audit AuditRecorder
}

func NewSettingsStore(tenantID string, audit AuditRecorder) *SettingsStore {
	return &SettingsStore{
		value: DefaultTenantSettings(tenantID),
		audit: audit,
	}
}

func DefaultTenantSettings(tenantID string) TenantSettings {
	timestamp := time.Date(2026, 7, 24, 0, 0, 0, 0, time.UTC).Format(time.RFC3339Nano)
	return TenantSettings{
		TenantID:   tenantID,
		TenantName: "VINYLSTUDIO Team",
		Branches: []SettingsBranch{
			{ID: "MSQ-01", Title: "Производство", TeamID: "TEAM-PRODUCTION", MasterID: "EMP-040", MasterName: "Шабан Денис Александрович"},
			{ID: "MSQ-02", Title: "Дополнительная площадка", TeamID: "TEAM-MSQ-02", MasterID: "EMP-036", MasterName: "Трачум Денис Васильевич"},
		},
		Masters: []SettingsMaster{
			{ID: "EMP-040", DisplayName: "Шабан Денис Александрович"},
			{ID: "EMP-036", DisplayName: "Трачум Денис Васильевич"},
			{ID: "EMP-013", DisplayName: "Бобрович Дмитрий Петрович"},
		},
		FeatureFlags: map[string]bool{
			"practiceRequestsBoard": true,
			"learningTests":         true,
			"unicraftCatalog":       true,
		},
		Version:   1,
		UpdatedAt: timestamp,
	}
}

// ReplaceSettings loads persisted settings into memory without an audit event.
func (store *SettingsStore) ReplaceSettings(value TenantSettings) {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.value = cloneSettings(value)
}

func (store *SettingsStore) GetSettings() (TenantSettings, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	return cloneSettings(store.value), nil
}

func (store *SettingsStore) UpdateSettings(input SettingsUpdateInput, actor ReviewActor, now time.Time) (SettingsOperationResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := validateAdminActor(actor); err != nil {
		return SettingsOperationResult{}, err
	}
	if input.ExpectedVersion != store.value.Version {
		return SettingsOperationResult{}, practiceError("version_conflict", "Настройки уже изменены. Обновите данные и повторите действие.")
	}
	if err := validateSettingsReason(input.Reason); err != nil {
		return SettingsOperationResult{}, err
	}
	updated := cloneSettings(store.value)
	if tenantName := strings.TrimSpace(input.TenantName); tenantName != "" {
		if utf8.RuneCountInString(tenantName) > 120 {
			return SettingsOperationResult{}, practiceError("validation_error", "Название организации не должно превышать 120 символов.")
		}
		updated.TenantName = tenantName
	}
	if input.Branches != nil {
		if len(input.Branches) < 1 || len(input.Branches) > 50 {
			return SettingsOperationResult{}, practiceError("validation_error", "Нужен хотя бы один филиал, не более 50.")
		}
		for _, branch := range input.Branches {
			if strings.TrimSpace(branch.ID) == "" || strings.TrimSpace(branch.Title) == "" {
				return SettingsOperationResult{}, practiceError("validation_error", "У каждого филиала должны быть ID и название.")
			}
		}
		updated.Branches = append([]SettingsBranch(nil), input.Branches...)
	}
	if input.Masters != nil {
		if len(input.Masters) < 1 || len(input.Masters) > 100 {
			return SettingsOperationResult{}, practiceError("validation_error", "Нужен хотя бы один наставник, не более 100.")
		}
		for _, master := range input.Masters {
			if strings.TrimSpace(master.ID) == "" || strings.TrimSpace(master.DisplayName) == "" {
				return SettingsOperationResult{}, practiceError("validation_error", "У каждого наставника должны быть ID и имя.")
			}
		}
		updated.Masters = append([]SettingsMaster(nil), input.Masters...)
	}
	if input.FeatureFlags != nil {
		updated.FeatureFlags = make(map[string]bool, len(input.FeatureFlags))
		for key, value := range input.FeatureFlags {
			updated.FeatureFlags[strings.TrimSpace(key)] = value
		}
	}
	if reflect.DeepEqual(store.value, updated) {
		return SettingsOperationResult{}, practiceError("validation_error", "В настройках нет изменений для сохранения.")
	}
	before := store.value
	updated.Version++
	updated.UpdatedAt = now.UTC().Format(time.RFC3339Nano)
	store.value = updated
	result := SettingsOperationResult{OperationID: fmt.Sprintf("settings-update-%d", now.UnixNano()), Status: "completed", EntityID: updated.TenantID, Version: updated.Version}
	store.appendSettingsAudit(result, "settings_updated", actor, before, updated, input.Reason, now)
	return result, nil
}

func cloneSettings(value TenantSettings) TenantSettings {
	cloned := value
	cloned.Branches = append([]SettingsBranch(nil), value.Branches...)
	cloned.Masters = append([]SettingsMaster(nil), value.Masters...)
	cloned.FeatureFlags = make(map[string]bool, len(value.FeatureFlags))
	for key, flag := range value.FeatureFlags {
		cloned.FeatureFlags[key] = flag
	}
	return cloned
}

func validateSettingsReason(reason string) error {
	length := utf8.RuneCountInString(strings.TrimSpace(reason))
	if length < 10 || length > 1000 {
		return practiceError("validation_error", "Основание изменения должно содержать 10–1000 символов.")
	}
	return nil
}

func (store *SettingsStore) appendSettingsAudit(result SettingsOperationResult, action string, actor ReviewActor, before, after any, reason string, now time.Time) {
	if store.audit == nil {
		return
	}
	store.audit.AppendAuditEvent(AuditEvent{
		EventID: result.OperationID + "-settings", OperationID: result.OperationID,
		EntityType: "tenant_settings", EntityID: result.EntityID, Action: action,
		Actor:      AuditActor{ID: actor.ID, Role: actor.Role, DisplayName: actor.DisplayName},
		Metadata:   map[string]any{"reason": strings.TrimSpace(reason), "before": before, "after": after},
		OccurredAt: now.UTC().Format(time.RFC3339Nano),
	})
}
