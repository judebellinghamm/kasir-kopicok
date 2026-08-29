package repository

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"time"

	"kopicok/backend/internal/models"
	"kopicok/backend/internal/money"
)

var (
	ErrProductUnavailable  = errors.New("product unavailable")
	ErrInsufficientStock   = errors.New("insufficient stock")
	ErrInsufficientPayment = errors.New("insufficient payment")
	ErrUnexpectedCash      = errors.New("cash must be zero for non-cash payment")
	ErrIdempotencyConflict = errors.New("idempotency key was used for another request")
	ErrTransactionNotFound = errors.New("transaction not found")
)

type CheckoutRepository interface {
	Create(ctx context.Context, input models.CheckoutInput, cashier models.User) (models.TransactionDetail, bool, error)
	SaveSnapURL(ctx context.Context, transactionID int64, orderID, snapURL string) error
}

type PaymentRepository interface {
	FindByMidtransOrderID(ctx context.Context, orderID string) (models.Transaction, error)
	UpdatePaymentStatus(ctx context.Context, orderID string, status models.PaymentStatus) error
}

type PostgresTransactionRepository struct{ db *sql.DB }

func NewPostgresTransactionRepository(db *sql.DB) *PostgresTransactionRepository {
	return &PostgresTransactionRepository{db: db}
}

type checkoutProduct struct {
	ID           int64
	Name         string
	Price        int64
	Stock        int32
	Availability models.ProductAvailability
}

func (r *PostgresTransactionRepository) Create(
	ctx context.Context,
	input models.CheckoutInput,
	cashier models.User,
) (detail models.TransactionDetail, replayed bool, err error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return detail, false, fmt.Errorf("begin checkout: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	// Serializes requests with the same idempotency key, including concurrent
	// retries that arrive before the first request has committed.
	var lockResult any
	if err = tx.QueryRowContext(
		ctx,
		`SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		input.IdempotencyKey,
	).Scan(&lockResult); err != nil {
		return detail, false, fmt.Errorf("lock idempotency key: %w", err)
	}

	detail, found, findErr := findTransactionByIdempotencyKey(ctx, tx, input.IdempotencyKey)
	if findErr != nil {
		return detail, false, findErr
	}
	if found {
		if !sameCheckoutRequest(detail, input, cashier.ID) {
			return models.TransactionDetail{}, false, ErrIdempotencyConflict
		}
		if err = tx.Commit(); err != nil {
			return models.TransactionDetail{}, false, fmt.Errorf("commit checkout replay: %w", err)
		}
		return detail, true, nil
	}

	items := append([]models.CheckoutItemInput(nil), input.Items...)
	sort.Slice(items, func(i, j int) bool {
		if items[i].ProductID == items[j].ProductID {
			return items[i].Variant < items[j].Variant
		}
		return items[i].ProductID < items[j].ProductID
	})
	requestedByProduct := make(map[int64]int64, len(items))
	for _, item := range items {
		requestedByProduct[item.ProductID] += int64(item.Quantity)
	}
	productIDs := make([]int64, 0, len(requestedByProduct))
	for productID := range requestedByProduct {
		productIDs = append(productIDs, productID)
	}
	sort.Slice(productIDs, func(i, j int) bool { return productIDs[i] < productIDs[j] })

	products := make(map[int64]checkoutProduct, len(productIDs))
	var total int64
	for _, productID := range productIDs {
		product, productErr := lockCheckoutProduct(ctx, tx, productID)
		if productErr != nil {
			return models.TransactionDetail{}, false, productErr
		}
		if product.Availability != models.ProductAvailabilityAvailable {
			return models.TransactionDetail{}, false, ErrProductUnavailable
		}
		if int64(product.Stock) < requestedByProduct[productID] {
			return models.TransactionDetail{}, false, ErrInsufficientStock
		}
		products[productID] = product
	}
	for _, item := range items {
		product := products[item.ProductID]
		subtotal, moneyErr := money.Multiply(product.Price, item.Quantity)
		if moneyErr != nil {
			return models.TransactionDetail{}, false, moneyErr
		}
		total, moneyErr = money.Add(total, subtotal)
		if moneyErr != nil {
			return models.TransactionDetail{}, false, moneyErr
		}
	}

	changeAmount, paymentErr := checkoutChange(input.PaymentMethod, input.CashReceived, total)
	if paymentErr != nil {
		return models.TransactionDetail{}, false, paymentErr
	}
	transactionNumber, err := newTransactionNumber()
	if err != nil {
		return models.TransactionDetail{}, false, err
	}
	paymentStatus := models.PaymentStatusPaid
	var midtransOrderID *string
	if input.PaymentMethod != models.PaymentMethodCash {
		paymentStatus = models.PaymentStatusPending
		midtransOrderID = &transactionNumber
	}

	const insertTransaction = `
		INSERT INTO transactions (
			idempotency_key, transaction_number, cashier_id,
			cashier_name_snapshot, customer_name, order_type,
			payment_method, payment_status, midtrans_order_id,
			total, cash_received, change_amount
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id, idempotency_key, transaction_number, cashier_id,
			cashier_name_snapshot, customer_name, order_type, payment_method,
			payment_status, midtrans_order_id, snap_token_url,
			total, cash_received, change_amount, created_at
	`
	detail.Transaction, err = scanTransaction(tx.QueryRowContext(
		ctx,
		insertTransaction,
		input.IdempotencyKey,
		transactionNumber,
		cashier.ID,
		cashier.Name,
		input.CustomerName,
		input.OrderType,
		input.PaymentMethod,
		paymentStatus,
		midtransOrderID,
		total,
		input.CashReceived,
		changeAmount,
	))
	if err != nil {
		return models.TransactionDetail{}, false, fmt.Errorf("insert transaction: %w", err)
	}

	detail.Items = make([]models.TransactionItem, 0, len(input.Items))
	for _, item := range input.Items {
		product := products[item.ProductID]
		subtotal, moneyErr := money.Multiply(product.Price, item.Quantity)
		if moneyErr != nil {
			return models.TransactionDetail{}, false, moneyErr
		}
		transactionItem, itemErr := insertTransactionItem(
			ctx, tx, detail.ID, product, item.Variant, item.Quantity, subtotal,
		)
		if itemErr != nil {
			return models.TransactionDetail{}, false, itemErr
		}
		detail.Items = append(detail.Items, transactionItem)
	}
	for productID, requestedQuantity := range requestedByProduct {
		if _, stockErr := tx.ExecContext(ctx, `
			UPDATE products
			SET stock = stock - $2,
				availability_status = CASE WHEN stock - $2 = 0 THEN 'sold_out' ELSE availability_status END,
				updated_at = NOW()
			WHERE id = $1
		`, productID, int32(requestedQuantity)); stockErr != nil {
			return models.TransactionDetail{}, false, fmt.Errorf("decrement product stock: %w", stockErr)
		}
	}

	if err = tx.Commit(); err != nil {
		return models.TransactionDetail{}, false, fmt.Errorf("commit checkout: %w", err)
	}
	return detail, false, nil
}

func lockCheckoutProduct(ctx context.Context, tx *sql.Tx, id int64) (checkoutProduct, error) {
	const query = `
		SELECT id, name, price, stock, availability_status
		FROM products
		WHERE id = $1
		FOR UPDATE
	`
	var product checkoutProduct
	err := tx.QueryRowContext(ctx, query, id).Scan(
		&product.ID, &product.Name, &product.Price, &product.Stock, &product.Availability,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return checkoutProduct{}, ErrProductNotFound
	}
	if err != nil {
		return checkoutProduct{}, fmt.Errorf("lock checkout product: %w", err)
	}
	return product, nil
}

func insertTransactionItem(
	ctx context.Context,
	tx *sql.Tx,
	transactionID int64,
	product checkoutProduct,
	variant models.OrderVariant,
	quantity int32,
	subtotal int64,
) (models.TransactionItem, error) {
	const query = `
		INSERT INTO transaction_items (
			transaction_id, product_id, product_name_snapshot, variant, quantity, unit_price, subtotal
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, transaction_id, product_id, product_name_snapshot, variant, quantity, unit_price, subtotal
	`
	var item models.TransactionItem
	err := tx.QueryRowContext(
		ctx, query, transactionID, product.ID, product.Name, variant, quantity, product.Price, subtotal,
	).Scan(
		&item.ID,
		&item.TransactionID,
		&item.ProductID,
		&item.ProductNameSnapshot,
		&item.Variant,
		&item.Quantity,
		&item.UnitPrice,
		&item.Subtotal,
	)
	if err != nil {
		return models.TransactionItem{}, fmt.Errorf("insert transaction item: %w", err)
	}
	return item, nil
}

func findTransactionByIdempotencyKey(
	ctx context.Context,
	tx *sql.Tx,
	key string,
) (models.TransactionDetail, bool, error) {
	const query = `
		SELECT id, idempotency_key, transaction_number, cashier_id,
			cashier_name_snapshot, customer_name, order_type, payment_method,
			payment_status, midtrans_order_id, snap_token_url,
			total, cash_received, change_amount, created_at
		FROM transactions
		WHERE idempotency_key = $1
	`
	transaction, err := scanTransaction(tx.QueryRowContext(ctx, query, key))
	if errors.Is(err, sql.ErrNoRows) {
		return models.TransactionDetail{}, false, nil
	}
	if err != nil {
		return models.TransactionDetail{}, false, fmt.Errorf("find idempotent transaction: %w", err)
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT id, transaction_id, product_id, product_name_snapshot, variant, quantity, unit_price, subtotal
		FROM transaction_items
		WHERE transaction_id = $1
		ORDER BY id
	`, transaction.ID)
	if err != nil {
		return models.TransactionDetail{}, false, fmt.Errorf("find idempotent transaction items: %w", err)
	}
	defer rows.Close()
	detail := models.TransactionDetail{Transaction: transaction, Items: make([]models.TransactionItem, 0)}
	for rows.Next() {
		var item models.TransactionItem
		if err := rows.Scan(
			&item.ID, &item.TransactionID, &item.ProductID, &item.ProductNameSnapshot,
			&item.Variant, &item.Quantity, &item.UnitPrice, &item.Subtotal,
		); err != nil {
			return models.TransactionDetail{}, false, fmt.Errorf("scan idempotent transaction item: %w", err)
		}
		detail.Items = append(detail.Items, item)
	}
	if err := rows.Err(); err != nil {
		return models.TransactionDetail{}, false, fmt.Errorf("iterate idempotent transaction items: %w", err)
	}
	return detail, true, nil
}

func scanTransaction(row rowScanner) (models.Transaction, error) {
	var transaction models.Transaction
	err := row.Scan(
		&transaction.ID,
		&transaction.IdempotencyKey,
		&transaction.TransactionNumber,
		&transaction.CashierID,
		&transaction.CashierNameSnapshot,
		&transaction.CustomerName,
		&transaction.OrderType,
		&transaction.PaymentMethod,
		&transaction.PaymentStatus,
		&transaction.MidtransOrderID,
		&transaction.SnapTokenURL,
		&transaction.Total,
		&transaction.CashReceived,
		&transaction.ChangeAmount,
		&transaction.CreatedAt,
	)
	return transaction, err
}

func (r *PostgresTransactionRepository) SaveSnapURL(
	ctx context.Context,
	transactionID int64,
	orderID string,
	snapURL string,
) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE transactions
		SET snap_token_url = $3
		WHERE id = $1
			AND midtrans_order_id = $2
			AND payment_method IN ('qris', 'transfer')
	`, transactionID, orderID, snapURL)
	if err != nil {
		return fmt.Errorf("save Midtrans Snap URL: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read saved Midtrans Snap URL count: %w", err)
	}
	if rowsAffected == 0 {
		return ErrTransactionNotFound
	}
	return nil
}

func (r *PostgresTransactionRepository) FindByMidtransOrderID(
	ctx context.Context,
	orderID string,
) (models.Transaction, error) {
	const query = `
		SELECT id, idempotency_key, transaction_number, cashier_id,
			cashier_name_snapshot, customer_name, order_type, payment_method,
			payment_status, midtrans_order_id, snap_token_url,
			total, cash_received, change_amount, created_at
		FROM transactions
		WHERE midtrans_order_id = $1
	`
	transaction, err := scanTransaction(r.db.QueryRowContext(ctx, query, orderID))
	if errors.Is(err, sql.ErrNoRows) {
		return models.Transaction{}, ErrTransactionNotFound
	}
	if err != nil {
		return models.Transaction{}, fmt.Errorf("find transaction by Midtrans order ID: %w", err)
	}
	return transaction, nil
}

func (r *PostgresTransactionRepository) UpdatePaymentStatus(
	ctx context.Context,
	orderID string,
	status models.PaymentStatus,
) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE transactions
		SET payment_status = $2
		WHERE midtrans_order_id = $1
			AND (
				payment_status = 'pending'
				OR payment_status = $2
				OR ($2 = 'paid' AND payment_status NOT IN ('paid', 'refunded'))
				OR ($2 = 'refunded' AND payment_status = 'paid')
			)
	`, orderID, status)
	if err != nil {
		return fmt.Errorf("update transaction payment status: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read updated payment status count: %w", err)
	}
	if rowsAffected == 0 {
		// A terminal state may intentionally reject an out-of-order notification.
		if _, findErr := r.FindByMidtransOrderID(ctx, orderID); findErr != nil {
			return findErr
		}
	}
	return nil
}

func sameCheckoutRequest(detail models.TransactionDetail, input models.CheckoutInput, cashierID int64) bool {
	if detail.CashierID == nil || *detail.CashierID != cashierID ||
		detail.CustomerName != input.CustomerName ||
		detail.OrderType != input.OrderType ||
		detail.PaymentMethod != input.PaymentMethod ||
		detail.CashReceived != input.CashReceived ||
		len(detail.Items) != len(input.Items) {
		return false
	}
	type itemIdentity struct {
		productID int64
		variant   models.OrderVariant
	}
	quantities := make(map[itemIdentity]int32, len(detail.Items))
	for _, item := range detail.Items {
		if item.ProductID == nil {
			return false
		}
		quantities[itemIdentity{productID: *item.ProductID, variant: item.Variant}] = item.Quantity
	}
	for _, item := range input.Items {
		if quantities[itemIdentity{productID: item.ProductID, variant: item.Variant}] != item.Quantity {
			return false
		}
	}
	return true
}

func checkoutChange(method models.PaymentMethod, cashReceived, total int64) (int64, error) {
	if method == models.PaymentMethodCash {
		if cashReceived < total {
			return 0, ErrInsufficientPayment
		}
		return cashReceived - total, nil
	}
	if cashReceived != 0 {
		return 0, ErrUnexpectedCash
	}
	return 0, nil
}

func newTransactionNumber() (string, error) {
	random := make([]byte, 8)
	if _, err := rand.Read(random); err != nil {
		return "", fmt.Errorf("generate transaction number: %w", err)
	}
	return fmt.Sprintf("TRX-%s-%s", time.Now().Format("20060102"), hex.EncodeToString(random)), nil
}
