package repository

import (
	"context"
	"database/sql"
	"fmt"

	"kopicok/backend/internal/models"
)

type AnalyticsRepository interface {
	GetSummary(ctx context.Context) (models.AnalyticsSummary, error)
}

type PostgresAnalyticsRepository struct {
	db *sql.DB
}

func NewPostgresAnalyticsRepository(db *sql.DB) *PostgresAnalyticsRepository {
	return &PostgresAnalyticsRepository{db: db}
}

func (r *PostgresAnalyticsRepository) GetSummary(ctx context.Context) (models.AnalyticsSummary, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelRepeatableRead,
		ReadOnly:  true,
	})
	if err != nil {
		return models.AnalyticsSummary{}, fmt.Errorf("begin analytics transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	summary := models.AnalyticsSummary{
		RevenueLast7Days:   make([]models.DailyRevenue, 0, 7),
		TopSellingProducts: make([]models.TopSellingProduct, 0, 5),
	}
	if err := scanAnalyticsTotals(ctx, tx, &summary); err != nil {
		return models.AnalyticsSummary{}, err
	}

	dailyRevenue, err := queryRevenueLast7Days(ctx, tx)
	if err != nil {
		return models.AnalyticsSummary{}, err
	}
	summary.RevenueLast7Days = dailyRevenue

	topProducts, err := queryTopSellingProducts(ctx, tx)
	if err != nil {
		return models.AnalyticsSummary{}, err
	}
	summary.TopSellingProducts = topProducts

	if err := tx.Commit(); err != nil {
		return models.AnalyticsSummary{}, fmt.Errorf("commit analytics transaction: %w", err)
	}

	return summary, nil
}

func queryRevenueLast7Days(ctx context.Context, tx *sql.Tx) ([]models.DailyRevenue, error) {
	const query = `
		WITH days AS (
			SELECT generate_series(
				date_trunc('day', NOW() AT TIME ZONE 'Asia/Jakarta') - INTERVAL '6 days',
				date_trunc('day', NOW() AT TIME ZONE 'Asia/Jakarta'),
				INTERVAL '1 day'
			)::DATE AS sale_date
		),
		paid_sales AS (
			SELECT
				(created_at AT TIME ZONE 'Asia/Jakarta')::DATE AS sale_date,
				SUM(total)::BIGINT AS revenue
			FROM transactions
			WHERE payment_status = 'paid'
				AND created_at >= (
					date_trunc('day', NOW() AT TIME ZONE 'Asia/Jakarta') - INTERVAL '6 days'
				) AT TIME ZONE 'Asia/Jakarta'
				AND created_at < (
					date_trunc('day', NOW() AT TIME ZONE 'Asia/Jakarta') + INTERVAL '1 day'
				) AT TIME ZONE 'Asia/Jakarta'
			GROUP BY (created_at AT TIME ZONE 'Asia/Jakarta')::DATE
		)
		SELECT TO_CHAR(days.sale_date, 'YYYY-MM-DD'), COALESCE(paid_sales.revenue, 0)::BIGINT
		FROM days
		LEFT JOIN paid_sales USING (sale_date)
		ORDER BY days.sale_date
	`

	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query revenue last 7 days: %w", err)
	}
	defer rows.Close()

	dailyRevenue := make([]models.DailyRevenue, 0, 7)
	for rows.Next() {
		var day models.DailyRevenue
		if err := rows.Scan(&day.Date, &day.Revenue); err != nil {
			return nil, fmt.Errorf("scan daily revenue: %w", err)
		}
		dailyRevenue = append(dailyRevenue, day)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate daily revenue: %w", err)
	}
	return dailyRevenue, nil
}

func scanAnalyticsTotals(ctx context.Context, tx *sql.Tx, summary *models.AnalyticsSummary) error {
	const query = `
		SELECT
			COALESCE(SUM(total), 0)::BIGINT,
			COUNT(*),
			COALESCE(SUM(total) FILTER (
				WHERE created_at AT TIME ZONE 'Asia/Jakarta' >=
					date_trunc('day', NOW() AT TIME ZONE 'Asia/Jakarta')
			), 0)::BIGINT,
			COUNT(*) FILTER (
				WHERE created_at AT TIME ZONE 'Asia/Jakarta' >=
					date_trunc('day', NOW() AT TIME ZONE 'Asia/Jakarta')
			),
			COALESCE(SUM(total) FILTER (
				WHERE created_at AT TIME ZONE 'Asia/Jakarta' >=
					date_trunc('week', NOW() AT TIME ZONE 'Asia/Jakarta')
			), 0)::BIGINT,
			COUNT(*) FILTER (
				WHERE created_at AT TIME ZONE 'Asia/Jakarta' >=
					date_trunc('week', NOW() AT TIME ZONE 'Asia/Jakarta')
			),
			COALESCE(SUM(total) FILTER (
				WHERE created_at AT TIME ZONE 'Asia/Jakarta' >=
					date_trunc('month', NOW() AT TIME ZONE 'Asia/Jakarta')
			), 0)::BIGINT,
			COUNT(*) FILTER (
				WHERE created_at AT TIME ZONE 'Asia/Jakarta' >=
					date_trunc('month', NOW() AT TIME ZONE 'Asia/Jakarta')
			)
		FROM transactions
		WHERE payment_status = 'paid'
	`

	err := tx.QueryRowContext(ctx, query).Scan(
		&summary.TotalRevenue,
		&summary.TotalTransactions,
		&summary.Periods.Today.Revenue,
		&summary.Periods.Today.Transactions,
		&summary.Periods.ThisWeek.Revenue,
		&summary.Periods.ThisWeek.Transactions,
		&summary.Periods.ThisMonth.Revenue,
		&summary.Periods.ThisMonth.Transactions,
	)
	if err != nil {
		return fmt.Errorf("query analytics totals: %w", err)
	}
	return nil
}

func queryTopSellingProducts(ctx context.Context, tx *sql.Tx) ([]models.TopSellingProduct, error) {
	const query = `
		SELECT
			ti.product_id,
			COALESCE(p.name, ti.product_name_snapshot) AS product_name,
			SUM(ti.quantity)::BIGINT AS quantity_sold,
			SUM(ti.subtotal)::BIGINT AS revenue
		FROM transaction_items ti
		JOIN transactions t ON t.id = ti.transaction_id
		LEFT JOIN products p ON p.id = ti.product_id
		WHERE t.payment_status = 'paid'
		GROUP BY ti.product_id, COALESCE(p.name, ti.product_name_snapshot)
		ORDER BY quantity_sold DESC, revenue DESC, LOWER(COALESCE(p.name, ti.product_name_snapshot)), product_name
		LIMIT 5
	`

	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query top selling products: %w", err)
	}
	defer rows.Close()

	products := make([]models.TopSellingProduct, 0, 5)
	for rows.Next() {
		var product models.TopSellingProduct
		if err := rows.Scan(&product.ProductID, &product.ProductName, &product.QuantitySold, &product.Revenue); err != nil {
			return nil, fmt.Errorf("scan top selling product: %w", err)
		}
		products = append(products, product)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate top selling products: %w", err)
	}
	return products, nil
}
