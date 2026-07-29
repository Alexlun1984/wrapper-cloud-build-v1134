package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
	"github.com/wearminsk-collab/wrapper/backend/internal/rag"
)

type materialSearchData struct {
	Items []rag.Result `json:"items"`
	Total int          `json:"total"`
}

type materialSearchResponse struct {
	Data materialSearchData `json:"data"`
	Meta responseMeta       `json:"meta"`
}

// AIMaterialSearchHandler is the retrieval half of RAG: given a question, it
// returns the learning-material chunks a later chat/completion step should
// ground its answer in and cite. It does not call an LLM itself.
type AIMaterialSearchHandler struct {
	Index           *rag.Index
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *AIMaterialSearchHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, err := authenticatedReviewActor(r, h.Authenticator); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	query := r.URL.Query().Get("query")
	if query == "" {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: "Укажите параметр query."})
		return
	}
	limit := 5
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 && parsed <= 20 {
			limit = parsed
		}
	}
	results, err := h.Index.Search(r.Context(), query, limit)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "network", Message: "Не удалось выполнить поиск по материалам."})
		return
	}
	writeJSON(w, http.StatusOK, materialSearchResponse{
		Data: materialSearchData{Items: results, Total: len(results)},
		Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
	})
}
