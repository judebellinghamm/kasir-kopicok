package handlers

import (
	"context"
	"errors"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"

	"kopicok/backend/internal/httpjson"
	"kopicok/backend/internal/models"
	"kopicok/backend/internal/uploads"
)

const (
	maxProductRequestBytes    = uploads.MaxImageSizeBytes + 1024*1024
	maxProductFormMemoryBytes = 512 * 1024
)

type ProductImageStore interface {
	Save(source io.Reader) (string, error)
	Delete(imageURL string) error
}

type ProductService interface {
	List(ctx context.Context) ([]models.Product, error)
	FindByID(ctx context.Context, id int64) (models.Product, error)
	Create(ctx context.Context, input models.ProductInput) (models.Product, error)
	Update(ctx context.Context, id int64, input models.ProductInput) (models.Product, error)
	UpdateStatus(ctx context.Context, id int64, status models.ProductAvailability) (models.Product, error)
	Delete(ctx context.Context, id int64) error
}

type ProductHandler struct {
	products ProductService
	images   ProductImageStore
}

func NewProductHandler(products ProductService, imageStores ...ProductImageStore) *ProductHandler {
	var imageStore ProductImageStore
	if len(imageStores) > 0 {
		imageStore = imageStores[0]
	}
	return &ProductHandler{products: products, images: imageStore}
}

func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	products, err := h.products.List(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}

	httpjson.Write(w, http.StatusOK, products)
}

func (h *ProductHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	product, err := h.products.FindByID(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	httpjson.Write(w, http.StatusOK, product)
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	defer cleanupMultipartForm(r)
	input, image, err := decodeProductRequest(w, r)
	if err != nil {
		writeProductRequestError(w, err)
		return
	}

	newImageURL, ok := h.saveImage(w, image)
	if !ok {
		return
	}
	if newImageURL != "" {
		input.ImageURL = &newImageURL
	}

	product, err := h.products.Create(r.Context(), input)
	if err != nil {
		h.deleteImage(newImageURL)
		writeDomainError(w, err)
		return
	}

	httpjson.Write(w, http.StatusCreated, product)
}

func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	defer cleanupMultipartForm(r)
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	existing, err := h.products.FindByID(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	input, image, err := decodeProductRequest(w, r)
	if err != nil {
		writeProductRequestError(w, err)
		return
	}
	input.ImageURL = existing.ImageURL

	newImageURL, ok := h.saveImage(w, image)
	if !ok {
		return
	}
	if newImageURL != "" {
		input.ImageURL = &newImageURL
	}

	product, err := h.products.Update(r.Context(), id, input)
	if err != nil {
		h.deleteImage(newImageURL)
		writeDomainError(w, err)
		return
	}
	if newImageURL != "" && existing.ImageURL != nil && *existing.ImageURL != newImageURL {
		h.deleteImage(*existing.ImageURL)
	}

	httpjson.Write(w, http.StatusOK, product)
}

func (h *ProductHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var input models.ProductStatusInput
	if err := decodeJSON(w, r, &input); err != nil {
		httpjson.WriteError(w, http.StatusBadRequest, "format status produk tidak valid")
		return
	}
	product, err := h.products.UpdateStatus(r.Context(), id, input.AvailabilityStatus)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	httpjson.Write(w, http.StatusOK, product)
}

func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	product, err := h.products.FindByID(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if err := h.products.Delete(r.Context(), id); err != nil {
		writeDomainError(w, err)
		return
	}
	if product.ImageURL != nil {
		h.deleteImage(*product.ImageURL)
	}

	w.WriteHeader(http.StatusNoContent)
}

type productRequestError struct {
	status  int
	message string
}

func (e *productRequestError) Error() string {
	return e.message
}

func decodeProductRequest(
	w http.ResponseWriter,
	r *http.Request,
) (models.ProductInput, *multipart.FileHeader, error) {
	contentType := strings.TrimSpace(r.Header.Get("Content-Type"))
	if contentType == "" || strings.HasPrefix(contentType, "application/json") {
		var input models.ProductInput
		if err := decodeJSON(w, r, &input); err != nil {
			return models.ProductInput{}, nil, &productRequestError{
				status: http.StatusBadRequest, message: "format produk tidak valid",
			}
		}
		return input, nil, nil
	}

	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil || mediaType != "multipart/form-data" {
		return models.ProductInput{}, nil, &productRequestError{
			status:  http.StatusUnsupportedMediaType,
			message: "Content-Type harus application/json atau multipart/form-data",
		}
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxProductRequestBytes)
	if err := r.ParseMultipartForm(maxProductFormMemoryBytes); err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			return models.ProductInput{}, nil, &productRequestError{
				status:  http.StatusRequestEntityTooLarge,
				message: "ukuran request produk melebihi 6 MB",
			}
		}
		return models.ProductInput{}, nil, &productRequestError{
			status: http.StatusBadRequest, message: "format multipart produk tidak valid",
		}
	}

	allowedFields := map[string]bool{
		"category_id": true, "name": true, "price": true, "stock": true, "availability_status": true,
	}
	for field, values := range r.MultipartForm.Value {
		if !allowedFields[field] || len(values) != 1 {
			return models.ProductInput{}, nil, &productRequestError{
				status: http.StatusBadRequest, message: "field multipart produk tidak valid",
			}
		}
	}
	for field := range r.MultipartForm.File {
		if field != "image" {
			return models.ProductInput{}, nil, &productRequestError{
				status: http.StatusBadRequest, message: "field file produk tidak valid",
			}
		}
	}

	categoryID, err := strconv.ParseInt(r.FormValue("category_id"), 10, 64)
	if err != nil {
		return models.ProductInput{}, nil, &productRequestError{status: http.StatusBadRequest, message: "category_id harus berupa angka"}
	}
	price, err := strconv.ParseInt(r.FormValue("price"), 10, 64)
	if err != nil {
		return models.ProductInput{}, nil, &productRequestError{status: http.StatusBadRequest, message: "price harus berupa Rupiah bulat"}
	}
	stock, err := strconv.ParseInt(r.FormValue("stock"), 10, 32)
	if err != nil {
		return models.ProductInput{}, nil, &productRequestError{status: http.StatusBadRequest, message: "stock harus berupa bilangan bulat"}
	}

	var image *multipart.FileHeader
	images := r.MultipartForm.File["image"]
	if len(images) > 1 {
		return models.ProductInput{}, nil, &productRequestError{status: http.StatusBadRequest, message: "hanya satu gambar produk yang diperbolehkan"}
	}
	if len(images) == 1 && images[0].Filename != "" {
		if images[0].Size > uploads.MaxImageSizeBytes {
			return models.ProductInput{}, nil, &productRequestError{status: http.StatusRequestEntityTooLarge, message: "gambar produk maksimal 5 MB"}
		}
		image = images[0]
	}

	return models.ProductInput{
		CategoryID:         categoryID,
		Name:               r.FormValue("name"),
		Price:              price,
		Stock:              int32(stock),
		AvailabilityStatus: models.ProductAvailability(r.FormValue("availability_status")),
	}, image, nil
}

func writeProductRequestError(w http.ResponseWriter, err error) {
	var requestError *productRequestError
	if errors.As(err, &requestError) {
		httpjson.WriteError(w, requestError.status, requestError.message)
		return
	}
	httpjson.WriteError(w, http.StatusBadRequest, "format produk tidak valid")
}

func cleanupMultipartForm(r *http.Request) {
	if r.MultipartForm != nil {
		_ = r.MultipartForm.RemoveAll()
	}
}

func (h *ProductHandler) saveImage(w http.ResponseWriter, header *multipart.FileHeader) (string, bool) {
	if header == nil {
		return "", true
	}
	if h.images == nil {
		log.Printf("product image save failed: image store is not configured")
		httpjson.WriteError(w, http.StatusInternalServerError, "penyimpanan gambar belum dikonfigurasi")
		return "", false
	}

	file, err := header.Open()
	if err != nil {
		log.Printf("product image open failed: %v", err)
		httpjson.WriteError(w, http.StatusBadRequest, "gambar produk tidak dapat dibaca")
		return "", false
	}
	defer file.Close()

	imageURL, err := h.images.Save(file)
	switch {
	case err == nil:
		return imageURL, true
	case errors.Is(err, uploads.ErrImageTooLarge):
		httpjson.WriteError(w, http.StatusRequestEntityTooLarge, "gambar produk maksimal 5 MB")
	case errors.Is(err, uploads.ErrUnsupportedImage):
		httpjson.WriteError(w, http.StatusBadRequest, "format gambar harus JPEG, PNG, atau WebP")
	default:
		log.Printf("product image save failed: %v", err)
		httpjson.WriteError(w, http.StatusInternalServerError, "gambar produk gagal disimpan")
	}
	return "", false
}

func (h *ProductHandler) deleteImage(imageURL string) {
	if imageURL == "" || h.images == nil {
		return
	}
	if err := h.images.Delete(imageURL); err != nil {
		log.Printf("product image cleanup failed image_url=%q: %v", imageURL, err)
	}
}
