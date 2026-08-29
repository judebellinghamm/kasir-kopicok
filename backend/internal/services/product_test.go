package services

import (
	"context"
	"testing"

	"kopicok/backend/internal/models"
)

func TestProductServiceValidation(t *testing.T) {
	t.Parallel()

	repository := &productRepositoryFake{}
	service := NewProductService(repository)
	validInput := models.ProductInput{
		CategoryID: 1,
		Name:       "  Es KopiCok  ",
		Price:      20000,
		Stock:      12,
	}

	product, err := service.Create(context.Background(), validInput)
	if err != nil {
		t.Fatalf("create valid product: %v", err)
	}
	if product.Name != "Es KopiCok" {
		t.Fatalf("expected trimmed product name, got %q", product.Name)
	}
	if product.AvailabilityStatus != models.ProductAvailabilityAvailable {
		t.Fatalf("expected default availability, got %q", product.AvailabilityStatus)
	}

	tests := []struct {
		name  string
		input models.ProductInput
	}{
		{name: "missing category", input: models.ProductInput{Name: "Latte", Price: 20000}},
		{name: "empty name", input: models.ProductInput{CategoryID: 1, Price: 20000}},
		{name: "zero price", input: models.ProductInput{CategoryID: 1, Name: "Latte", Price: 0}},
		{name: "negative price", input: models.ProductInput{CategoryID: 1, Name: "Latte", Price: -1}},
		{name: "negative stock", input: models.ProductInput{CategoryID: 1, Name: "Latte", Price: 20000, Stock: -1}},
		{name: "invalid status", input: models.ProductInput{CategoryID: 1, Name: "Latte", Price: 20000, AvailabilityStatus: "hidden"}},
		{name: "external image path", input: models.ProductInput{CategoryID: 1, Name: "Latte", Price: 20000, ImageURL: stringPointer("https://example.com/image.png")}},
		{name: "traversing image path", input: models.ProductInput{CategoryID: 1, Name: "Latte", Price: 20000, ImageURL: stringPointer("/uploads/../secret.png")}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := service.Create(context.Background(), test.input); err == nil {
				t.Fatalf("expected product input %+v to be rejected", test.input)
			}
		})
	}
}

func stringPointer(value string) *string {
	return &value
}

func TestProductServiceStatusValidation(t *testing.T) {
	t.Parallel()

	service := NewProductService(&productRepositoryFake{})
	if _, err := service.UpdateStatus(context.Background(), 1, models.ProductAvailabilitySoldOut); err != nil {
		t.Fatalf("update valid status: %v", err)
	}
	if _, err := service.UpdateStatus(context.Background(), 1, "hidden"); err == nil {
		t.Fatal("expected invalid status to be rejected")
	}
	if _, err := service.UpdateStatus(context.Background(), 1, models.ProductAvailabilityAvailable); err == nil {
		t.Fatal("expected zero-stock product to remain sold out")
	}
}

type productRepositoryFake struct {
	created models.ProductInput
}

func (r *productRepositoryFake) List(_ context.Context) ([]models.Product, error) {
	return []models.Product{}, nil
}

func (r *productRepositoryFake) FindByID(_ context.Context, id int64) (models.Product, error) {
	return models.Product{ID: id}, nil
}

func (r *productRepositoryFake) Create(_ context.Context, input models.ProductInput) (models.Product, error) {
	r.created = input
	return models.Product{
		ID:                 1,
		CategoryID:         input.CategoryID,
		Name:               input.Name,
		Price:              input.Price,
		Stock:              input.Stock,
		AvailabilityStatus: input.AvailabilityStatus,
	}, nil
}

func (r *productRepositoryFake) Update(_ context.Context, id int64, input models.ProductInput) (models.Product, error) {
	return models.Product{ID: id, Name: input.Name}, nil
}

func (r *productRepositoryFake) UpdateStatus(
	_ context.Context,
	id int64,
	status models.ProductAvailability,
) (models.Product, error) {
	return models.Product{ID: id, AvailabilityStatus: status}, nil
}

func (r *productRepositoryFake) Delete(_ context.Context, _ int64) error {
	return nil
}
