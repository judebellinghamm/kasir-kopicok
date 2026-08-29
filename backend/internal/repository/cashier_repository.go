package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"kopicok/backend/internal/models"
)

var (
	ErrCashierNotFound      = errors.New("cashier not found")
	ErrLoginIdentifierInUse = errors.New("login identifier already in use")
)

type CashierRepository interface {
	List(ctx context.Context) ([]models.User, error)
	FindByID(ctx context.Context, id int64) (models.User, error)
	Create(ctx context.Context, input models.CashierCreateInput, passwordHash string) (models.User, error)
	Update(ctx context.Context, id int64, input models.CashierUpdateInput, passwordHash *string) (models.User, error)
	Deactivate(ctx context.Context, id int64) error
}

type PostgresCashierRepository struct{ db *sql.DB }

func NewPostgresCashierRepository(db *sql.DB) *PostgresCashierRepository {
	return &PostgresCashierRepository{db: db}
}

func (r *PostgresCashierRepository) List(ctx context.Context) ([]models.User, error) {
	const query = `
		SELECT id, name, login_identifier, password_hash, role, status, created_at, updated_at
		FROM users
		WHERE role = 'cashier'
		ORDER BY LOWER(name), id
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list cashiers: %w", err)
	}
	defer rows.Close()

	cashiers := make([]models.User, 0)
	for rows.Next() {
		cashier, err := scanUser(rows)
		if err != nil {
			return nil, fmt.Errorf("scan cashier: %w", err)
		}
		cashiers = append(cashiers, cashier)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate cashiers: %w", err)
	}
	return cashiers, nil
}

func (r *PostgresCashierRepository) FindByID(ctx context.Context, id int64) (models.User, error) {
	const query = `
		SELECT id, name, login_identifier, password_hash, role, status, created_at, updated_at
		FROM users
		WHERE id = $1 AND role = 'cashier'
	`
	cashier, err := scanUser(r.db.QueryRowContext(ctx, query, id))
	if errors.Is(err, ErrUserNotFound) {
		return models.User{}, ErrCashierNotFound
	}
	if err != nil {
		return models.User{}, fmt.Errorf("find cashier: %w", err)
	}
	return cashier, nil
}

func (r *PostgresCashierRepository) Create(
	ctx context.Context,
	input models.CashierCreateInput,
	passwordHash string,
) (models.User, error) {
	const query = `
		INSERT INTO users (name, login_identifier, password_hash, role, status)
		VALUES ($1, $2, $3, 'cashier', $4)
		RETURNING id, name, login_identifier, password_hash, role, status, created_at, updated_at
	`
	cashier, err := scanUser(r.db.QueryRowContext(
		ctx, query, input.Name, input.LoginIdentifier, passwordHash, input.Status,
	))
	if isUniqueViolation(err, "users_login_identifier_key") {
		return models.User{}, ErrLoginIdentifierInUse
	}
	if err != nil {
		return models.User{}, fmt.Errorf("create cashier: %w", err)
	}
	return cashier, nil
}

func (r *PostgresCashierRepository) Update(
	ctx context.Context,
	id int64,
	input models.CashierUpdateInput,
	passwordHash *string,
) (models.User, error) {
	const query = `
		UPDATE users
		SET name = $2,
			login_identifier = $3,
			password_hash = COALESCE($4, password_hash),
			status = $5,
			updated_at = NOW()
		WHERE id = $1 AND role = 'cashier'
		RETURNING id, name, login_identifier, password_hash, role, status, created_at, updated_at
	`
	cashier, err := scanUser(r.db.QueryRowContext(
		ctx, query, id, input.Name, input.LoginIdentifier, passwordHash, input.Status,
	))
	if errors.Is(err, ErrUserNotFound) {
		return models.User{}, ErrCashierNotFound
	}
	if isUniqueViolation(err, "users_login_identifier_key") {
		return models.User{}, ErrLoginIdentifierInUse
	}
	if err != nil {
		return models.User{}, fmt.Errorf("update cashier: %w", err)
	}
	return cashier, nil
}

// Deactivate is intentionally a soft delete so historical cashier references
// and auditability remain intact.
func (r *PostgresCashierRepository) Deactivate(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE users
		SET status = 'inactive', updated_at = NOW()
		WHERE id = $1 AND role = 'cashier'
	`, id)
	if err != nil {
		return fmt.Errorf("deactivate cashier: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read deactivated cashier count: %w", err)
	}
	if rowsAffected == 0 {
		return ErrCashierNotFound
	}
	return nil
}

func isUniqueViolation(err error, constraintName string) bool {
	var postgresError *pgconn.PgError
	return errors.As(err, &postgresError) &&
		postgresError.Code == "23505" &&
		postgresError.ConstraintName == constraintName
}
