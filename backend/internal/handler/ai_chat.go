package handler

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
	"github.com/wearminsk-collab/wrapper/backend/internal/rag"
)

type ChatHistoryRepository interface {
	ListChatHistory(context.Context, string, int) ([]rag.ChatExchange, error)
	AppendChatExchange(context.Context, string, string, rag.ChatAnswer, time.Time) (rag.ChatExchange, error)
	ClearChatHistory(context.Context, string) error
}

type aiChatInput struct {
	Question string `json:"question"`
}

type aiChatResponse struct {
	Data rag.ChatAnswer `json:"data"`
	Meta responseMeta   `json:"meta"`
}

type aiChatHistoryResponse struct {
	Items []rag.ChatExchange `json:"items"`
	Meta  responseMeta       `json:"meta"`
}

type AIChatHandler struct {
	Chat            *rag.ChatService
	History         ChatHistoryRepository
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *AIChatHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	switch r.Method {
	case http.MethodGet:
		items, err := h.History.ListChatHistory(r.Context(), actor.ID, 100)
		if err != nil {
			h.writeError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, aiChatHistoryResponse{Items: items, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	case http.MethodDelete:
		if err := h.History.ClearChatHistory(r.Context(), actor.ID); err != nil {
			h.writeError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, aiChatHistoryResponse{Items: []rag.ChatExchange{}, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	case http.MethodPost:
		h.post(w, r, actor.ID)
	default:
		w.Header().Set("Allow", "GET, POST, DELETE")
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *AIChatHandler) post(w http.ResponseWriter, r *http.Request, actorID string) {
	var input aiChatInput
	if err := decodeWriteBody(w, r, &input); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
		return
	}
	input.Question = strings.TrimSpace(input.Question)
	history, err := h.History.ListChatHistory(r.Context(), actorID, rag.DefaultHistoryLimit)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	answer, err := h.Chat.Ask(r.Context(), input.Question, history...)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
		return
	}
	if _, err := h.History.AppendChatExchange(r.Context(), actorID, input.Question, answer, currentTime(h.Now)); err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, aiChatResponse{Data: answer, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
}

func (h *AIChatHandler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "internal_error", Message: err.Error()})
}
