package handler

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
	"github.com/wearminsk-collab/wrapper/backend/internal/rag"
)

const (
	defaultTranscriptionStatusPath = "../.cache/transcribe-unicraft-status.json"
	defaultAIEvaluationReportPath  = "../.cache/ai-mentor-regression-report.json"
	defaultGeminiModel             = "gemini-flash-latest"
)

type aiStatusResponse struct {
	Data AIStatusData `json:"data"`
	Meta responseMeta `json:"meta"`
}

type AIStatusData struct {
	ReleaseReady  bool                  `json:"releaseReady"`
	Runtime       AIRuntimeStatus       `json:"runtime"`
	Credentials   AICredentialStatus    `json:"credentials"`
	Index         AIIndexStatus         `json:"index"`
	Transcription AITranscriptionStatus `json:"transcription"`
	Evaluation    AIEvaluationStatus    `json:"evaluation"`
}

type AIRuntimeStatus struct {
	Ready           bool   `json:"ready"`
	SearchAvailable bool   `json:"searchAvailable"`
	ChatAvailable   bool   `json:"chatAvailable"`
	GeminiModel     string `json:"geminiModel"`
}

type AICredentialStatus struct {
	VoyageConfigured bool `json:"voyageConfigured"`
	GeminiConfigured bool `json:"geminiConfigured"`
}

type AIIndexStatus struct {
	Available   bool   `json:"available"`
	Provider    string `json:"provider"`
	Dimensions  int    `json:"dimensions"`
	Chunks      int    `json:"chunks"`
	Materials   int    `json:"materials"`
	GeneratedAt string `json:"generatedAt,omitempty"`
}

type AITranscriptionFailure struct {
	MaterialID string `json:"materialId"`
	Error      string `json:"error"`
}

type AITranscriptionCurrent struct {
	Index           int    `json:"index"`
	MaterialID      string `json:"materialId"`
	Title           string `json:"title"`
	DurationSeconds int    `json:"durationSeconds"`
	Attempt         int    `json:"attempt"`
}

type AITranscriptionStatus struct {
	Available       bool                     `json:"available"`
	State           string                   `json:"state"`
	Completed       int                      `json:"completed"`
	Failed          int                      `json:"failed"`
	Total           int                      `json:"total"`
	ProgressPercent float64                  `json:"progressPercent"`
	Current         *AITranscriptionCurrent  `json:"current,omitempty"`
	Failures        []AITranscriptionFailure `json:"failures"`
	UpdatedAt       string                   `json:"updatedAt,omitempty"`
	FinishedAt      string                   `json:"finishedAt,omitempty"`
}

type AIEvaluationMetric struct {
	Passed   int      `json:"passed"`
	Total    int      `json:"total"`
	HitRate  *float64 `json:"hitRate,omitempty"`
	PassRate *float64 `json:"passRate,omitempty"`
	Top1Rate *float64 `json:"top1Rate,omitempty"`
}

type AIEvaluationStatus struct {
	Available    bool               `json:"available"`
	Passed       bool               `json:"passed"`
	GeneratedAt  string             `json:"generatedAt,omitempty"`
	Dataset      string             `json:"datasetVersion,omitempty"`
	Mode         string             `json:"mode,omitempty"`
	Search       AIEvaluationMetric `json:"search"`
	GroundedChat AIEvaluationMetric `json:"groundedChat"`
	RefusalChat  AIEvaluationMetric `json:"refusalChat"`
}

type transcriptionStatusFile struct {
	Completed  []string                 `json:"completed"`
	Failed     []AITranscriptionFailure `json:"failed"`
	Total      int                      `json:"total"`
	Current    *AITranscriptionCurrent  `json:"current"`
	UpdatedAt  string                   `json:"updatedAt"`
	FinishedAt string                   `json:"finishedAt"`
}

type evaluationReportFile struct {
	GeneratedAt    string `json:"generatedAt"`
	DatasetVersion string `json:"datasetVersion"`
	Mode           string `json:"mode"`
	Summary        struct {
		Passed  bool `json:"passed"`
		Metrics struct {
			Search struct {
				Passed   int      `json:"passed"`
				Total    int      `json:"total"`
				HitRate  *float64 `json:"hitRate"`
				Top1Rate *float64 `json:"top1Rate"`
			} `json:"search"`
			GroundedChat struct {
				Passed   int      `json:"passed"`
				Total    int      `json:"total"`
				PassRate *float64 `json:"passRate"`
			} `json:"groundedChat"`
			RefusalChat struct {
				Passed   int      `json:"passed"`
				Total    int      `json:"total"`
				PassRate *float64 `json:"passRate"`
			} `json:"refusalChat"`
		} `json:"metrics"`
	} `json:"summary"`
}

type AIStatusHandler struct {
	Index           *rag.Index
	Chat            *rag.ChatService
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *AIStatusHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	if !fixture.CanActAsAdmin(actor.Role) {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
			Code: "forbidden", Message: "Состояние AI-наставника доступно только администратору.",
		})
		return
	}

	indexStatus := AIIndexStatus{}
	if h.Index != nil {
		stats := h.Index.Stats()
		indexStatus = AIIndexStatus{
			Available: true, Provider: stats.Provider, Dimensions: stats.Dimensions,
			Chunks: stats.Chunks, Materials: stats.Materials, GeneratedAt: stats.GeneratedAt,
		}
	}
	geminiModel := strings.TrimSpace(os.Getenv("GEMINI_MODEL"))
	if geminiModel == "" {
		geminiModel = defaultGeminiModel
	}
	transcription := readTranscriptionStatus(envPath("TRANSCRIPTION_STATUS_PATH", defaultTranscriptionStatusPath))
	evaluation := readEvaluationStatus(envPath("AI_EVALUATION_REPORT_PATH", defaultAIEvaluationReportPath))
	runtimeReady := h.Index != nil && h.Chat != nil
	releaseReady := runtimeReady &&
		transcription.State == "complete" &&
		evaluation.Available &&
		evaluation.Passed
	data := AIStatusData{
		ReleaseReady: releaseReady,
		Runtime: AIRuntimeStatus{
			Ready: runtimeReady, SearchAvailable: h.Index != nil,
			ChatAvailable: h.Chat != nil, GeminiModel: geminiModel,
		},
		Credentials: AICredentialStatus{
			VoyageConfigured: strings.TrimSpace(os.Getenv("VOYAGE_API_KEY")) != "",
			GeminiConfigured: strings.TrimSpace(os.Getenv("GEMINI_API_KEY")) != "" ||
				strings.TrimSpace(os.Getenv("GOOGLE_CLOUD_PROJECT")) != "" ||
				strings.TrimSpace(os.Getenv("GCP_PROJECT")) != "",
		},
		Index:         indexStatus,
		Transcription: transcription,
		Evaluation:    evaluation,
	}
	writeJSON(w, http.StatusOK, aiStatusResponse{
		Data: data,
		Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
	})
}

func envPath(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}

func readTranscriptionStatus(path string) AITranscriptionStatus {
	status := AITranscriptionStatus{State: "unavailable", Failures: []AITranscriptionFailure{}}
	payload, err := os.ReadFile(path)
	if err != nil {
		return status
	}
	var file transcriptionStatusFile
	if err := json.Unmarshal(payload, &file); err != nil {
		return status
	}
	status.Available = true
	status.Completed = len(file.Completed)
	status.Failed = len(file.Failed)
	status.Total = file.Total
	status.Current = file.Current
	status.Failures = file.Failed
	status.UpdatedAt = file.UpdatedAt
	status.FinishedAt = file.FinishedAt
	if status.Total > 0 {
		status.ProgressPercent = float64(status.Completed) / float64(status.Total) * 100
	}
	switch {
	case status.Total > 0 && status.Completed == status.Total && status.Failed == 0:
		status.State = "complete"
	case status.Current != nil:
		status.State = "running"
	case status.Failed > 0:
		status.State = "attention"
	default:
		status.State = "pending"
	}
	return status
}

func readEvaluationStatus(path string) AIEvaluationStatus {
	status := AIEvaluationStatus{}
	payload, err := os.ReadFile(path)
	if err != nil {
		return status
	}
	var file evaluationReportFile
	if err := json.Unmarshal(payload, &file); err != nil {
		return status
	}
	status.Available = true
	status.Passed = file.Summary.Passed
	status.GeneratedAt = file.GeneratedAt
	status.Dataset = file.DatasetVersion
	status.Mode = file.Mode
	status.Search = AIEvaluationMetric{
		Passed: file.Summary.Metrics.Search.Passed, Total: file.Summary.Metrics.Search.Total,
		HitRate: file.Summary.Metrics.Search.HitRate, Top1Rate: file.Summary.Metrics.Search.Top1Rate,
	}
	status.GroundedChat = AIEvaluationMetric{
		Passed: file.Summary.Metrics.GroundedChat.Passed, Total: file.Summary.Metrics.GroundedChat.Total,
		PassRate: file.Summary.Metrics.GroundedChat.PassRate,
	}
	status.RefusalChat = AIEvaluationMetric{
		Passed: file.Summary.Metrics.RefusalChat.Passed, Total: file.Summary.Metrics.RefusalChat.Total,
		PassRate: file.Summary.Metrics.RefusalChat.PassRate,
	}
	return status
}
