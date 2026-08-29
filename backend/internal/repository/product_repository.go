package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"kopicok/backend/internal/models"
)

var ErrProductNotFound = errors.New("product not found")

type ProductRepository interface {
	List(ctx context.Context) ([]models.Product, error)
	FindByID(ctx context.Context, id int64) (models.Product, error)
	Create(ctx context.Context, input models.ProductInput) (models.Product, error)
	Update(ctx context.Context, id int64, input models.ProductInput) (models.Product, error)
	UpdateStatus(ctx context.Context, id int64, status models.ProductAvailability) (models.Product, error)
	Delete(ctx context.Context, id int64) error
}

type PostgresProductRepository struct {
	db *sql.DB
}

func NewPostgresProductRepository(db *sql.DB) *PostgresProductRepository {
	return &PostgresProductRepository{db: db}
}

func (r *PostgresProductRepository) List(ctx context.Context) ([]models.Product, error) {
	const query = `
		SELECT id, category_id, name, price, stock, availability_status, image_url, created_at, updated_at
		FROM products
		ORDER BY LOWER(name), id
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	products := make([]models.Product, 0)
	for rows.Next() {
		product, err := scanProduct(rows)
		if err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, product)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate products: %w", err)
	}

	return products, nil
}

func (r *PostgresProductRepository) FindByID(ctx context.Context, id int64) (models.Product, error) {
	const query = `
		SELECT id, category_id, name, price, stock, availability_status, image_url, created_at, updated_at
		FROM products
		WHERE id = $1
	`
	product, err := scanProduct(r.db.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return models.Product{}, ErrProductNotFound
	}
	if err != nil {
		return models.Product{}, fmt.Errorf("find product: %w", err)
	}

	return product, nil
}

func (r *PostgresProductRepository) Create(ctx context.Context, input models.ProductInput) (models.Product, error) {
	const query = `
		INSERT INTO products (category_id, name, price, stock, availability_status, image_url)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, category_id, name, price, stock, availability_status, image_url, created_at, updated_at
	`
	product, err := scanProduct(r.db.QueryRowContext(
		ctx,
		query,
		input.CategoryID,
		input.Name,
		input.Price,
		input.Stock,
		input.AvailabilityStatus,
		input.ImageURL,
	))
	if isForeignKeyViolation(err, "products_category_id_fkey") {
		return models.Product{}, ErrCategoryNotFound
	}
	if err != nil {
		return models.Product{}, fmt.Errorf("create product: %w", err)
	}

	return product, nil
}

func (r *PostgresProductRepository) Update(ctx context.Context, id int64, input models.ProductInput) (models.Product, error) {
	const query = `
		UPDATE products
		SET category_id = $2,
			name = $3,
			price = $4,
			stock = $5,
			availability_status = $6,
			image_url = $7,
			updated_at = NOW()
		WHERE id = $1
		RETURNING id, category_id, name, price, stock, availability_status, image_url, created_at, updated_at
	`
	product, err := scanProduct(r.db.QueryRowContext(
		ctx,
		query,
		id,
		input.CategoryID,
		input.Name,
		input.Price,
		input.Stock,
		input.AvailabilityStatus,
		input.ImageURL,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return models.Product{}, ErrProductNotFound
	}
	if isForeignKeyViolation(err, "products_category_id_fkey") {
		return models.Product{}, ErrCategoryNotFound
	}
	if err != nil {
		return models.Product{}, fmt.Errorf("update product: %w", err)
	}

	return product, nil
}

func (r *PostgresProductRepository) UpdateStatus(
	ctx context.Context,
	id int64,
	status models.ProductAvailability,
) (models.Product, error) {
	const query = `
		UPDATE products
		SET availability_status = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING id, category_id, name, price, stock, availability_status, image_url, created_at, updated_at
	`
	product, err := scanProduct(r.db.QueryRowContext(ctx, query, id, status))
	if errors.Is(err, sql.ErrNoRows) {
		return models.Product{}, ErrProductNotFound
	}
	if err != nil {
		return models.Product{}, fmt.Errorf("update product status: %w", err)
	}

	return product, nil
}

func (r *PostgresProductRepository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM products WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read deleted product count: %w", err)
	}
	if rowsAffected == 0 {
		return ErrProductNotFound
	}

	return nil
}

func scanProduct(row rowScanner) (models.Product, error) {
	var product models.Product
	err := row.Scan(
		&product.ID,
		&product.CategoryID,
		&product.Name,
		&product.Price,
		&product.Stock,
		&product.AvailabilityStatus,
		&product.ImageURL,
		&product.CreatedAt,
		&product.UpdatedAt,
	)
	return product, err
}
