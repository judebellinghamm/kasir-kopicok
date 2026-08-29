package services

import (
	"context"
	"testing"

	"kopicok/backend/internal/models"
)

func TestCategoryServiceValidation(t *testing.T) {
	t.Parallel()

	repository := &categoryRepositoryFake{}
	service := NewCategoryService(repository)

	category, err := service.Create(context.Background(), models.CategoryInput{Name: "  Coffee  "})
	if err != nil {
		t.Fatalf("create valid category: %v", err)
	}
	if category.Name != "Coffee" || repository.created.Name != "Coffee" {
		t.Fatalf("expected trimmed category name, got %+v", category)
	}

	for _, input := range []models.CategoryInput{
		{Name: "   "},
		{Name: "123456789012345678901234567890123456789012345678901"},
	} {
		if _, err := service.Create(context.Background(), input); err == nil {
			t.Fatalf("expected category input %+v to be rejected", input)
		}
	}
}

type categoryRepositoryFake struct {
	created models.CategoryInput
}

func (r *categoryRepositoryFake) List(_ context.Context) ([]models.Category, error) {
	return []models.Category{}, nil
}

func (r *categoryRepositoryFake) FindByID(_ context.Context, id int64) (models.Category, error) {
	return models.Category{ID: id}, nil
}

func (r *categoryRepositoryFake) Create(_ context.Context, input models.CategoryInput) (models.Category, error) {
	r.created = input
	return models.Category{ID: 1, Name: input.Name}, nil
}

func (r *categoryRepositoryFake) Update(_ context.Context, id int64, input models.CategoryInput) (models.Category, error) {
	return models.Category{ID: id, Name: input.Name}, nil
}

func (r *categoryRepositoryFake) Delete(_ context.Context, _ int64) error {
	return nil
}
