package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

type LearningTestsHandler struct {
	Store                   LearningTestRepository
	Workflow                LearningTestWorkflow
	Authenticator           auth.Authenticator
	ContractVersion, Source string
	Now                     func() time.Time
}

func (h *LearningTestsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if actor.Role != "admin" && actor.Role != "employee" {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
				Code: "forbidden", Message: "Тесты доступны сотруднику и администратору.",
			})
			return
		}
		items, err := h.Store.ListLearningTests(strings.TrimSpace(r.URL.Query().Get("courseId")))
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		filtered := make([]fixture.LearningTest, 0, len(items))
		for _, item := range items {
			if actor.Role == "employee" {
				if item.Status != fixture.LearningTestPublished {
					continue
				}
				item = fixture.RedactLearningTest(item)
			}
			filtered = append(filtered, item)
		}
		writeJSON(w, http.StatusOK, struct {
			Data struct {
				Items []fixture.LearningTest `json:"items"`
				Total int                    `json:"total"`
			} `json:"data"`
			Meta responseMeta `json:"meta"`
		}{Data: struct {
			Items []fixture.LearningTest `json:"items"`
			Total int                    `json:"total"`
		}{Items: filtered, Total: len(filtered)}, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	case http.MethodPost:
		var input fixture.LearningTestCreateInput
		if err := decodeWriteBody(w, r, &input); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
			return
		}
		result, err := h.Workflow.CreateLearningTest(input, actor, currentTime(h.Now))
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusCreated, struct {
			Data fixture.LearningTestOperationResult `json:"data"`
			Meta responseMeta                        `json:"meta"`
		}{result, newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

type LearningTestHandler struct {
	Store                   LearningTestRepository
	Workflow                LearningTestWorkflow
	Authenticator           auth.Authenticator
	ContractVersion, Source string
	Now                     func() time.Time
}

func (h *LearningTestHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	id := r.PathValue("id")
	switch r.Method {
	case http.MethodGet:
		if actor.Role != "admin" && actor.Role != "employee" {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
				Code: "forbidden", Message: "Тест доступен сотруднику и администратору.",
			})
			return
		}
		item, ok, err := h.Store.GetLearningTest(id)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		if !ok || (actor.Role == "employee" && item.Status != fixture.LearningTestPublished) {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "not_found", Message: "Тест не найден."})
			return
		}
		if actor.Role == "employee" {
			item = fixture.RedactLearningTest(item)
		}
		writeJSON(w, http.StatusOK, struct {
			Data fixture.LearningTest `json:"data"`
			Meta responseMeta         `json:"meta"`
		}{item, newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	case http.MethodPatch:
		var input fixture.LearningTestUpdateInput
		if err := decodeWriteBody(w, r, &input); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
			return
		}
		result, err := h.Workflow.UpdateLearningTest(id, input, actor, currentTime(h.Now))
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusOK, struct {
			Data fixture.LearningTestOperationResult `json:"data"`
			Meta responseMeta                        `json:"meta"`
		}{result, newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPatch)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

type LearningTestAttemptsHandler struct {
	Store                   LearningTestRepository
	Workflow                LearningTestWorkflow
	Authenticator           auth.Authenticator
	ContractVersion, Source string
	Now                     func() time.Time
}

func (h *LearningTestAttemptsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	employeeID := r.PathValue("id")
	switch r.Method {
	case http.MethodGet:
		if actor.Role != "admin" && !(actor.Role == "employee" && actor.ID == employeeID) {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{
				Code: "forbidden", Message: "История попыток доступна сотруднику и администратору.",
			})
			return
		}
		items, err := h.Store.ListLearningTestAttempts(employeeID, strings.TrimSpace(r.URL.Query().Get("testId")))
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusOK, struct {
			Data struct {
				Items []fixture.LearningTestAttempt `json:"items"`
				Total int                           `json:"total"`
			} `json:"data"`
			Meta responseMeta `json:"meta"`
		}{Data: struct {
			Items []fixture.LearningTestAttempt `json:"items"`
			Total int                           `json:"total"`
		}{Items: items, Total: len(items)}, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	case http.MethodPost:
		var input fixture.LearningTestAttemptInput
		if err := decodeWriteBody(w, r, &input); err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
			return
		}
		result, err := h.Workflow.SubmitLearningTestAttempt(employeeID, input, actor, currentTime(h.Now))
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		writeJSON(w, http.StatusCreated, struct {
			Data fixture.LearningTestAttemptResult `json:"data"`
			Meta responseMeta                      `json:"meta"`
		}{result, newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
