package types

// AnalyticsSummary represents aggregated transaction data for reporting
type AnalyticsSummary struct {
	DateRange         string
	TotalIncome       int64 // cents
	TotalExpenses     int64 // cents
	NetAmount         int64 // cents
	TransactionCount  int
	CategoryBreakdown []CategorySpending
}

// CategorySpending represents spending breakdown by category
type CategorySpending struct {
	CategoryName     string
	Amount           int64 // cents
	Percentage       float64
	TransactionCount int
}
