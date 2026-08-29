package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/joho/godotenv"

	"kopicok/backend/internal/config"
)

func TestDefaultMenuSeedHasTwoCategoriesAndFourValidProducts(t *testing.T) {
	if len(defaultMenuSeed) < 2 {
		t.Fatalf("category count = %d, want at least 2", len(defaultMenuSeed))
	}

	categoryNames := make(map[string]struct{}, len(defaultMenuSeed))
	productNames := make(map[string]struct{})
	productCount := 0
	for _, category := range defaultMenuSeed {
		categoryKey := strings.ToLower(category.Name)
		if _, duplicate := categoryNames[categoryKey]; duplicate {
			t.Fatalf("duplicate category seed %q", category.Name)
		}
		categoryNames[categoryKey] = struct{}{}

		for _, product := range category.Products {
			productCount++
			productKey := strings.ToLower(product.Name)
			if _, duplicate := productNames[productKey]; duplicate {
				t.Fatalf("duplicate product seed %q", product.Name)
			}
			productNames[productKey] = struct{}{}
			if product.Price <= 0 {
				t.Fatalf("product %q price = %d, want positive Rupiah", product.Name, product.Price)
			}
			if product.Stock <= 0 {
				t.Fatalf("product %q stock = %d, want positive stock", product.Name, product.Stock)
			}
		}
	}
	if productCount < 4 {
		t.Fatalf("product count = %d, want at least 4", productCount)
	}
}

func TestValidateMenuSeedTarget(t *testing.T) {
	t.Run("allows local database", func(t *testing.T) {
		t.Setenv("SEED_MENU_ALLOW_REMOTE", "")
		if err := validateMenuSeedTarget("postgres://postgres:secret@localhost:5432/kopicok_db"); err != nil {
			t.Fatalf("validateMenuSeedTarget() error = %v", err)
		}
	})

	t.Run("refuses remote database by default", func(t *testing.T) {
		t.Setenv("SEED_MENU_ALLOW_REMOTE", "")
		err := validateMenuSeedTarget("postgres://postgres:secret@db.example.com:5432/kopicok_db")
		if err == nil || !strings.Contains(err.Error(), "non-local PostgreSQL host") {
			t.Fatalf("expected remote database refusal, got %v", err)
		}
	})

	t.Run("allows explicitly confirmed remote database", func(t *testing.T) {
		t.Setenv("SEED_MENU_ALLOW_REMOTE", "1")
		if err := validateMenuSeedTarget("postgres://postgres:secret@db.example.com:5432/kopicok_db"); err != nil {
			t.Fatalf("validateMenuSeedTarget() error = %v", err)
		}
	})
}

func TestMenuSeedForceUpdateEnabled(t *testing.T) {
	t.Run("disabled by default", func(t *testing.T) {
		t.Setenv("SEED_MENU_FORCE_UPDATE", "")
		if menuSeedForceUpdateEnabled() {
			t.Fatal("force update enabled without explicit opt-in")
		}
	})

	t.Run("enabled only by explicit opt-in", func(t *testing.T) {
		t.Setenv("SEED_MENU_FORCE_UPDATE", "1")
		if !menuSeedForceUpdateEnabled() {
			t.Fatal("force update disabled for SEED_MENU_FORCE_UPDATE=1")
		}
	})
}

func TestEnsureProductScopesSameNameToCategory(t *testing.T) {
	if os.Getenv("KOPICOK_RUN_DB_TESTS") != "1" {
		t.Skip("set KOPICOK_RUN_DB_TESTS=1 to run the PostgreSQL integration test")
	}
	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatalf("load backend .env: %v", err)
	}

	databaseURL, err := config.LoadDatabaseURL()
	if err != nil {
		t.Fatalf("load database URL: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	db, err := config.OpenDatabase(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}
	defer db.Close()

	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		t.Fatalf("begin integration transaction: %v", err)
	}
	defer tx.Rollback()

	suffix := time.Now().UTC().UnixNano()
	categoryIDs := make([]int64, 2)
	for index := range categoryIDs {
		categoryName := fmt.Sprintf("Seed scope %d %d", index+1, suffix)
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO categories (name)
			VALUES ($1)
			RETURNING id
		`, categoryName).Scan(&categoryIDs[index]); err != nil {
			t.Fatalf("insert category %d: %v", index+1, err)
		}
	}

	product := productSeed{
		Name:  fmt.Sprintf("Shared seed product %d", suffix),
		Price: 21_000,
		Stock: 12,
	}
	for index, categoryID := range categoryIDs {
		action, err := ensureProduct(ctx, tx, categoryID, product, false)
		if err != nil {
			t.Fatalf("ensure product in category %d: %v", index+1, err)
		}
		if action != productSeedCreated {
			t.Fatalf("product action in category %d = %d; want created", index+1, action)
		}
	}

	action, err := ensureProduct(ctx, tx, categoryIDs[0], product, false)
	if err != nil {
		t.Fatalf("re-run product seed in first category: %v", err)
	}
	if action != productSeedSkipped {
		t.Fatalf("re-run action in same category = %d; want skipped", action)
	}

	var productCount int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM products
		WHERE LOWER(name) = LOWER($1)
			AND category_id IN ($2, $3)
	`, product.Name, categoryIDs[0], categoryIDs[1]).Scan(&productCount); err != nil {
		t.Fatalf("count scoped products: %v", err)
	}
	if productCount != 2 {
		t.Fatalf("scoped product count = %d; want 2", productCount)
	}
}

func TestSeedMenuSkipsManualProductChangesUnlessForced(t *testing.T) {
	if os.Getenv("KOPICOK_RUN_DB_TESTS") != "1" {
		t.Skip("set KOPICOK_RUN_DB_TESTS=1 to run the PostgreSQL integration test")
	}
	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatalf("load backend .env: %v", err)
	}

	databaseURL, err := config.LoadDatabaseURL()
	if err != nil {
		t.Fatalf("load database URL: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	db, err := config.OpenDatabase(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}
	defer db.Close()

	suffix := time.Now().UTC().UnixNano()
	categoryName := fmt.Sprintf("Seed preserve %d", suffix)
	productName := fmt.Sprintf("Manually edited seed %d", suffix)
	menu := []categorySeed{{
		Name: categoryName,
		Products: []productSeed{{
			Name:  productName,
			Price: 18_000,
			Stock: 20,
		}},
	}}
	defer func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = db.ExecContext(cleanupCtx, "DELETE FROM products WHERE name = $1", productName)
		_, _ = db.ExecContext(cleanupCtx, "DELETE FROM categories WHERE name = $1", categoryName)
	}()

	created, err := seedMenu(ctx, db, menu, false)
	if err != nil {
		t.Fatalf("create menu seed: %v", err)
	}
	if created.ProductsCreated != 1 || created.ProductsUpdated != 0 || created.ProductsSkipped != 0 {
		t.Fatalf("unexpected initial result: %+v", created)
	}

	const manualPrice int64 = 27_500
	const manualStock int32 = 7
	if _, err := db.ExecContext(ctx, `
		UPDATE products
		SET price = $1, stock = $2, availability_status = 'sold_out'
		WHERE name = $3
	`, manualPrice, manualStock, productName); err != nil {
		t.Fatalf("apply manual product changes: %v", err)
	}

	skipped, err := seedMenu(ctx, db, menu, false)
	if err != nil {
		t.Fatalf("re-run menu seed without force: %v", err)
	}
	if skipped.ProductsCreated != 0 || skipped.ProductsUpdated != 0 || skipped.ProductsSkipped != 1 {
		t.Fatalf("unexpected non-force result: %+v", skipped)
	}
	assertSeedProductState(t, db, productName, manualPrice, manualStock, "sold_out")

	forced, err := seedMenu(ctx, db, menu, true)
	if err != nil {
		t.Fatalf("re-run menu seed with force: %v", err)
	}
	if forced.ProductsCreated != 0 || forced.ProductsUpdated != 1 || forced.ProductsSkipped != 0 {
		t.Fatalf("unexpected force result: %+v", forced)
	}
	assertSeedProductState(t, db, productName, menu[0].Products[0].Price, menu[0].Products[0].Stock, "available")
}

func assertSeedProductState(
	t *testing.T,
	db *sql.DB,
	name string,
	wantPrice int64,
	wantStock int32,
	wantStatus string,
) {
	t.Helper()
	var price int64
	var stock int32
	var status string
	if err := db.QueryRowContext(context.Background(), `
		SELECT price, stock, availability_status
		FROM products
		WHERE name = $1
	`, name).Scan(&price, &stock, &status); err != nil {
		t.Fatalf("read product state: %v", err)
	}
	if price != wantPrice || stock != wantStock || status != wantStatus {
		t.Fatalf(
			"product state = price:%d stock:%d status:%s; want price:%d stock:%d status:%s",
			price,
			stock,
			status,
			wantPrice,
			wantStock,
			wantStatus,
		)
	}
}
