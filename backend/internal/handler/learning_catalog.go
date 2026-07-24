package handler

import (
	"net/http"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

type LearningCoursesHandler struct {
	Store                   LearningCatalogRepository
	ContractVersion, Source string
	Now                     func() time.Time
}

func (h *LearningCoursesHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowGet(w, r) {
		return
	}
	items, err := h.Store.ListLearningCourses()
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Data struct {
			Items []fixture.LearningCourse `json:"items"`
			Total int                      `json:"total"`
		} `json:"data"`
		Meta responseMeta `json:"meta"`
	}{Data: struct {
		Items []fixture.LearningCourse `json:"items"`
		Total int                      `json:"total"`
	}{items, len(items)}, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
}

type LearningCourseHandler struct {
	Store                   LearningCatalogRepository
	Workflow                LearningCatalogWorkflow
	Authenticator           auth.Authenticator
	ContractVersion, Source string
	Now                     func() time.Time
}

func (h *LearningCourseHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if r.Method == http.MethodGet {
		item, ok, err := h.Store.GetLearningCourse(id)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		if !ok {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "not_found", Message: "Курс не найден."})
			return
		}
		writeJSON(w, http.StatusOK, struct {
			Data fixture.LearningCourse `json:"data"`
			Meta responseMeta           `json:"meta"`
		}{item, newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
		return
	}
	if r.Method != http.MethodPatch {
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPatch)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	var input fixture.LearningCourseUpdateInput
	if err := decodeWriteBody(w, r, &input); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
		return
	}
	result, err := h.Workflow.UpdateLearningCourse(id, input, actor, currentTime(h.Now))
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Data fixture.LearningCatalogOperationResult `json:"data"`
		Meta responseMeta                           `json:"meta"`
	}{result, newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
}

type LearningLessonsHandler struct {
	Store                   LearningCatalogRepository
	ContractVersion, Source string
	Now                     func() time.Time
}

func (h *LearningLessonsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowGet(w, r) {
		return
	}
	items, err := h.Store.ListLearningLessons(r.URL.Query().Get("courseId"))
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Data struct {
			Items []fixture.LearningLesson `json:"items"`
			Total int                      `json:"total"`
		} `json:"data"`
		Meta responseMeta `json:"meta"`
	}{Data: struct {
		Items []fixture.LearningLesson `json:"items"`
		Total int                      `json:"total"`
	}{items, len(items)}, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
}

type LearningLessonHandler struct {
	Store                   LearningCatalogRepository
	Workflow                LearningCatalogWorkflow
	Authenticator           auth.Authenticator
	ContractVersion, Source string
	Now                     func() time.Time
}

func (h *LearningLessonHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if r.Method == http.MethodGet {
		item, ok, err := h.Store.GetLearningLesson(id)
		if err != nil {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
			return
		}
		if !ok {
			writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "not_found", Message: "Урок не найден."})
			return
		}
		writeJSON(w, http.StatusOK, struct {
			Data fixture.LearningLesson `json:"data"`
			Meta responseMeta           `json:"meta"`
		}{item, newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
		return
	}
	if r.Method != http.MethodPatch {
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPatch)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	var input fixture.LearningLessonUpdateInput
	if err := decodeWriteBody(w, r, &input); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
		return
	}
	result, err := h.Workflow.UpdateLearningLesson(id, input, actor, currentTime(h.Now))
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Data fixture.LearningCatalogOperationResult `json:"data"`
		Meta responseMeta                           `json:"meta"`
	}{result, newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
}
