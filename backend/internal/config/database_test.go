package config

import (
	"context"
	"testing"
)

func TestLoadDatabaseURL(t *testing.T) {
	t.Run("reads a PostgreSQL URI", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "postgres://user:password@localhost:5432/kopicok_db")

		databaseURL, err := LoadDatabaseURL()
		if err != nil {
			t.Fatalf("load database URL: %v", err)
		}
		if databaseURL != "postgres://user:password@localhost:5432/kopicok_db" {
			t.Fatalf("unexpected database URL: %q", databaseURL)
		}
	})

	t.Run("normalizes a duplicated key prefix", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "DATABASE_URL=postgres://user:password@localhost:5432/kopicok_db")

		databaseURL, err := LoadDatabaseURL()
		if err != nil {
			t.Fatalf("load database URL: %v", err)
		}
		if databaseURL != "postgres://user:password@localhost:5432/kopicok_db" {
			t.Fatalf("unexpected database URL: %q", databaseURL)
		}
	})

	t.Run("rejects a non PostgreSQL URI", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "mysql://localhost/kopicok")

		if _, err := LoadDatabaseURL(); err == nil {
			t.Fatal("expected a non PostgreSQL URI to be rejected")
		}
	})
}

func TestOpenDatabaseRequiresURL(t *testing.T) {
	t.Parallel()

	db, err := OpenDatabase(context.Background(), "")
	if err == nil {
		t.Fatal("expected an error when DATABASE_URL is empty")
	}
	if db != nil {
		t.Fatal("expected no database handle when DATABASE_URL is empty")
	}
}
