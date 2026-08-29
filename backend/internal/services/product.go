package services

import (
	"context"
	"path"
	"strings"

	"kopicok/backend/internal/models"
	"kopicok/backend/internal/repository"
)

type ProductService struct {
	products repository.ProductRepository
}

func NewProductService(products repository.ProductRepository) *ProductService {
	return &ProductService{products: products}
}

func (s *ProductService) List(ctx context.Context) ([]models.Product, error) {
	return s.products.List(ctx)
}

func (s *ProductService) FindByID(ctx context.Context, id int64) (models.Product, error) {
	return s.products.FindByID(ctx, id)
}

func (s *ProductService) Create(ctx context.Context, input models.ProductInput) (models.Product, error) {
	normalized, err := validateProductInput(input)
	if err != nil {
		return models.Product{}, err
	}

	return s.products.Create(ctx, normalized)
}

func (s *ProductService) Update(ctx context.Context, id int64, input models.ProductInput) (models.Product, error) {
	normalized, err := validateProductInput(input)
	if err != nil {
		return models.Product{}, err
	}

	return s.products.Update(ctx, id, normalized)
}

func (s *ProductService) UpdateStatus(
	ctx context.Context,
	id int64,
	status models.ProductAvailability,
) (models.Product, error) {
	if !isValidProductAvailability(status) {
		return models.Product{}, &ValidationError{Message: "availability_status harus available atau sold_out"}
	}
	if status == models.ProductAvailabilityAvailable {
		product, err := s.products.FindByID(ctx, id)
		if err != nil {
			return models.Product{}, err
		}
		if product.Stock == 0 {
			return models.Product{}, &ValidationError{Message: "produk tanpa stok tidak dapat diubah menjadi available"}
		}
	}

	return s.products.UpdateStatus(ctx, id, status)
}

func (s *ProductService) Delete(ctx context.Context, id int64) error {
	return s.products.Delete(ctx, id)
}

func validateProductInput(input models.ProductInput) (models.ProductInput, error) {
	input.Name = strings.TrimSpace(input.Name)
	if input.CategoryID <= 0 {
		return models.ProductInput{}, &ValidationError{Message: "category_id wajib berupa ID positif"}
	}
	if input.Name == "" {
		return models.ProductInput{}, &ValidationError{Message: "nama produk wajib diisi"}
	}
	if len([]rune(input.Name)) > 100 {
		return models.ProductInput{}, &ValidationError{Message: "nama produk maksimal 100 karakter"}
	}
	if input.Price <= 0 {
		return models.ProductInput{}, &ValidationError{Message: "price harus lebih besar dari 0 Rupiah"}
	}
	if input.Stock < 0 {
		return models.ProductInput{}, &ValidationError{Message: "stock tidak boleh negatif"}
	}
	if input.AvailabilityStatus != "" && !isValidProductAvailability(input.AvailabilityStatus) {
		return models.ProductInput{}, &ValidationError{Message: "availability_status harus available atau sold_out"}
	}
	if input.ImageURL != nil {
		imageURL := strings.TrimSpace(*input.ImageURL)
		imageName := strings.TrimPrefix(imageURL, "/uploads/")
		if !strings.HasPrefix(imageURL, "/uploads/") || imageName == "" || path.Base(imageName) != imageName {
			return models.ProductInput{}, &ValidationError{Message: "path gambar produk tidak valid"}
		}
		input.ImageURL = &imageURL
	}
	if input.Stock == 0 {
		input.AvailabilityStatus = models.ProductAvailabilitySoldOut
	} else if input.AvailabilityStatus == "" {
		input.AvailabilityStatus = models.ProductAvailabilityAvailable
	}

	return input, nil
}

func isValidProductAvailability(status models.ProductAvailability) bool {
	return status == models.ProductAvailabilityAvailable || status == models.ProductAvailabilitySoldOut
}
