package services

import (
	"context"
	"strings"

	"kopicok/backend/internal/models"
	"kopicok/backend/internal/repository"
)

type CategoryService struct {
	categories repository.CategoryRepository
}

func NewCategoryService(categories repository.CategoryRepository) *CategoryService {
	return &CategoryService{categories: categories}
}

func (s *CategoryService) List(ctx context.Context) ([]models.Category, error) {
	return s.categories.List(ctx)
}

func (s *CategoryService) FindByID(ctx context.Context, id int64) (models.Category, error) {
	return s.categories.FindByID(ctx, id)
}

func (s *CategoryService) Create(ctx context.Context, input models.CategoryInput) (models.Category, error) {
	normalized, err := validateCategoryInput(input)
	if err != nil {
		return models.Category{}, err
	}

	return s.categories.Create(ctx, normalized)
}

func (s *CategoryService) Update(ctx context.Context, id int64, input models.CategoryInput) (models.Category, error) {
	normalized, err := validateCategoryInput(input)
	if err != nil {
		return models.Category{}, err
	}

	return s.categories.Update(ctx, id, normalized)
}

func (s *CategoryService) Delete(ctx context.Context, id int64) error {
	return s.categories.Delete(ctx, id)
}

func validateCategoryInput(input models.CategoryInput) (models.CategoryInput, error) {
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		return models.CategoryInput{}, &ValidationError{Message: "nama kategori wajib diisi"}
	}
	if len([]rune(input.Name)) > 50 {
		return models.CategoryInput{}, &ValidationError{Message: "nama kategori maksimal 50 karakter"}
	}

	return input, nil
}
