package models

// AnalyticsPeriod contains paid-sales metrics for a fixed reporting window.
// Revenue is stored and returned as whole Rupiah.
type AnalyticsPeriod struct {
	Revenue      int64 `json:"revenue"`
	Transactions int64 `json:"transactions"`
}

type AnalyticsPeriods struct {
	Today     AnalyticsPeriod `json:"today"`
	ThisWeek  AnalyticsPeriod `json:"this_week"`
	ThisMonth AnalyticsPeriod `json:"this_month"`
}

type TopSellingProduct struct {
	ProductID    *int64 `json:"product_id"`
	ProductName  string `json:"product_name"`
	QuantitySold int64  `json:"quantity_sold"`
	Revenue      int64  `json:"revenue"`
}

type DailyRevenue struct {
	Date    string `json:"date"`
	Revenue int64  `json:"revenue"`
}

// AnalyticsSummary is the owner/admin dashboard projection. All monetary
// fields use int64 so values never pass through floating-point arithmetic.
type AnalyticsSummary struct {
	TotalRevenue       int64               `json:"total_revenue"`
	TotalTransactions  int64               `json:"total_transactions"`
	Periods            AnalyticsPeriods    `json:"periods"`
	RevenueLast7Days   []DailyRevenue      `json:"revenue_last_7_days"`
	TopSellingProducts []TopSellingProduct `json:"top_selling_products"`
}
