package localmedia

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

const (
	MaxFiles       = 5
	MaxFileBytes   = int64(10 << 20)
	MaxRequestBytes = int64(52 << 20)
)

var allowedImages = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// Store keeps pilot evidence on the API host without exposing filesystem paths.
type Store struct {
	root string
}

func New(root string) (*Store, error) {
	root = strings.TrimSpace(root)
	if root == "" {
		return nil, errors.New("upload directory must not be empty")
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve upload directory: %w", err)
	}
	if err := os.MkdirAll(absolute, 0o750); err != nil {
		return nil, fmt.Errorf("create upload directory: %w", err)
	}
	return &Store{root: absolute}, nil
}

// SaveImages validates and atomically stores one to five employee photographs.
// The returned cleanup function removes the files if the database transaction fails.
func (store *Store) SaveImages(headers []*multipart.FileHeader) ([]fixture.PracticeEvidence, func(), error) {
	if len(headers) < 1 || len(headers) > MaxFiles {
		return nil, func() {}, fmt.Errorf("приложите от 1 до %d фотографий", MaxFiles)
	}
	evidence := make([]fixture.PracticeEvidence, 0, len(headers))
	paths := make([]string, 0, len(headers))
	cleanup := func() {
		for _, path := range paths {
			_ = os.Remove(path)
		}
	}
	for _, header := range headers {
		item, path, err := store.saveImage(header)
		if err != nil {
			cleanup()
			return nil, func() {}, err
		}
		evidence = append(evidence, item)
		paths = append(paths, path)
	}
	return evidence, cleanup, nil
}

func (store *Store) saveImage(header *multipart.FileHeader) (fixture.PracticeEvidence, string, error) {
	source, err := header.Open()
	if err != nil {
		return fixture.PracticeEvidence{}, "", fmt.Errorf("не удалось открыть фотографию %q", header.Filename)
	}
	defer source.Close()

	buffer := make([]byte, 512)
	read, readErr := io.ReadFull(source, buffer)
	if readErr != nil && !errors.Is(readErr, io.ErrUnexpectedEOF) {
		return fixture.PracticeEvidence{}, "", fmt.Errorf("не удалось прочитать фотографию %q", header.Filename)
	}
	if read == 0 {
		return fixture.PracticeEvidence{}, "", fmt.Errorf("фотография %q пуста", header.Filename)
	}
	mimeType := http.DetectContentType(buffer[:read])
	extension, allowed := allowedImages[mimeType]
	if !allowed {
		return fixture.PracticeEvidence{}, "", fmt.Errorf("файл %q должен быть фотографией JPEG, PNG или WebP", header.Filename)
	}
	if _, err := source.Seek(0, io.SeekStart); err != nil {
		return fixture.PracticeEvidence{}, "", fmt.Errorf("не удалось обработать фотографию %q", header.Filename)
	}
	id, err := evidenceID()
	if err != nil {
		return fixture.PracticeEvidence{}, "", fmt.Errorf("создать идентификатор фотографии: %w", err)
	}
	temp, err := os.CreateTemp(store.root, ".upload-*")
	if err != nil {
		return fixture.PracticeEvidence{}, "", fmt.Errorf("создать временный файл: %w", err)
	}
	tempPath := temp.Name()
	removeTemp := true
	defer func() {
		_ = temp.Close()
		if removeTemp {
			_ = os.Remove(tempPath)
		}
	}()

	size, err := io.Copy(temp, io.LimitReader(source, MaxFileBytes+1))
	if err != nil {
		return fixture.PracticeEvidence{}, "", fmt.Errorf("сохранить фотографию %q: %w", header.Filename, err)
	}
	if size > MaxFileBytes {
		return fixture.PracticeEvidence{}, "", fmt.Errorf("файл %q превышает 10 МБ", header.Filename)
	}
	if err := temp.Sync(); err != nil {
		return fixture.PracticeEvidence{}, "", fmt.Errorf("синхронизировать фотографию %q: %w", header.Filename, err)
	}
	if err := temp.Close(); err != nil {
		return fixture.PracticeEvidence{}, "", fmt.Errorf("закрыть фотографию %q: %w", header.Filename, err)
	}
	finalPath := filepath.Join(store.root, id+extension)
	if err := os.Rename(tempPath, finalPath); err != nil {
		return fixture.PracticeEvidence{}, "", fmt.Errorf("завершить сохранение фотографии %q: %w", header.Filename, err)
	}
	removeTemp = false
	label := filepath.Base(strings.TrimSpace(header.Filename))
	if label == "." || label == "" {
		label = "photo" + extension
	}
	return fixture.PracticeEvidence{
		ID: id, Type: "image", Label: label, MimeType: mimeType,
		URL: "/api/v1/evidence/" + id, SizeBytes: size,
	}, finalPath, nil
}

// Open returns a stored image by opaque evidence ID.
func (store *Store) Open(id string) (*os.File, string, int64, error) {
	if !validEvidenceID(id) {
		return nil, "", 0, os.ErrNotExist
	}
	for mimeType, extension := range allowedImages {
		path := filepath.Join(store.root, id+extension)
		file, err := os.Open(path)
		if err == nil {
			info, statErr := file.Stat()
			if statErr != nil {
				_ = file.Close()
				return nil, "", 0, statErr
			}
			return file, mimeType, info.Size(), nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return nil, "", 0, err
		}
	}
	return nil, "", 0, os.ErrNotExist
}

func evidenceID() (string, error) {
	payload := make([]byte, 16)
	if _, err := rand.Read(payload); err != nil {
		return "", err
	}
	return "EV-" + hex.EncodeToString(payload), nil
}

func validEvidenceID(id string) bool {
	if len(id) != 35 || !strings.HasPrefix(id, "EV-") {
		return false
	}
	_, err := hex.DecodeString(id[3:])
	return err == nil
}
