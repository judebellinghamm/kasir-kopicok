package uploads

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalImageStoreSaveAndDelete(t *testing.T) {
	store, err := NewLocalImageStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewLocalImageStore() error = %v", err)
	}

	imageURL, err := store.Save(bytes.NewReader(validPNG()))
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if !strings.HasPrefix(imageURL, "/uploads/") || filepath.Ext(imageURL) != ".png" {
		t.Fatalf("Save() URL = %q; want generated PNG URL", imageURL)
	}

	target := filepath.Join(store.Root(), filepath.Base(imageURL))
	if _, err := os.Stat(target); err != nil {
		t.Fatalf("saved file not found: %v", err)
	}
	if err := store.Delete(imageURL); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, err := os.Stat(target); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("deleted file still exists; stat error = %v", err)
	}
}

func TestLocalImageStoreRejectsUnsafeInput(t *testing.T) {
	store, err := NewLocalImageStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewLocalImageStore() error = %v", err)
	}

	if _, err := store.Save(strings.NewReader("not an image")); !errors.Is(err, ErrUnsupportedImage) {
		t.Fatalf("Save(text) error = %v; want ErrUnsupportedImage", err)
	}
	tooLarge := bytes.NewReader(make([]byte, MaxImageSizeBytes+1))
	if _, err := store.Save(tooLarge); !errors.Is(err, ErrImageTooLarge) {
		t.Fatalf("Save(too large) error = %v; want ErrImageTooLarge", err)
	}
	for _, imageURL := range []string{
		"/uploads/../secret.png",
		"/uploads/nested/file.png",
		"https://example.com/image.png",
	} {
		if err := store.Delete(imageURL); !errors.Is(err, ErrInvalidImagePath) {
			t.Errorf("Delete(%q) error = %v; want ErrInvalidImagePath", imageURL, err)
		}
	}
}

func validPNG() []byte {
	return []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	}
}
