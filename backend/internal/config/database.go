package config

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const databasePingTimeout = 5 * time.Second

// LoadDatabaseURL reads DATABASE_URL and normalizes an accidental duplicated
// key prefix, such as DATABASE_URL=DATABASE_URL=postgres://....
func LoadDatabaseURL() (string, error) {
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	for strings.HasPrefix(strings.ToUpper(databaseURL), "DATABASE_URL=") {
		databaseURL = strings.TrimSpace(databaseURL[len("DATABASE_URL="):])
	}
	if databaseURL == "" {
		return "", errors.New("DATABASE_URL is required")
	}
	if !strings.HasPrefix(databaseURL, "postgres://") && !strings.HasPrefix(databaseURL, "postgresql://") {
		return "", errors.New("DATABASE_URL must be a PostgreSQL connection URI")
	}

	return databaseURL, nil
}

// OpenDatabase creates and verifies a PostgreSQL connection pool.
func OpenDatabase(ctx context.Context, databaseURL string) (*sql.DB, error) {
	if databaseURL == "" {
		return nil, errors.New("DATABASE_URL is required")
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL connection: %w", err)
	}

	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	pingContext, cancel := context.WithTimeout(ctx, databasePingTimeout)
	defer cancel()

	if err := db.PingContext(pingContext); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping PostgreSQL: %w", err)
	}

	return db, nil
}
