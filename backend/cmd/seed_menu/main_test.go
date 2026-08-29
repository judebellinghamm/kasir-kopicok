package main

import (
	"strings"
	"testing"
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
