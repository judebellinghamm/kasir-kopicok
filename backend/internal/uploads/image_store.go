package uploads

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const MaxImageSizeBytes int64 = 5 * 1024 * 1024

var (
	ErrImageTooLarge    = errors.New("image exceeds size limit")
	ErrUnsupportedImage = errors.New("unsupported image type")
	ErrInvalidImagePath = errors.New("invalid image path")
)

type LocalImageStore struct {
	root string
}

func NewLocalImageStore(root string) (*LocalImageStore, error) {
	root = strings.TrimSpace(root)
	if root == "" {
		return nil, errors.New("upload directory is required")
	}
	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve upload directory: %w", err)
	}
	if err := os.MkdirAll(absoluteRoot, 0o755); err != nil {
		return nil, fmt.Errorf("create upload directory: %w", err)
	}

	return &LocalImageStore{root: absoluteRoot}, nil
}

func (s *LocalImageStore) Root() string {
	return s.root
}

func (s *LocalImageStore) Save(source io.Reader) (string, error) {
	contents, err := io.ReadAll(io.LimitReader(source, MaxImageSizeBytes+1))
	if err != nil {
		return "", fmt.Errorf("read image: %w", err)
	}
	if int64(len(contents)) > MaxImageSizeBytes {
		return "", ErrImageTooLarge
	}
	if len(contents) == 0 {
		return "", ErrUnsupportedImage
	}

	extension, ok := imageExtension(http.DetectContentType(contents))
	if !ok {
		return "", ErrUnsupportedImage
	}

	for attempt := 0; attempt < 3; attempt++ {
		name, err := randomFileName(extension)
		if err != nil {
			return "", err
		}
		target := filepath.Join(s.root, name)
		file, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("create image file: %w", err)
		}

		_, writeErr := file.Write(contents)
		closeErr := file.Close()
		if writeErr != nil || closeErr != nil {
			_ = os.Remove(target)
			if writeErr != nil {
				return "", fmt.Errorf("write image file: %w", writeErr)
			}
			return "", fmt.Errorf("close image file: %w", closeErr)
		}

		return "/uploads/" + name, nil
	}

	return "", errors.New("generate unique image name")
}

func (s *LocalImageStore) Delete(imageURL string) error {
	if strings.TrimSpace(imageURL) == "" {
		return nil
	}
	if !strings.HasPrefix(imageURL, "/uploads/") {
		return ErrInvalidImagePath
	}

	name := path.Base(imageURL)
	if name == "." || name == "/" || name != strings.TrimPrefix(imageURL, "/uploads/") {
		return ErrInvalidImagePath
	}
	target := filepath.Join(s.root, name)
	if filepath.Dir(target) != s.root {
		return ErrInvalidImagePath
	}
	if err := os.Remove(target); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("delete image file: %w", err)
	}

	return nil
}

func imageExtension(contentType string) (string, bool) {
	switch contentType {
	case "image/jpeg":
		return ".jpg", true
	case "image/png":
		return ".png", true
	case "image/webp":
		return ".webp", true
	default:
		return "", false
	}
}

func randomFileName(extension string) (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("generate image name: %w", err)
	}
	return hex.EncodeToString(bytes) + extension, nil
}
