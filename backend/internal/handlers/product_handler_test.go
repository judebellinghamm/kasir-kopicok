package handlers

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"kopicok/backend/internal/models"
	"kopicok/backend/internal/uploads"
)

func TestProductHandlerCreatesMultipartProductWithImage(t *testing.T) {
	service := &recordingProductService{}
	store := &recordingImageStore{saveURL: "/uploads/generated.png"}
	handler := NewProductHandler(service, store)
	request := multipartProductRequest(t, http.MethodPost, "/api/v1/products", true)
	response := httptest.NewRecorder()

	handler.Create(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("Create() status = %d; want %d: %s", response.Code, http.StatusCreated, response.Body.String())
	}
	if service.created.ImageURL == nil || *service.created.ImageURL != store.saveURL {
		t.Fatalf("Create() image URL = %v; want %q", service.created.ImageURL, store.saveURL)
	}
	if store.savedBytes == 0 {
		t.Fatal("Create() did not send image bytes to image store")
	}
}

func TestProductHandlerUpdateImageLifecycle(t *testing.T) {
	oldImageURL := "/uploads/old.png"
	service := &recordingProductService{existing: models.Product{ID: 7, ImageURL: &oldImageURL}}
	store := &recordingImageStore{saveURL: "/uploads/new.png"}
	handler := NewProductHandler(service, store)

	request := multipartProductRequest(t, http.MethodPut, "/api/v1/products/7", true)
	request.SetPathValue("id", "7")
	response := httptest.NewRecorder()
	handler.Update(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("Update() status = %d; want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if service.updated.ImageURL == nil || *service.updated.ImageURL != store.saveURL {
		t.Fatalf("Update() image URL = %v; want %q", service.updated.ImageURL, store.saveURL)
	}
	if len(store.deleted) != 1 || store.deleted[0] != oldImageURL {
		t.Fatalf("Update() deleted = %v; want old image", store.deleted)
	}
}

func TestProductHandlerPreservesImageWithoutReplacement(t *testing.T) {
	oldImageURL := "/uploads/old.png"
	service := &recordingProductService{existing: models.Product{ID: 7, ImageURL: &oldImageURL}}
	store := &recordingImageStore{saveURL: "/uploads/new.png"}
	handler := NewProductHandler(service, store)

	request := multipartProductRequest(t, http.MethodPut, "/api/v1/products/7", false)
	request.SetPathValue("id", "7")
	response := httptest.NewRecorder()
	handler.Update(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("Update() status = %d; want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if service.updated.ImageURL == nil || *service.updated.ImageURL != oldImageURL {
		t.Fatalf("Update() image URL = %v; want preserved image", service.updated.ImageURL)
	}
	if store.savedBytes != 0 || len(store.deleted) != 0 {
		t.Fatalf("Update() unexpectedly changed stored files: saved=%d deleted=%v", store.savedBytes, store.deleted)
	}
}

func TestProductHandlerRejectsUnsupportedImage(t *testing.T) {
	service := &recordingProductService{}
	store := &recordingImageStore{saveErr: uploads.ErrUnsupportedImage}
	handler := NewProductHandler(service, store)
	request := multipartProductRequest(t, http.MethodPost, "/api/v1/products", true)
	response := httptest.NewRecorder()

	handler.Create(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("Create() status = %d; want %d", response.Code, http.StatusBadRequest)
	}
	assertStructuredError(t, response)
}

func TestProductHandlerCleansNewImageWhenCreateFails(t *testing.T) {
	service := &recordingProductService{createErr: errors.New("database unavailable")}
	store := &recordingImageStore{saveURL: "/uploads/generated.png"}
	handler := NewProductHandler(service, store)
	request := multipartProductRequest(t, http.MethodPost, "/api/v1/products", true)
	response := httptest.NewRecorder()

	handler.Create(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("Create() status = %d; want %d", response.Code, http.StatusInternalServerError)
	}
	if len(store.deleted) != 1 || store.deleted[0] != store.saveURL {
		t.Fatalf("Create() cleanup = %v; want new image", store.deleted)
	}
}

func TestProductHandlerRejectsOutOfRangeID(t *testing.T) {
	handler := NewProductHandler(&recordingProductService{})
	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/products/999999999999", nil)
	request.SetPathValue("id", "999999999999")
	response := httptest.NewRecorder()

	handler.Get(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("Get() status = %d; want %d: %s", response.Code, http.StatusBadRequest, response.Body.String())
	}
	assertStructuredError(t, response)
}

func multipartProductRequest(t *testing.T, method, target string, includeImage bool) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for field, value := range map[string]string{
		"category_id":         "2",
		"name":                "Es KopiCok",
		"price":               "25000",
		"stock":               "12",
		"availability_status": "available",
	} {
		if err := writer.WriteField(field, value); err != nil {
			t.Fatalf("write field %s: %v", field, err)
		}
	}
	if includeImage {
		file, err := writer.CreateFormFile("image", "menu.png")
		if err != nil {
			t.Fatalf("create image field: %v", err)
		}
		if _, err := file.Write([]byte("image bytes")); err != nil {
			t.Fatalf("write image field: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	request := httptest.NewRequest(method, target, &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return request
}

type recordingImageStore struct {
	saveURL    string
	saveErr    error
	savedBytes int
	deleted    []string
}

func (s *recordingImageStore) Save(source io.Reader) (string, error) {
	contents, _ := io.ReadAll(source)
	s.savedBytes += len(contents)
	return s.saveURL, s.saveErr
}

func (s *recordingImageStore) Delete(imageURL string) error {
	s.deleted = append(s.deleted, imageURL)
	return nil
}

type recordingProductService struct {
	existing  models.Product
	created   models.ProductInput
	updated   models.ProductInput
	createErr error
}

func (s *recordingProductService) List(context.Context) ([]models.Product, error) {
	return nil, nil
}

func (s *recordingProductService) FindByID(context.Context, int64) (models.Product, error) {
	return s.existing, nil
}

func (s *recordingProductService) Create(_ context.Context, input models.ProductInput) (models.Product, error) {
	s.created = input
	return models.Product{ID: 1, ImageURL: input.ImageURL}, s.createErr
}

func (s *recordingProductService) Update(_ context.Context, id int64, input models.ProductInput) (models.Product, error) {
	s.updated = input
	return models.Product{ID: id, ImageURL: input.ImageURL}, nil
}

func (s *recordingProductService) UpdateStatus(context.Context, int64, models.ProductAvailability) (models.Product, error) {
	return models.Product{}, nil
}

func (s *recordingProductService) Delete(context.Context, int64) error {
	return nil
}
