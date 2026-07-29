package rag

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultAnthropicModel = "claude-sonnet-5"
	defaultMinScore       = 0.12 // uncalibrated for the local-hash provider; retune once a real embedding provider is wired in
	defaultTopK           = 5
)

// ChatSource is a material a chat answer actually drew from — always derived
// from Search results, never trusted from the model's free text, so a cited
// source is guaranteed to be real.
type ChatSource struct {
	MaterialID  string `json:"materialId"`
	Title       string `json:"title"`
	CourseTitle string `json:"courseTitle"`
}

// ChatAnswer is the full response of ChatService.Ask.
type ChatAnswer struct {
	Answer    string       `json:"answer"`
	Confident bool         `json:"confident"`
	Escalate  bool         `json:"escalate"`
	Sources   []ChatSource `json:"sources"`
}

// noConfidentAnswer is returned whenever retrieval or the model itself is not
// confident — the one required behavior (UC-02): say so honestly, point the
// employee at a human, never guess.
func noConfidentAnswer() ChatAnswer {
	return ChatAnswer{
		Answer:    "В базе знаний нет уверенного ответа на этот вопрос. Обратитесь к своему наставнику или куратору.",
		Confident: false,
		Escalate:  true,
		Sources:   []ChatSource{},
	}
}

// ChatService answers employee questions grounded only in the material
// index: retrieve, then ask Claude to answer using only what was retrieved,
// with the model required to self-report confidence and cite which of the
// retrieved chunks it actually used.
type ChatService struct {
	index      *Index
	apiKey     string
	model      string
	minScore   float64
	httpClient *http.Client
}

// NewChatServiceFromEnv builds a ChatService when ANTHROPIC_API_KEY is set;
// otherwise it returns nil so callers can leave /api/v1/ai/chat unregistered
// rather than serve a route that can never work.
func NewChatServiceFromEnv(index *Index) *ChatService {
	apiKey := strings.TrimSpace(os.Getenv("ANTHROPIC_API_KEY"))
	if apiKey == "" || index == nil {
		return nil
	}
	model := strings.TrimSpace(os.Getenv("ANTHROPIC_MODEL"))
	if model == "" {
		model = defaultAnthropicModel
	}
	minScore := defaultMinScore
	if raw := strings.TrimSpace(os.Getenv("AI_CHAT_MIN_SCORE")); raw != "" {
		if parsed, err := strconv.ParseFloat(raw, 64); err == nil {
			minScore = parsed
		}
	}
	return &ChatService{
		index: index, apiKey: apiKey, model: model, minScore: minScore,
		httpClient: &http.Client{Timeout: 60 * time.Second},
	}
}

// Ask retrieves the closest material chunks and, only if at least one clears
// minScore, asks Claude to answer using solely that context. The model must
// call provide_answer and report its own confidence — a second safety net on
// top of the retrieval-score cutoff, since a bag of chunks can pass the score
// threshold without actually containing the answer.
func (service *ChatService) Ask(ctx context.Context, question string) (ChatAnswer, error) {
	question = strings.TrimSpace(question)
	if question == "" {
		return ChatAnswer{}, fmt.Errorf("question must not be empty")
	}
	results, err := service.index.Search(ctx, question, defaultTopK)
	if err != nil {
		return ChatAnswer{}, fmt.Errorf("search materials: %w", err)
	}
	if len(results) == 0 || results[0].Score < service.minScore {
		return noConfidentAnswer(), nil
	}

	toolResult, err := service.callClaude(ctx, question, results)
	if err != nil {
		return ChatAnswer{}, err
	}
	if !toolResult.Confident {
		return noConfidentAnswer(), nil
	}

	// Only cite materials the model named AND that we actually retrieved —
	// this is what makes citations trustworthy instead of a free-text claim.
	byMaterialID := make(map[string]Result, len(results))
	for _, result := range results {
		byMaterialID[result.MaterialID] = result
	}
	sources := make([]ChatSource, 0, len(toolResult.UsedMaterialIDs))
	seen := make(map[string]bool, len(toolResult.UsedMaterialIDs))
	for _, id := range toolResult.UsedMaterialIDs {
		result, ok := byMaterialID[id]
		if !ok || seen[id] {
			continue
		}
		seen[id] = true
		sources = append(sources, ChatSource{MaterialID: result.MaterialID, Title: result.Title, CourseTitle: result.CourseTitle})
	}
	if len(sources) == 0 {
		// The model claimed confidence but cited nothing we can verify —
		// treat that as not confident rather than show an unsourced answer.
		return noConfidentAnswer(), nil
	}

	return ChatAnswer{Answer: toolResult.Answer, Confident: true, Escalate: false, Sources: sources}, nil
}

const systemPrompt = `Ты — справочный ассистент по обучению для оклейщиков автомобилей плёнкой. Отвечай ТОЛЬКО на основе переданных материалов ниже, не используй общие знания и не додумывай.

Правила:
- Деловой нейтральный тон, без подбадриваний и оценочных комментариев.
- Никогда не давай оценку качеству чьей-либо работы, не советуй кадровые решения (найм, увольнение, повышение), не называй размер зарплаты или коэффициента — это решают только HR и наставники.
- Если материалы не отвечают на вопрос по существу — честно установи confident=false. Не пытайся ответить примерно или по касательной.
- Если отвечаешь — обязательно укажи usedMaterialIds: id только тех материалов, которые ты реально использовал для ответа.`

type claudeToolResult struct {
	Answer          string   `json:"answer"`
	Confident       bool     `json:"confident"`
	UsedMaterialIDs []string `json:"usedMaterialIds"`
}

type anthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type anthropicToolInputSchema struct {
	Type       string         `json:"type"`
	Properties map[string]any `json:"properties"`
	Required   []string       `json:"required"`
}

type anthropicTool struct {
	Name        string                   `json:"name"`
	Description string                   `json:"description"`
	InputSchema anthropicToolInputSchema `json:"input_schema"`
}

type anthropicToolChoice struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

type anthropicRequest struct {
	Model      string              `json:"model"`
	MaxTokens  int                 `json:"max_tokens"`
	System     string              `json:"system"`
	Messages   []anthropicMessage  `json:"messages"`
	Tools      []anthropicTool     `json:"tools"`
	ToolChoice anthropicToolChoice `json:"tool_choice"`
}

type anthropicContentBlock struct {
	Type  string          `json:"type"`
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`
}

type anthropicResponse struct {
	Content []anthropicContentBlock `json:"content"`
	Error   *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (service *ChatService) callClaude(ctx context.Context, question string, results []Result) (claudeToolResult, error) {
	var contextBuilder strings.Builder
	for i, result := range results {
		fmt.Fprintf(&contextBuilder, "[%d] materialId=%s, курс «%s», тема «%s»\n%s\n\n", i+1, result.MaterialID, result.CourseTitle, result.Title, result.Text)
	}
	userMessage := fmt.Sprintf("Материалы:\n\n%s\nВопрос сотрудника: %s", contextBuilder.String(), question)

	payload := anthropicRequest{
		Model:     service.model,
		MaxTokens: 1024,
		System:    systemPrompt,
		Messages:  []anthropicMessage{{Role: "user", Content: userMessage}},
		Tools: []anthropicTool{{
			Name:        "provide_answer",
			Description: "Отдать ответ на вопрос сотрудника вместе с самооценкой уверенности и списком реально использованных материалов.",
			InputSchema: anthropicToolInputSchema{
				Type: "object",
				Properties: map[string]any{
					"answer":          map[string]any{"type": "string", "description": "Ответ сотруднику; пусто, если confident=false"},
					"confident":       map[string]any{"type": "boolean", "description": "true только если материалы действительно отвечают на вопрос по существу"},
					"usedMaterialIds": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "materialId материалов, реально использованных в ответе"},
				},
				Required: []string{"answer", "confident", "usedMaterialIds"},
			},
		}},
		ToolChoice: anthropicToolChoice{Type: "tool", Name: "provide_answer"},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return claudeToolResult{}, fmt.Errorf("encode anthropic request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.anthropic.com/v1/messages", bytes.NewReader(body))
	if err != nil {
		return claudeToolResult{}, fmt.Errorf("build anthropic request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", service.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := service.httpClient.Do(req)
	if err != nil {
		return claudeToolResult{}, fmt.Errorf("call anthropic: %w", err)
	}
	defer resp.Body.Close()

	var decoded anthropicResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return claudeToolResult{}, fmt.Errorf("decode anthropic response: %w", err)
	}
	if decoded.Error != nil {
		return claudeToolResult{}, fmt.Errorf("anthropic error: %s", decoded.Error.Message)
	}
	for _, block := range decoded.Content {
		if block.Type != "tool_use" {
			continue
		}
		var result claudeToolResult
		if err := json.Unmarshal(block.Input, &result); err != nil {
			return claudeToolResult{}, fmt.Errorf("decode tool_use input: %w", err)
		}
		return result, nil
	}
	return claudeToolResult{}, fmt.Errorf("anthropic response had no tool_use block")
}
