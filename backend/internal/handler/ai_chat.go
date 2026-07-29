package handler

import (
	"net/http"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
	"github.com/wearminsk-collab/wrapper/backend/internal/rag"
)

type aiChatInput struct {
	Question string `json:"question"`
}

type aiChatResponse struct {
	Data rag.ChatAnswer `json:"data"`
	Meta responseMeta   `json:"meta"`
}

// AIChatHandler answers a question grounded in the material index. It never
// falls back to the model's general knowledge: below the retrieval-score
// threshold, or when the model itself is not confident, it says so and
// points the employee at a human instead of guessing.
type AIChatHandler struct {
	Chat            *rag.ChatService
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *AIChatHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowPost(w, r) {
		return
	}
	if _, err := authenticatedReviewActor(r, h.Authenticator); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	var input aiChatInput
	if err := decodeWriteBody(w, r, &input); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
		return
	}
	answer, err := h.Chat.Ask(r.Context(), input.Question)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, aiChatResponse{Data: answer, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
}
