package handler

import (
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
	"github.com/wearminsk-collab/wrapper/backend/internal/localmedia"
)

// PracticalTaskAssignmentHandler creates a manually assigned task for an employee.
type PracticalTaskAssignmentHandler struct {
	Workflow        PracticeWorkflow
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *PracticalTaskAssignmentHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowPost(w, r) {
		return
	}
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	var input fixture.PracticalTaskAssignmentInput
	if err := decodeWriteBody(w, r, &input); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
		return
	}
	result, err := h.Workflow.AssignTask(r.PathValue("id"), input, actor, currentTime(h.Now))
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	writeJSON(w, http.StatusCreated, practiceOperationResponse{
		Data: result,
		Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
	})
}

// PracticeSubmissionHandler accepts one immutable multipart employee submission.
type PracticeSubmissionHandler struct {
	Workflow        PracticeWorkflow
	Authenticator   auth.Authenticator
	Media           *localmedia.Store
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *PracticeSubmissionHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowPost(w, r) {
		return
	}
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, localmedia.MaxRequestBytes)
	if err := r.ParseMultipartForm(2 << 20); err != nil {
		var maxBytesError *http.MaxBytesError
		message := "Некорректные multipart-данные."
		if errors.As(err, &maxBytesError) {
			message = "Общий размер фотографий превышает допустимый лимит."
		}
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: message})
		return
	}
	defer r.MultipartForm.RemoveAll()

	expectedVersion, err := strconv.Atoi(strings.TrimSpace(r.FormValue("expectedVersion")))
	if err != nil || expectedVersion < 1 {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: "expectedVersion должен быть целым числом не меньше 1."})
		return
	}
	evidence, cleanup, err := h.Media.SaveImages(r.MultipartForm.File["photos"])
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
		return
	}
	input := fixture.PracticeSubmissionInput{
		Comment: strings.TrimSpace(r.FormValue("comment")), Evidence: evidence, ExpectedVersion: expectedVersion,
	}
	result, err := h.Workflow.SubmitAttempt(r.PathValue("id"), input, actor, currentTime(h.Now))
	if err != nil {
		cleanup()
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	writeJSON(w, http.StatusCreated, practiceOperationResponse{
		Data: result,
		Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r),
	})
}

// EvidenceHandler serves locally stored pilot photographs by opaque ID.
type EvidenceHandler struct {
	Media *localmedia.Store
}

func (h *EvidenceHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowGet(w, r) {
		return
	}
	file, mimeType, size, err := h.Media.Open(r.PathValue("id"))
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "cannot load evidence", http.StatusInternalServerError)
		return
	}
	defer file.Close()
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = io.Copy(w, file)
}
