package rag

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultGeminiModel = "gemini-flash-latest"
	defaultMinScore    = 0.12 // uncalibrated for the local-hash provider; retune once a real embedding provider is wired in
	defaultTopK        = 5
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
// index: retrieve, then ask Gemini to answer using only what was retrieved,
// with the model required to self-report confidence and cite which of the
// retrieved chunks it actually used.
type ChatService struct {
	index      *Index
	apiKey     string
	model      string
	minScore   float64
	httpClient *http.Client
}

// NewChatServiceFromEnv builds a ChatService when GEMINI_API_KEY is set;
// otherwise it returns nil so callers can leave /api/v1/ai/chat unregistered
// rather than serve a route that can never work.
func NewChatServiceFromEnv(index *Index) *ChatService {
	apiKey := strings.TrimSpace(os.Getenv("GEMINI_API_KEY"))
	if apiKey == "" || index == nil {
		return nil
	}
	model := strings.TrimSpace(os.Getenv("GEMINI_MODEL"))
	if model == "" {
		model = defaultGeminiModel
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
// minScore, asks Gemini to answer using solely that context. The model must
// return the structured answer schema and report its own confidence — a
// second safety net on top of the retrieval-score cutoff, since a bag of
// chunks can pass the score threshold without actually containing the answer.
func (service *ChatService) Ask(ctx context.Context, question string, history ...ChatExchange) (ChatAnswer, error) {
	question = strings.TrimSpace(question)
	if question == "" {
		return ChatAnswer{}, fmt.Errorf("question must not be empty")
	}
	searchQuestion := question
	if len(history) > 0 {
		searchQuestion = history[len(history)-1].Question + "\n" + question
	}
	results, err := service.index.Search(ctx, searchQuestion, defaultTopK)
	if err != nil {
		return ChatAnswer{}, fmt.Errorf("search materials: %w", err)
	}
	if len(results) == 0 || results[0].Score < service.minScore {
		return noConfidentAnswer(), nil
	}

	modelAnswer, err := service.callGemini(ctx, question, results, history)
	if err != nil {
		return ChatAnswer{}, err
	}
	if !modelAnswer.Confident {
		return noConfidentAnswer(), nil
	}

	// Only cite materials the model named AND that we actually retrieved —
	// this is what makes citations trustworthy instead of a free-text claim.
	byMaterialID := make(map[string]Result, len(results))
	for _, result := range results {
		byMaterialID[result.MaterialID] = result
	}
	sources := make([]ChatSource, 0, len(modelAnswer.UsedMaterialIDs))
	seen := make(map[string]bool, len(modelAnswer.UsedMaterialIDs))
	for _, id := range modelAnswer.UsedMaterialIDs {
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

	return ChatAnswer{Answer: modelAnswer.Answer, Confident: true, Escalate: false, Sources: sources}, nil
}

const systemPrompt = `Ты — справочный ассистент по обучению для оклейщиков автомобилей плёнкой. Отвечай ТОЛЬКО на основе переданных материалов ниже, не используй общие знания и не додумывай.

Правила:
- Деловой нейтральный тон, без подбадриваний и оценочных комментариев.
- Никогда не давай оценку качеству чьей-либо работы, не советуй кадровые решения (найм, увольнение, повышение), не называй размер зарплаты или коэффициента — это решают только HR и наставники.
- Если материалы не отвечают на вопрос по существу — честно установи confident=false. Не пытайся ответить примерно или по касательной.
- Если отвечаешь — обязательно укажи usedMaterialIds: id только тех материалов, которые ты реально использовал для ответа.

Отвечай строго в виде JSON-объекта по переданной схеме, без пояснений вокруг него.`

// modelAnswer is the structured shape Gemini is constrained to return via
// generationConfig.responseSchema.
type modelAnswer struct {
	Answer          string   `json:"answer"`
	Confident       bool     `json:"confident"`
	UsedMaterialIDs []string `json:"usedMaterialIds"`
}

type geminiPart struct {
	Text string `json:"text"`
	// Thought marks a reasoning part some Gemini models emit alongside the
	// answer when thinking is on; it carries no usable output and must be
	// skipped when picking the structured-answer text out of the response.
	Thought bool `json:"thought,omitempty"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiGenerationConfig struct {
	ResponseMIMEType string         `json:"responseMimeType"`
	ResponseSchema   map[string]any `json:"responseSchema"`
}

type geminiRequest struct {
	Contents          []geminiContent        `json:"contents"`
	SystemInstruction *geminiContent         `json:"systemInstruction,omitempty"`
	GenerationConfig  geminiGenerationConfig `json:"generationConfig"`
}

// answerSchema constrains Gemini's response to exactly the fields Ask needs,
// standing in for Anthropic's forced tool-call in the previous implementation.
var answerSchema = map[string]any{
	"type": "OBJECT",
	"properties": map[string]any{
		"answer":    map[string]any{"type": "STRING", "description": "Ответ сотруднику; пусто, если confident=false"},
		"confident": map[string]any{"type": "BOOLEAN", "description": "true только если материалы действительно отвечают на вопрос по существу"},
		"usedMaterialIds": map[string]any{
			"type":        "ARRAY",
			"items":       map[string]any{"type": "STRING"},
			"description": "materialId материалов, реально использованных в ответе",
		},
	},
	"required": []string{"answer", "confident", "usedMaterialIds"},
}

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []geminiPart `json:"parts"`
		} `json:"content"`
		FinishReason string `json:"finishReason"`
	} `json:"candidates"`
	PromptFeedback *struct {
		BlockReason string `json:"blockReason"`
	} `json:"promptFeedback"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (service *ChatService) callGemini(ctx context.Context, question string, results []Result, history []ChatExchange) (modelAnswer, error) {
	var contextBuilder strings.Builder
	for i, result := range results {
		fmt.Fprintf(&contextBuilder, "[%d] materialId=%s, курс «%s», тема «%s»\n%s\n\n", i+1, result.MaterialID, result.CourseTitle, result.Title, result.Text)
	}
	var historyBuilder strings.Builder
	start := 0
	if len(history) > DefaultHistoryLimit {
		start = len(history) - DefaultHistoryLimit
	}
	for _, exchange := range history[start:] {
		fmt.Fprintf(&historyBuilder, "Сотрудник: %s\nНаставник: %s\n\n", exchange.Question, exchange.Answer.Answer)
	}
	userMessage := fmt.Sprintf("Предыдущий диалог (только для понимания контекста вопроса; факты бери исключительно из материалов):\n%s\nМатериалы:\n\n%s\nВопрос сотрудника: %s", historyBuilder.String(), contextBuilder.String(), question)

	payload := geminiRequest{
		Contents:          []geminiContent{{Role: "user", Parts: []geminiPart{{Text: userMessage}}}},
		SystemInstruction: &geminiContent{Parts: []geminiPart{{Text: systemPrompt}}},
		GenerationConfig: geminiGenerationConfig{
			ResponseMIMEType: "application/json",
			ResponseSchema:   answerSchema,
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return modelAnswer{}, fmt.Errorf("encode gemini request: %w", err)
	}
	endpoint := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", service.model, url.QueryEscape(service.apiKey))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return modelAnswer{}, fmt.Errorf("build gemini request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := service.httpClient.Do(req)
	if err != nil {
		return modelAnswer{}, fmt.Errorf("call gemini: %w", err)
	}
	defer resp.Body.Close()

	var decoded geminiResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return modelAnswer{}, fmt.Errorf("decode gemini response: %w", err)
	}
	if decoded.Error != nil {
		return modelAnswer{}, fmt.Errorf("gemini error: %s", decoded.Error.Message)
	}
	if len(decoded.Candidates) == 0 {
		reason := "no candidates"
		if decoded.PromptFeedback != nil && decoded.PromptFeedback.BlockReason != "" {
			reason = "blocked: " + decoded.PromptFeedback.BlockReason
		}
		return modelAnswer{}, fmt.Errorf("gemini response had no answer (%s)", reason)
	}
	candidate := decoded.Candidates[0]
	var answerText string
	for _, part := range candidate.Content.Parts {
		if part.Thought || part.Text == "" {
			continue
		}
		answerText = part.Text
		break
	}
	if answerText == "" {
		return modelAnswer{}, fmt.Errorf("gemini response had no answer text")
	}

	var result modelAnswer
	if err := json.Unmarshal([]byte(answerText), &result); err != nil {
		return modelAnswer{}, fmt.Errorf("decode structured answer: %w", err)
	}
	return result, nil
}
