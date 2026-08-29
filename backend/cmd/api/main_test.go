package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFirstEnvironmentFileUsesFirstExistingFile(t *testing.T) {
	const variableName = "KOPICOK_TEST_DOTENV_LOADING"
	previousValue, previouslySet := os.LookupEnv(variableName)
	if err := os.Unsetenv(variableName); err != nil {
		t.Fatalf("unset test environment variable: %v", err)
	}
	t.Cleanup(func() {
		if previouslySet {
			_ = os.Setenv(variableName, previousValue)
			return
		}
		_ = os.Unsetenv(variableName)
	})

	temporaryDirectory := t.TempDir()
	environmentFile := filepath.Join(temporaryDirectory, ".env")
	if err := os.WriteFile(environmentFile, []byte(variableName+"=loaded\n"), 0o600); err != nil {
		t.Fatalf("write test .env: %v", err)
	}

	loadedPath, err := loadFirstEnvironmentFile(
		filepath.Join(temporaryDirectory, "missing.env"),
		environmentFile,
	)
	if err != nil {
		t.Fatalf("loadFirstEnvironmentFile() error = %v", err)
	}
	if loadedPath != environmentFile {
		t.Fatalf("loaded environment path = %q; want %q", loadedPath, environmentFile)
	}
	if got := os.Getenv(variableName); got != "loaded" {
		t.Fatalf("loaded environment value = %q; want loaded", got)
	}
}

func TestApplicationHandlerServesUploadsWithoutDirectoryListing(t *testing.T) {
	uploadDirectory := t.TempDir()
	if err := os.WriteFile(filepath.Join(uploadDirectory, "menu.png"), []byte("image"), 0o600); err != nil {
		t.Fatalf("write upload fixture: %v", err)
	}
	api := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})
	handler := newApplicationHandler(api, uploadDirectory)

	imageRequest := httptest.NewRequest(http.MethodGet, "/uploads/menu.png", nil)
	imageResponse := httptest.NewRecorder()
	handler.ServeHTTP(imageResponse, imageRequest)
	if imageResponse.Code != http.StatusOK {
		t.Fatalf("upload status = %d; want %d", imageResponse.Code, http.StatusOK)
	}
	if imageResponse.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("upload response is missing nosniff header")
	}

	rootRequest := httptest.NewRequest(http.MethodGet, "/uploads/", nil)
	rootResponse := httptest.NewRecorder()
	handler.ServeHTTP(rootResponse, rootRequest)
	if rootResponse.Code != http.StatusNotFound {
		t.Fatalf("upload directory status = %d; want %d", rootResponse.Code, http.StatusNotFound)
	}

	apiRequest := httptest.NewRequest(http.MethodGet, "/api/v1/test", nil)
	apiResponse := httptest.NewRecorder()
	handler.ServeHTTP(apiResponse, apiRequest)
	if apiResponse.Code != http.StatusTeapot {
		t.Fatalf("API fallback status = %d; want %d", apiResponse.Code, http.StatusTeapot)
	}
}

func TestLoadFirstEnvironmentFileAllowsNoFile(t *testing.T) {
	loadedPath, err := loadFirstEnvironmentFile(filepath.Join(t.TempDir(), "missing.env"))
	if err != nil {
		t.Fatalf("loadFirstEnvironmentFile() error = %v", err)
	}
	if loadedPath != "" {
		t.Fatalf("loaded environment path = %q; want empty", loadedPath)
	}
}
