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
	"unicode/utf8"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"

	"kopicok/backend/internal/config"
	"kopicok/backend/internal/models"
)

const (
	defaultOwnerName       = "Owner"
	defaultOwnerIdentifier = "owner"
	defaultOwnerPassword   = "password"
	seedTimeout            = 15 * time.Second
)

type ownerSeedConfig struct {
	Name            string
	LoginIdentifier string
	Password        string
}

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
	seedConfig, err := loadOwnerSeedConfig(databaseURL)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), seedTimeout)
	defer cancel()
	db, err := config.OpenDatabase(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	ownerID, action, err := seedOwner(ctx, db, seedConfig)
	if err != nil {
		return err
	}
	log.Printf(
		"owner seed %s: id=%d login_identifier=%q role=%q status=%q",
		action,
		ownerID,
		seedConfig.LoginIdentifier,
		models.UserRoleOwner,
		models.UserStatusActive,
	)
	if seedConfig.Password == defaultOwnerPassword {
		log.Print("warning: using the development-only default password; change it before production")
	}
	return nil
}

func loadOwnerSeedConfig(databaseURL string) (ownerSeedConfig, error) {
	seedConfig := ownerSeedConfig{
		Name:            environmentOrDefault("SEED_OWNER_NAME", defaultOwnerName),
		LoginIdentifier: environmentOrDefault("SEED_OWNER_LOGIN", defaultOwnerIdentifier),
		Password:        environmentOrDefault("SEED_OWNER_PASSWORD", defaultOwnerPassword),
	}

	if utf8.RuneCountInString(seedConfig.Name) > 100 {
		return ownerSeedConfig{}, errors.New("SEED_OWNER_NAME must be at most 100 characters")
	}
	if utf8.RuneCountInString(seedConfig.LoginIdentifier) > 50 {
		return ownerSeedConfig{}, errors.New("SEED_OWNER_LOGIN must be at most 50 characters")
	}
	if len([]byte(seedConfig.Password)) > 72 {
		return ownerSeedConfig{}, errors.New("SEED_OWNER_PASSWORD must be at most 72 bytes")
	}
	if seedConfig.Password == defaultOwnerPassword {
		databaseURI, err := url.Parse(databaseURL)
		if err != nil {
			return ownerSeedConfig{}, fmt.Errorf("parse DATABASE_URL: %w", err)
		}
		if !isLoopbackHost(databaseURI.Hostname()) {
			return ownerSeedConfig{}, errors.New("refusing the default owner password for a non-local PostgreSQL host; set SEED_OWNER_PASSWORD")
		}
	}

	return seedConfig, nil
}

func environmentOrDefault(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	address := net.ParseIP(host)
	return address != nil && address.IsLoopback()
}

func seedOwner(ctx context.Context, db *sql.DB, seedConfig ownerSeedConfig) (int64, string, error) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(seedConfig.Password), bcrypt.DefaultCost)
	if err != nil {
		return 0, "", fmt.Errorf("hash owner password: %w", err)
	}

	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return 0, "", fmt.Errorf("begin owner seed transaction: %w", err)
	}
	defer tx.Rollback()

	var ownerID int64
	var existingRole models.UserRole
	err = tx.QueryRowContext(ctx, `
		SELECT id, role
		FROM users
		WHERE login_identifier = $1
		FOR UPDATE
	`, seedConfig.LoginIdentifier).Scan(&ownerID, &existingRole)

	action := "created"
	switch {
	case errors.Is(err, sql.ErrNoRows):
		err = tx.QueryRowContext(ctx, `
			INSERT INTO users (name, login_identifier, password_hash, role, status)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id
		`,
			seedConfig.Name,
			seedConfig.LoginIdentifier,
			string(passwordHash),
			models.UserRoleOwner,
			models.UserStatusActive,
		).Scan(&ownerID)
		if err != nil {
			return 0, "", fmt.Errorf("insert owner seed: %w", err)
		}
	case err != nil:
		return 0, "", fmt.Errorf("find existing owner seed: %w", err)
	case existingRole != models.UserRoleOwner:
		return 0, "", fmt.Errorf(
			"login identifier %q is already used by a %q account; refusing to promote it",
			seedConfig.LoginIdentifier,
			existingRole,
		)
	default:
		action = "updated"
		result, updateErr := tx.ExecContext(ctx, `
			UPDATE users
			SET name = $1,
				password_hash = $2,
				status = $3,
				updated_at = NOW()
			WHERE id = $4 AND role = $5
		`,
			seedConfig.Name,
			string(passwordHash),
			models.UserStatusActive,
			ownerID,
			models.UserRoleOwner,
		)
		if updateErr != nil {
			return 0, "", fmt.Errorf("update owner seed: %w", updateErr)
		}
		rowsAffected, rowsErr := result.RowsAffected()
		if rowsErr != nil {
			return 0, "", fmt.Errorf("read owner seed update count: %w", rowsErr)
		}
		if rowsAffected != 1 {
			return 0, "", errors.New("owner seed update did not affect exactly one row")
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, "", fmt.Errorf("commit owner seed: %w", err)
	}
	return ownerID, action, nil
}
