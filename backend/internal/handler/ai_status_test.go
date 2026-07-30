package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
)

func TestAIStatusHandlerReturnsSafeAdminDiagnostics(t *testing.T) {
	directory := t.TempDir()
	transcriptionPath := filepath.Join(directory, "transcription.json")
	evaluationPath := filepath.Join(directory, "evaluation.json")
	writeTestJSON(t, transcriptionPath, map[string]any{
		"completed": []string{"MAT-1", "MAT-2"},
		"failed": []map[string]string{{
			"materialId": "MAT-3",
			"error":      "empty audio segment",
		}},
		"total": 4,
		"current": map[string]any{
			"index": 3, "materialId": "MAT-3", "title": "Тестовый урок",
			"durationSeconds": 120, "attempt": 2,
		},
		"updatedAt": "2026-07-29T12:00:00Z",
	})
	writeTestJSON(t, evaluationPath, map[string]any{
		"generatedAt":    "2026-07-29T12:30:00Z",
		"datasetVersion": "1.1",
		"mode":           "all",
		"summary": map[string]any{
			"passed": true,
			"metrics": map[string]any{
				"search": map[string]any{
					"passed": 34, "total": 34, "hitRate": 1.0, "top1Rate": 0.9,
				},
				"groundedChat": map[string]any{
					"passed": 30, "total": 33, "passRate": 0.91,
				},
				"refusalChat": map[string]any{
					"passed": 8, "total": 8, "passRate": 1.0,
				},
			},
		},
	})
	t.Setenv("TRANSCRIPTION_STATUS_PATH", transcriptionPath)
	t.Setenv("AI_EVALUATION_REPORT_PATH", evaluationPath)
	t.Setenv("VOYAGE_API_KEY", "secret-voyage-value")
	t.Setenv("GEMINI_API_KEY", "secret-gemini-value")

	adminToken := "test-admin-token-123"
	handler := &AIStatusHandler{
		Authenticator: auth.NewStaticTokenAuthenticator(adminToken, auth.Actor{
			ID: "ADMIN-1", Role: "admin", DisplayName: "Администратор",
		}),
		ContractVersion: "contract-test",
		Source:          "fixture",
	}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/ai-mentor/status", nil)
	request.Header.Set("Authorization", "Bearer "+adminToken)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var response aiStatusResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !response.Data.Credentials.VoyageConfigured || !response.Data.Credentials.GeminiConfigured {
		t.Fatalf("credentials = %+v, want both configured", response.Data.Credentials)
	}
	if response.Data.Transcription.Completed != 2 || response.Data.Transcription.Total != 4 {
		t.Fatalf("transcription = %+v", response.Data.Transcription)
	}
	if response.Data.Transcription.State != "running" || response.Data.Transcription.Current == nil {
		t.Fatalf("transcription state = %+v", response.Data.Transcription)
	}
	if !response.Data.Evaluation.Available || !response.Data.Evaluation.Passed {
		t.Fatalf("evaluation = %+v", response.Data.Evaluation)
	}
	body := recorder.Body.String()
	if strings.Contains(body, "secret-voyage-value") || strings.Contains(body, "secret-gemini-value") {
		t.Fatal("response leaked an API key")
	}
}

func TestAIStatusHandlerRejectsNonAdmin(t *testing.T) {
	employeeToken := "test-employee-token-123"
	handler := &AIStatusHandler{
		Authenticator: auth.NewStaticTokenAuthenticator(employeeToken, auth.Actor{
			ID: "EMP-1", Role: "employee", DisplayName: "Сотрудник",
		}),
		ContractVersion: "contract-test",
		Source:          "fixture",
	}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/ai-mentor/status", nil)
	request.Header.Set("Authorization", "Bearer "+employeeToken)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
}

func writeTestJSON(t *testing.T, path string, value any) {
	t.Helper()
	payload, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal fixture: %v", err)
	}
	if err := os.WriteFile(path, payload, 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
}
