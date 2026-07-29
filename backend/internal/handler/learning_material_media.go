package handler

import (
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/auth"
	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
	"github.com/wearminsk-collab/wrapper/backend/internal/localmedia"
)

type LearningMaterialMediaWorkflow interface {
	SetLearningMaterialMedia(id string, input fixture.LearningMaterialMediaInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningMaterialOperationResult, error)
	ClearLearningMaterialMedia(id string, input fixture.LearningMaterialArchiveInput, actor fixture.ReviewActor, now time.Time) (fixture.LearningMaterialOperationResult, error)
}

type LearningMaterialMediaHandler struct {
	Store           LearningMaterialRepository
	Workflow        LearningMaterialMediaWorkflow
	Media           *localmedia.Store
	Authenticator   auth.Authenticator
	ContractVersion string
	Source          string
	Now             func() time.Time
}

func (h *LearningMaterialMediaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	switch r.Method {
	case http.MethodGet:
		h.serveMedia(w, r, id)
	case http.MethodPost:
		h.uploadMedia(w, r, id)
	case http.MethodDelete:
		h.clearMedia(w, r, id)
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPost+", "+http.MethodDelete)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *LearningMaterialMediaHandler) serveMedia(w http.ResponseWriter, r *http.Request, id string) {
	item, ok, err := h.Store.GetLearningMaterial(id)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	if !ok || strings.TrimSpace(item.MediaRelativePath) == "" {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "not_found", Message: "Видео материала не найдено."})
		return
	}
	file, contentType, size, err := h.Media.OpenLearningMedia(item.MediaRelativePath)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "not_found", Message: "Локальный видеофайл недоступен."})
		return
	}
	defer file.Close()

	rangeHeader := r.Header.Get("Range")
	if rangeHeader == "" {
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
		w.Header().Set("Cache-Control", "private, no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = io.Copy(w, file)
		return
	}

	start, end, ok := parseByteRange(rangeHeader, size)
	if !ok {
		w.Header().Set("Content-Range", "bytes */"+strconv.FormatInt(size, 10))
		http.Error(w, "invalid range", http.StatusRequestedRangeNotSatisfiable)
		return
	}
	if _, err := file.Seek(start, io.SeekStart); err != nil {
		http.Error(w, "seek failed", http.StatusInternalServerError)
		return
	}
	length := end - start + 1
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", strconv.FormatInt(length, 10))
	w.Header().Set("Content-Range", "bytes "+strconv.FormatInt(start, 10)+"-"+strconv.FormatInt(end, 10)+"/"+strconv.FormatInt(size, 10))
	w.Header().Set("Cache-Control", "private, no-store")
	w.WriteHeader(http.StatusPartialContent)
	_, _ = io.CopyN(w, file, length)
}

func (h *LearningMaterialMediaHandler) uploadMedia(w http.ResponseWriter, r *http.Request, id string) {
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	if err := r.ParseMultipartForm(localmedia.MaxLearningMediaBytes + (8 << 20)); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: "Не удалось прочитать файл. Максимум 500 МБ."})
		return
	}
	fileHeader, err := firstMultipartFile(r, "file", "media", "video")
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: "Приложите видеофайл в поле file."})
		return
	}
	expectedVersion, _ := strconv.Atoi(strings.TrimSpace(r.FormValue("expectedVersion")))
	reason := strings.TrimSpace(r.FormValue("reason"))
	if reason == "" {
		reason = "Загрузка видеоматериала"
	}

	item, ok, err := h.Store.GetLearningMaterial(id)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	if !ok {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "not_found", Message: "Учебный материал не найден."})
		return
	}
	previousPath := item.MediaRelativePath

	saved, cleanup, err := h.Media.SaveLearningVideo(id, fileHeader)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
		return
	}
	result, err := h.Workflow.SetLearningMaterialMedia(id, fixture.LearningMaterialMediaInput{
		FileName: saved.FileName, RelativePath: saved.RelativePath, ContentType: saved.ContentType,
		SizeBytes: saved.SizeBytes, Reason: reason, ExpectedVersion: expectedVersion,
	}, actor, currentTime(h.Now))
	if err != nil {
		cleanup()
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	if previousPath != "" && previousPath != saved.RelativePath {
		_ = h.Media.RemoveLearningMedia(previousPath)
	}
	writeJSON(w, http.StatusOK, learningMaterialOperationResponse{Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
}

func (h *LearningMaterialMediaHandler) clearMedia(w http.ResponseWriter, r *http.Request, id string) {
	actor, err := authenticatedReviewActor(r, h.Authenticator)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	var input fixture.LearningMaterialArchiveInput
	if err := decodeWriteBody(w, r, &input); err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "validation_error", Message: err.Error()})
		return
	}
	item, ok, err := h.Store.GetLearningMaterial(id)
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	if !ok {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, &fixture.PracticeError{Code: "not_found", Message: "Учебный материал не найден."})
		return
	}
	previousPath := item.MediaRelativePath
	result, err := h.Workflow.ClearLearningMaterialMedia(id, input, actor, currentTime(h.Now))
	if err != nil {
		writePracticeError(w, r, h.ContractVersion, h.Source, h.Now, err)
		return
	}
	if previousPath != "" {
		_ = h.Media.RemoveLearningMedia(previousPath)
	}
	writeJSON(w, http.StatusOK, learningMaterialOperationResponse{Data: result, Meta: newResponseMetaWithSource(h.ContractVersion, h.Source, h.Now, r)})
}

func firstMultipartFile(r *http.Request, names ...string) (*multipart.FileHeader, error) {
	for _, name := range names {
		if _, header, err := r.FormFile(name); err == nil {
			return header, nil
		}
	}
	return nil, errMissingMediaFile
}

var errMissingMediaFile = &fixture.PracticeError{Code: "validation_error", Message: "Приложите видеофайл в поле file."}

func parseByteRange(header string, size int64) (start, end int64, ok bool) {
	if !strings.HasPrefix(header, "bytes=") {
		return 0, 0, false
	}
	spec := strings.TrimPrefix(header, "bytes=")
	parts := strings.Split(spec, "-")
	if len(parts) != 2 {
		return 0, 0, false
	}
	if parts[0] == "" {
		suffix, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil || suffix <= 0 {
			return 0, 0, false
		}
		if suffix > size {
			suffix = size
		}
		return size - suffix, size - 1, true
	}
	start, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || start < 0 {
		return 0, 0, false
	}
	if parts[1] == "" {
		end = size - 1
	} else {
		end, err = strconv.ParseInt(parts[1], 10, 64)
		if err != nil {
			return 0, 0, false
		}
	}
	if start >= size || end < start {
		return 0, 0, false
	}
	if end >= size {
		end = size - 1
	}
	return start, end, true
}
