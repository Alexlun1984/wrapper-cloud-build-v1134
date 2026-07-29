package localmedia

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	MaxLearningMediaBytes = int64(500 << 20) // 500 MiB
	learningMediaDir      = "learning-media"
)

var allowedLearningVideos = map[string]string{
	"video/mp4":        ".mp4",
	"video/webm":       ".webm",
	"video/x-matroska": ".mkv",
	"video/quicktime":  ".mov",
}

var safeMaterialIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{1,79}$`)

type LearningMediaFile struct {
	FileName     string
	RelativePath string
	ContentType  string
	SizeBytes    int64
	AbsolutePath string
}

// SaveLearningVideo stores a single video under learning-media/{materialId}/.
func (store *Store) SaveLearningVideo(materialID string, header *multipart.FileHeader) (LearningMediaFile, func(), error) {
	materialID = strings.TrimSpace(materialID)
	if !safeMaterialIDPattern.MatchString(materialID) {
		return LearningMediaFile{}, func() {}, fmt.Errorf("недопустимый идентификатор материала")
	}
	if header == nil {
		return LearningMediaFile{}, func() {}, fmt.Errorf("приложите видеофайл")
	}
	source, err := header.Open()
	if err != nil {
		return LearningMediaFile{}, func() {}, fmt.Errorf("не удалось открыть видео %q", header.Filename)
	}
	defer source.Close()

	buffer := make([]byte, 512)
	read, readErr := io.ReadFull(source, buffer)
	if readErr != nil && !errors.Is(readErr, io.ErrUnexpectedEOF) {
		return LearningMediaFile{}, func() {}, fmt.Errorf("не удалось прочитать видео %q", header.Filename)
	}
	if read == 0 {
		return LearningMediaFile{}, func() {}, fmt.Errorf("видео %q пусто", header.Filename)
	}
	mimeType := http.DetectContentType(buffer[:read])
	extension, allowed := allowedLearningVideos[mimeType]
	if !allowed {
		// Some mp4 files are detected as application/octet-stream — fall back to extension.
		ext := strings.ToLower(filepath.Ext(header.Filename))
		switch ext {
		case ".mp4":
			mimeType, extension, allowed = "video/mp4", ".mp4", true
		case ".webm":
			mimeType, extension, allowed = "video/webm", ".webm", true
		case ".mkv":
			mimeType, extension, allowed = "video/x-matroska", ".mkv", true
		case ".mov":
			mimeType, extension, allowed = "video/quicktime", ".mov", true
		}
	}
	if !allowed {
		return LearningMediaFile{}, func() {}, fmt.Errorf("файл %q должен быть видео MP4, WebM, MKV или MOV", header.Filename)
	}
	if _, err := source.Seek(0, io.SeekStart); err != nil {
		return LearningMediaFile{}, func() {}, fmt.Errorf("не удалось обработать видео %q", header.Filename)
	}

	dir := filepath.Join(store.root, learningMediaDir, materialID)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return LearningMediaFile{}, func() {}, fmt.Errorf("создать каталог медиа: %w", err)
	}
	temp, err := os.CreateTemp(dir, ".upload-*")
	if err != nil {
		return LearningMediaFile{}, func() {}, fmt.Errorf("создать временный файл: %w", err)
	}
	tempPath := temp.Name()
	removeTemp := true
	cleanup := func() {
		_ = os.Remove(tempPath)
	}
	defer func() {
		_ = temp.Close()
		if removeTemp {
			_ = os.Remove(tempPath)
		}
	}()

	size, err := io.Copy(temp, io.LimitReader(source, MaxLearningMediaBytes+1))
	if err != nil {
		return LearningMediaFile{}, cleanup, fmt.Errorf("сохранить видео %q: %w", header.Filename, err)
	}
	if size > MaxLearningMediaBytes {
		return LearningMediaFile{}, cleanup, fmt.Errorf("файл %q превышает 500 МБ", header.Filename)
	}
	if err := temp.Sync(); err != nil {
		return LearningMediaFile{}, cleanup, fmt.Errorf("синхронизировать видео %q: %w", header.Filename, err)
	}
	if err := temp.Close(); err != nil {
		return LearningMediaFile{}, cleanup, fmt.Errorf("закрыть видео %q: %w", header.Filename, err)
	}

	baseName := sanitizeFileName(header.Filename, extension)
	finalPath := filepath.Join(dir, baseName)
	_ = os.Remove(finalPath)
	if err := os.Rename(tempPath, finalPath); err != nil {
		return LearningMediaFile{}, cleanup, fmt.Errorf("завершить сохранение видео %q: %w", header.Filename, err)
	}
	removeTemp = false
	relative := filepath.ToSlash(filepath.Join(learningMediaDir, materialID, baseName))
	return LearningMediaFile{
		FileName:     baseName,
		RelativePath: relative,
		ContentType:  mimeType,
		SizeBytes:    size,
		AbsolutePath: finalPath,
	}, func() { _ = os.Remove(finalPath) }, nil
}

// OpenLearningMedia opens a previously stored relative path under the upload root.
func (store *Store) OpenLearningMedia(relativePath string) (*os.File, string, int64, error) {
	absolute, err := store.resolveLearningMediaPath(relativePath)
	if err != nil {
		return nil, "", 0, err
	}
	file, err := os.Open(absolute)
	if err != nil {
		return nil, "", 0, err
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, "", 0, err
	}
	contentType := contentTypeForExt(filepath.Ext(absolute))
	return file, contentType, info.Size(), nil
}

// RemoveLearningMedia deletes a stored relative path if it lives under learning-media/.
func (store *Store) RemoveLearningMedia(relativePath string) error {
	absolute, err := store.resolveLearningMediaPath(relativePath)
	if err != nil {
		return err
	}
	if err := os.Remove(absolute); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func (store *Store) resolveLearningMediaPath(relativePath string) (string, error) {
	relativePath = strings.TrimSpace(strings.ReplaceAll(relativePath, "\\", "/"))
	if relativePath == "" || strings.Contains(relativePath, "..") || strings.HasPrefix(relativePath, "/") {
		return "", os.ErrNotExist
	}
	if !strings.HasPrefix(relativePath, learningMediaDir+"/") {
		return "", os.ErrNotExist
	}
	absolute := filepath.Join(store.root, filepath.FromSlash(relativePath))
	root := store.root
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	absFile, err := filepath.Abs(absolute)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(absFile, absRoot+string(os.PathSeparator)) && absFile != absRoot {
		return "", os.ErrNotExist
	}
	return absFile, nil
}

func sanitizeFileName(name, extension string) string {
	base := filepath.Base(strings.TrimSpace(name))
	base = strings.ReplaceAll(base, " ", "_")
	re := regexp.MustCompile(`[^A-Za-z0-9._-]`)
	base = re.ReplaceAllString(base, "")
	if base == "" || base == "." || base == ".." {
		base = "video" + extension
	}
	if !strings.HasSuffix(strings.ToLower(base), strings.ToLower(extension)) {
		base += extension
	}
	if len(base) > 120 {
		base = base[len(base)-120:]
	}
	return base
}

func contentTypeForExt(ext string) string {
	switch strings.ToLower(ext) {
	case ".mp4":
		return "video/mp4"
	case ".webm":
		return "video/webm"
	case ".mkv":
		return "video/x-matroska"
	case ".mov":
		return "video/quicktime"
	default:
		return "application/octet-stream"
	}
}
