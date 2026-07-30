package handler

import (
	"net/http"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

type settingsResponse struct {
	Data fixture.TenantSettings `json:"data"`
	Meta responseMeta           `json:"meta"`
}

type settingsOperationResponse struct {
	Data fixture.SettingsOperationResult `json:"data"`
	Meta responseMeta                    `json:"meta"`
}

type SettingsHandler struct {
	Store           SettingsRepository
	Workflow        SettingsWorkflow
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *SettingsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		actor, err := authenticatedReviewActor(r, h.Authenticator)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		if !fixture.CanActAsAdmin(actor.Role) {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "forbidden", Message: "Настройки доступны только администратору."})
			return
		}
		settings, err := h.Store.GetSettings()
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusOK, settingsResponse{Data: settings, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	case http.MethodPatch:
		actor, err := authenticatedReviewActor(r, h.Authenticator)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		var input fixture.SettingsUpdateInput
		if err := decodeWriteBody(w, r, &input); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
			return
		}
		result, err := h.Workflow.UpdateSettings(input, actor, currentTime(h.Now))
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusOK, settingsOperationResponse{Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPatch)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

type featureFlagsResponse struct {
	Data map[string]bool `json:"data"`
	Meta responseMeta    `json:"meta"`
}

// FeatureFlagsHandler exposes read-only feature flags to any authenticated role.
type FeatureFlagsHandler struct {
	Store           SettingsRepository
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *FeatureFlagsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, err := authenticatedReviewActor(r, h.Authenticator); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	settings, err := h.Store.GetSettings()
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	flags := settings.FeatureFlags
	if flags == nil {
		flags = map[string]bool{}
	}
	writeJSON(w, http.StatusOK, featureFlagsResponse{Data: flags, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
}

type orgReferencesData struct {
	Branches []fixture.SettingsBranch `json:"branches"`
	Masters  []fixture.SettingsMaster `json:"masters"`
}

type orgReferencesResponse struct {
	Data orgReferencesData `json:"data"`
	Meta responseMeta      `json:"meta"`
}

// OrgReferencesHandler exposes branches/masters to authenticated roles for forms.
type OrgReferencesHandler struct {
	Store           SettingsRepository
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *OrgReferencesHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, err := authenticatedReviewActor(r, h.Authenticator); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	settings, err := h.Store.GetSettings()
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	writeJSON(w, http.StatusOK, orgReferencesResponse{
		Data: orgReferencesData{Branches: settings.Branches, Masters: settings.Masters},
		Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
	})
}
