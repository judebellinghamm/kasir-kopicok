package handlers

import (
	"context"
	"net/http"

	"kopicok/backend/internal/httpjson"
	"kopicok/backend/internal/models"
)

type CategoryService interface {
	List(ctx context.Context) ([]models.Category, error)
	FindByID(ctx context.Context, id int64) (models.Category, error)
	Create(ctx context.Context, input models.CategoryInput) (models.Category, error)
	Update(ctx context.Context, id int64, input models.CategoryInput) (models.Category, error)
	Delete(ctx context.Context, id int64) error
}

type CategoryHandler struct {
	categories CategoryService
}

func NewCategoryHandler(categories CategoryService) *CategoryHandler {
	return &CategoryHandler{categories: categories}
}

func (h *CategoryHandler) List(w http.ResponseWriter, r *http.Request) {
	categories, err := h.categories.List(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}

	httpjson.Write(w, http.StatusOK, categories)
}

func (h *CategoryHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	category, err := h.categories.FindByID(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	httpjson.Write(w, http.StatusOK, category)
}

func (h *CategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input models.CategoryInput
	if err := decodeJSON(w, r, &input); err != nil {
		httpjson.WriteError(w, http.StatusBadRequest, "format kategori tidak valid")
		return
	}
	category, err := h.categories.Create(r.Context(), input)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	httpjson.Write(w, http.StatusCreated, category)
}

func (h *CategoryHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var input models.CategoryInput
	if err := decodeJSON(w, r, &input); err != nil {
		httpjson.WriteError(w, http.StatusBadRequest, "format kategori tidak valid")
		return
	}
	category, err := h.categories.Update(r.Context(), id, input)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	httpjson.Write(w, http.StatusOK, category)
}

func (h *CategoryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.categories.Delete(r.Context(), id); err != nil {
		writeDomainError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
