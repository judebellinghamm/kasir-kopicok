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
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"

	"kopicok/backend/internal/config"
	"kopicok/backend/internal/models"
)

const (
	defaultAdminName       = "Admin"
	defaultAdminUsername   = "admin"
	defaultCashierName     = "Kasir"
	defaultCashierUsername = "cashier"
	defaultSeedPassword    = "password"
	seedAuthTimeout        = 20 * time.Second
)

type accountSeedConfig struct {
	Name     string
	Username string
	Password string
	Role     models.UserRole
}

type preparedAccountSeed struct {
	accountSeedConfig
	PasswordHash string
}

type seedResult struct {
	ID       int64
	Username string
	Role     models.UserRole
	Action   string
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if _, err := loadEnvironmentFile(); err != nil {
		return fmt.Errorf("load .env: %w", err)
	}

	databaseURL, err := config.LoadDatabaseURL()
	if err != nil {
		return err
	}
	accounts, err := loadSeedAccounts(databaseURL)
	if err != nil {
		return err
	}

	preparedAccounts := make([]preparedAccountSeed, 0, len(accounts))
	for _, account := range accounts {
		passwordHash, err := bcrypt.GenerateFromPassword([]byte(account.Password), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("hash %s password: %w", account.Role, err)
		}
		preparedAccounts = append(preparedAccounts, preparedAccountSeed{
			accountSeedConfig: account,
			PasswordHash:      string(passwordHash),
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), seedAuthTimeout)
	defer cancel()
	db, err := config.OpenDatabase(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	results, err := seedAccounts(ctx, db, preparedAccounts)
	if err != nil {
		return err
	}
	for _, result := range results {
		log.Printf(
			"auth seed %s: id=%d username=%q role=%q status=%q",
			result.Action,
			result.ID,
			result.Username,
			result.Role,
			models.UserStatusActive,
		)
	}
	if usesDefaultPassword(accounts) {
		log.Print("warning: using development-only default passwords; change them before production")
	}
	return nil
}

func loadEnvironmentFile() (string, error) {
	for _, path := range []string{".env", filepath.Join("backend", ".env")} {
		_, err := os.Stat(path)
		switch {
		case err == nil:
			if err := godotenv.Load(path); err != nil {
				return "", err
			}
			return path, nil
		case errors.Is(err, os.ErrNotExist):
			continue
		default:
			return "", err
		}
	}
	return "", nil
}

func loadSeedAccounts(databaseURL string) ([]accountSeedConfig, error) {
	accounts := []accountSeedConfig{
		{
			Name:     environmentOrDefault("SEED_ADMIN_NAME", defaultAdminName),
			Username: environmentOrDefault("SEED_ADMIN_USERNAME", defaultAdminUsername),
			Password: environmentOrDefault("SEED_ADMIN_PASSWORD", defaultSeedPassword),
			Role:     models.UserRoleAdmin,
		},
		{
			Name:     environmentOrDefault("SEED_CASHIER_NAME", defaultCashierName),
			Username: environmentOrDefault("SEED_CASHIER_USERNAME", defaultCashierUsername),
			Password: environmentOrDefault("SEED_CASHIER_PASSWORD", defaultSeedPassword),
			Role:     models.UserRoleCashier,
		},
	}

	for _, account := range accounts {
		if err := validateSeedAccount(account); err != nil {
			return nil, err
		}
	}
	if strings.EqualFold(accounts[0].Username, accounts[1].Username) {
		return nil, errors.New("SEED_ADMIN_USERNAME and SEED_CASHIER_USERNAME must be different")
	}

	if usesDefaultPassword(accounts) {
		databaseURI, err := url.Parse(databaseURL)
		if err != nil {
			return nil, fmt.Errorf("parse DATABASE_URL: %w", err)
		}
		if !isLoopbackHost(databaseURI.Hostname()) {
			return nil, errors.New("refusing default seed passwords for a non-local PostgreSQL host; set SEED_ADMIN_PASSWORD and SEED_CASHIER_PASSWORD")
		}
	}

	return accounts, nil
}

func validateSeedAccount(account accountSeedConfig) error {
	if strings.TrimSpace(account.Name) == "" || strings.TrimSpace(account.Username) == "" || account.Password == "" {
		return fmt.Errorf("%s seed name, username, and password are required", account.Role)
	}
	if utf8.RuneCountInString(account.Name) > 100 {
		return fmt.Errorf("%s seed name must be at most 100 characters", account.Role)
	}
	if utf8.RuneCountInString(account.Username) > 50 {
		return fmt.Errorf("%s seed username must be at most 50 characters", account.Role)
	}
	if len([]byte(account.Password)) > 72 {
		return fmt.Errorf("%s seed password must be at most 72 bytes", account.Role)
	}
	if !account.Role.IsValid() || account.Role == models.UserRoleOwner {
		return fmt.Errorf("unsupported seed role %q", account.Role)
	}
	return nil
}

func environmentOrDefault(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func usesDefaultPassword(accounts []accountSeedConfig) bool {
	for _, account := range accounts {
		if account.Password == defaultSeedPassword {
			return true
		}
	}
	return false
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	address := net.ParseIP(host)
	return address != nil && address.IsLoopback()
}

func seedAccounts(
	ctx context.Context,
	db *sql.DB,
	accounts []preparedAccountSeed,
) ([]seedResult, error) {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return nil, fmt.Errorf("begin auth seed transaction: %w", err)
	}
	defer tx.Rollback()

	results := make([]seedResult, 0, len(accounts))
	for _, account := range accounts {
		result, err := seedAccount(ctx, tx, account)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit auth seed transaction: %w", err)
	}
	return results, nil
}

func seedAccount(
	ctx context.Context,
	tx *sql.Tx,
	account preparedAccountSeed,
) (seedResult, error) {
	var userID int64
	var existingRole models.UserRole
	err := tx.QueryRowContext(ctx, `
		SELECT id, role
		FROM users
		WHERE login_identifier = $1
		FOR UPDATE
	`, account.Username).Scan(&userID, &existingRole)

	action := "created"
	switch {
	case errors.Is(err, sql.ErrNoRows):
		err = tx.QueryRowContext(ctx, `
			INSERT INTO users (name, login_identifier, password_hash, role, status)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id
		`,
			account.Name,
			account.Username,
			account.PasswordHash,
			account.Role,
			models.UserStatusActive,
		).Scan(&userID)
		if err != nil {
			return seedResult{}, fmt.Errorf("insert %s seed: %w", account.Role, err)
		}
	case err != nil:
		return seedResult{}, fmt.Errorf("find existing %s seed: %w", account.Role, err)
	case existingRole != account.Role:
		return seedResult{}, fmt.Errorf(
			"username %q is already used by a %q account; refusing to change its role",
			account.Username,
			existingRole,
		)
	default:
		action = "updated"
		result, err := tx.ExecContext(ctx, `
			UPDATE users
			SET name = $1,
				password_hash = $2,
				status = $3,
				updated_at = NOW()
			WHERE id = $4 AND role = $5
		`,
			account.Name,
			account.PasswordHash,
			models.UserStatusActive,
			userID,
			account.Role,
		)
		if err != nil {
			return seedResult{}, fmt.Errorf("update %s seed: %w", account.Role, err)
		}
		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return seedResult{}, fmt.Errorf("read %s seed update count: %w", account.Role, err)
		}
		if rowsAffected != 1 {
			return seedResult{}, fmt.Errorf("%s seed update did not affect exactly one row", account.Role)
		}
	}

	return seedResult{
		ID:       userID,
		Username: account.Username,
		Role:     account.Role,
		Action:   action,
	}, nil
}
