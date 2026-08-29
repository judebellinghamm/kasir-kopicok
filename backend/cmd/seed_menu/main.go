package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"

	"kopicok/backend/internal/config"
	"kopicok/backend/internal/models"
)

const menuSeedTimeout = 15 * time.Second

type productSeed struct {
	Name  string
	Price int64
	Stock int32
}

type categorySeed struct {
	Name     string
	Products []productSeed
}

var defaultMenuSeed = []categorySeed{
	{
		Name: "Kopi Hitam",
		Products: []productSeed{
			{Name: "Americano", Price: 15_000, Stock: 40},
			{Name: "Long Black", Price: 17_000, Stock: 35},
		},
	},
	{
		Name: "Kopi Susu",
		Products: []productSeed{
			{Name: "Es KopiCok", Price: 18_000, Stock: 50},
			{Name: "Cafe Latte", Price: 22_000, Stock: 40},
		},
	},
}

type seedResult struct {
	CategoriesCreated int
	CategoriesReused  int
	ProductsCreated   int
	ProductsUpdated   int
	ProductsSkipped   int
}

type productSeedAction uint8

const (
	productSeedCreated productSeedAction = iota
	productSeedUpdated
	productSeedSkipped
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("load .env: %w", err)
	}
	databaseURL, err := config.LoadDatabaseURL()
	if err != nil {
		return err
	}
	if err := validateMenuSeedTarget(databaseURL); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), menuSeedTimeout)
	defer cancel()
	db, err := config.OpenDatabase(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	forceUpdate := menuSeedForceUpdateEnabled()
	result, err := seedMenu(ctx, db, defaultMenuSeed, forceUpdate)
	if err != nil {
		return err
	}
	log.Printf(
		"menu seed complete: force_update=%t categories_created=%d categories_reused=%d products_created=%d products_updated=%d products_skipped=%d",
		forceUpdate,
		result.CategoriesCreated,
		result.CategoriesReused,
		result.ProductsCreated,
		result.ProductsUpdated,
		result.ProductsSkipped,
	)
	return nil
}

func menuSeedForceUpdateEnabled() bool {
	return os.Getenv("SEED_MENU_FORCE_UPDATE") == "1"
}

func validateMenuSeedTarget(databaseURL string) error {
	if os.Getenv("SEED_MENU_ALLOW_REMOTE") == "1" {
		return nil
	}
	databaseURI, err := url.Parse(databaseURL)
	if err != nil {
		return fmt.Errorf("parse DATABASE_URL: %w", err)
	}
	host := databaseURI.Hostname()
	if strings.EqualFold(host, "localhost") {
		return nil
	}
	address := net.ParseIP(host)
	if address != nil && address.IsLoopback() {
		return nil
	}
	return errors.New("refusing to seed dummy menu data into a non-local PostgreSQL host; set SEED_MENU_ALLOW_REMOTE=1 to confirm")
}

func seedMenu(
	ctx context.Context,
	db *sql.DB,
	categories []categorySeed,
	forceUpdate bool,
) (seedResult, error) {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return seedResult{}, fmt.Errorf("begin menu seed transaction: %w", err)
	}
	defer tx.Rollback()

	var result seedResult
	for _, category := range categories {
		categoryID, created, err := ensureCategory(ctx, tx, category.Name)
		if err != nil {
			return seedResult{}, err
		}
		if created {
			result.CategoriesCreated++
		} else {
			result.CategoriesReused++
		}

		for _, product := range category.Products {
			action, err := ensureProduct(ctx, tx, categoryID, product, forceUpdate)
			if err != nil {
				return seedResult{}, err
			}
			switch action {
			case productSeedCreated:
				result.ProductsCreated++
			case productSeedUpdated:
				result.ProductsUpdated++
			case productSeedSkipped:
				result.ProductsSkipped++
			default:
				return seedResult{}, fmt.Errorf("unknown seed action for product %q", product.Name)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return seedResult{}, fmt.Errorf("commit menu seed: %w", err)
	}
	return result, nil
}

func ensureCategory(ctx context.Context, tx *sql.Tx, name string) (int64, bool, error) {
	var categoryID int64
	err := tx.QueryRowContext(ctx, `
		SELECT id
		FROM categories
		WHERE LOWER(name) = LOWER($1)
		ORDER BY id
		LIMIT 1
		FOR UPDATE
	`, name).Scan(&categoryID)
	if err == nil {
		return categoryID, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, false, fmt.Errorf("find seed category %q: %w", name, err)
	}

	if err := tx.QueryRowContext(ctx, `
		INSERT INTO categories (name)
		VALUES ($1)
		RETURNING id
	`, name).Scan(&categoryID); err != nil {
		return 0, false, fmt.Errorf("insert seed category %q: %w", name, err)
	}
	return categoryID, true, nil
}

func ensureProduct(
	ctx context.Context,
	tx *sql.Tx,
	categoryID int64,
	product productSeed,
	forceUpdate bool,
) (productSeedAction, error) {
	var productID int64
	err := tx.QueryRowContext(ctx, `
		SELECT id
		FROM products
		WHERE LOWER(name) = LOWER($1)
			AND category_id = $2
		ORDER BY id
		LIMIT 1
		FOR UPDATE
	`, product.Name, categoryID).Scan(&productID)
	if errors.Is(err, sql.ErrNoRows) {
		_, insertErr := tx.ExecContext(ctx, `
			INSERT INTO products (category_id, name, price, stock, availability_status)
			VALUES ($1, $2, $3, $4, $5)
		`,
			categoryID,
			product.Name,
			product.Price,
			product.Stock,
			models.ProductAvailabilityAvailable,
		)
		if insertErr != nil {
			return productSeedCreated, fmt.Errorf("insert seed product %q: %w", product.Name, insertErr)
		}
		return productSeedCreated, nil
	}
	if err != nil {
		return productSeedSkipped, fmt.Errorf("find seed product %q: %w", product.Name, err)
	}
	if !forceUpdate {
		return productSeedSkipped, nil
	}

	result, err := tx.ExecContext(ctx, `
		UPDATE products
		SET category_id = $2,
			name = $3,
			price = $4,
			stock = $5,
			availability_status = $6,
			updated_at = NOW()
		WHERE id = $1
	`,
		productID,
		categoryID,
		product.Name,
		product.Price,
		product.Stock,
		models.ProductAvailabilityAvailable,
	)
	if err != nil {
		return productSeedUpdated, fmt.Errorf("update seed product %q: %w", product.Name, err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return productSeedUpdated, fmt.Errorf("read seed product %q update count: %w", product.Name, err)
	}
	if rowsAffected != 1 {
		return productSeedUpdated, fmt.Errorf("seed product %q update affected %d rows", product.Name, rowsAffected)
	}
	return productSeedUpdated, nil
}
