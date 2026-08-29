package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"kopicok/backend/internal/models"
)

type TransactionHistoryRepository interface {
	List(ctx context.Context, pagination models.TransactionPagination) ([]models.TransactionListItem, int64, error)
	FindByID(ctx context.Context, id int64) (models.TransactionDetail, error)
}

func (r *PostgresTransactionRepository) List(
	ctx context.Context,
	pagination models.TransactionPagination,
) ([]models.TransactionListItem, int64, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelRepeatableRead,
		ReadOnly:  true,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("begin transaction history: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	filterClause, filterArguments := transactionHistoryDateFilter(pagination)

	var total int64
	countQuery := `SELECT COUNT(*) FROM transactions` + filterClause
	if err := tx.QueryRowContext(ctx, countQuery, filterArguments...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count transaction history: %w", err)
	}

	limitParameter := len(filterArguments) + 1
	offsetParameter := limitParameter + 1
	query := fmt.Sprintf(`
		SELECT
			id,
			transaction_number,
			created_at,
			customer_name,
			order_type,
			payment_method,
			total,
			payment_status,
			cashier_name_snapshot
		FROM transactions%s
		ORDER BY created_at DESC, id DESC
		LIMIT $%d OFFSET $%d
	`, filterClause, limitParameter, offsetParameter)
	queryArguments := append(filterArguments, pagination.Limit, pagination.Offset)
	rows, err := tx.QueryContext(ctx, query, queryArguments...)
	if err != nil {
		return nil, 0, fmt.Errorf("query transaction history: %w", err)
	}
	defer rows.Close()

	transactions := make([]models.TransactionListItem, 0, pagination.Limit)
	for rows.Next() {
		var transaction models.TransactionListItem
		if err := rows.Scan(
			&transaction.ID,
			&transaction.OrderID,
			&transaction.TransactionAt,
			&transaction.CustomerName,
			&transaction.OrderType,
			&transaction.PaymentMethod,
			&transaction.TotalAmount,
			&transaction.PaymentStatus,
			&transaction.CashierName,
		); err != nil {
			return nil, 0, fmt.Errorf("scan transaction history: %w", err)
		}
		transactions = append(transactions, transaction)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate transaction history: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, 0, fmt.Errorf("close transaction history rows: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, 0, fmt.Errorf("commit transaction history: %w", err)
	}

	return transactions, total, nil
}

func transactionHistoryDateFilter(pagination models.TransactionPagination) (string, []any) {
	switch {
	case pagination.StartDate != nil && pagination.EndDate != nil:
		return " WHERE created_at BETWEEN $1 AND $2", []any{*pagination.StartDate, *pagination.EndDate}
	case pagination.StartDate != nil:
		return " WHERE created_at >= $1", []any{*pagination.StartDate}
	case pagination.EndDate != nil:
		return " WHERE created_at <= $1", []any{*pagination.EndDate}
	default:
		return "", nil
	}
}

func (r *PostgresTransactionRepository) FindByID(
	ctx context.Context,
	id int64,
) (models.TransactionDetail, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelRepeatableRead,
		ReadOnly:  true,
	})
	if err != nil {
		return models.TransactionDetail{}, fmt.Errorf("begin transaction detail: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	const transactionQuery = `
		SELECT id, idempotency_key, transaction_number, cashier_id,
			cashier_name_snapshot, customer_name, order_type, payment_method,
			payment_status, midtrans_order_id, snap_token_url,
			total, cash_received, change_amount, created_at
		FROM transactions
		WHERE id = $1
	`
	transaction, err := scanTransaction(tx.QueryRowContext(ctx, transactionQuery, id))
	if errors.Is(err, sql.ErrNoRows) {
		return models.TransactionDetail{}, ErrTransactionNotFound
	}
	if err != nil {
		return models.TransactionDetail{}, fmt.Errorf("query transaction detail: %w", err)
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT id, transaction_id, product_id, product_name_snapshot, variant, quantity, unit_price, subtotal
		FROM transaction_items
		WHERE transaction_id = $1
		ORDER BY id
	`, id)
	if err != nil {
		return models.TransactionDetail{}, fmt.Errorf("query transaction detail items: %w", err)
	}
	defer rows.Close()

	detail := models.TransactionDetail{
		Transaction: transaction,
		Items:       make([]models.TransactionItem, 0),
	}
	for rows.Next() {
		var item models.TransactionItem
		if err := rows.Scan(
			&item.ID,
			&item.TransactionID,
			&item.ProductID,
			&item.ProductNameSnapshot,
			&item.Variant,
			&item.Quantity,
			&item.UnitPrice,
			&item.Subtotal,
		); err != nil {
			return models.TransactionDetail{}, fmt.Errorf("scan transaction detail item: %w", err)
		}
		detail.Items = append(detail.Items, item)
	}
	if err := rows.Err(); err != nil {
		return models.TransactionDetail{}, fmt.Errorf("iterate transaction detail items: %w", err)
	}
	if err := rows.Close(); err != nil {
		return models.TransactionDetail{}, fmt.Errorf("close transaction detail items: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return models.TransactionDetail{}, fmt.Errorf("commit transaction detail: %w", err)
	}

	return detail, nil
}
