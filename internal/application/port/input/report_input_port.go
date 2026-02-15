package input

import (
	"context"

	"github.com/google/uuid"
)

// ReportInputPort defines the interface for report use cases
type ReportInputPort interface {
	// GetMonthlyReport retrieves a monthly report
	GetMonthlyReport(ctx context.Context, userID uuid.UUID, year, month int) (*MonthlyReportResponse, error)

	// GetYearlyReport retrieves a yearly report
	GetYearlyReport(ctx context.Context, userID uuid.UUID, year int) (*YearlyReportResponse, error)

	// GetCategoryBreakdown retrieves a category breakdown report
	GetCategoryBreakdown(ctx context.Context, userID uuid.UUID, req CategoryBreakdownRequest) (*CategoryBreakdownResponse, error)

	// GetTrends retrieves trends data
	GetTrends(ctx context.Context, userID uuid.UUID, req TrendsRequest) (*TrendsResponse, error)
}

// CategoryBreakdownRequest represents a category breakdown request
type CategoryBreakdownRequest struct {
	StartDate string `json:"start_date" validate:"required,datetime=2006-01-02"`
	EndDate   string `json:"end_date" validate:"required,datetime=2006-01-02"`
	Type      string `json:"type" validate:"omitempty,oneof=income expense"`
}

// TrendsRequest represents a trends request
type TrendsRequest struct {
	Period string `json:"period" validate:"required,oneof=monthly quarterly yearly"`
	Count  int    `json:"count" validate:"min=1,max=12"`
}

// MonthlyReportResponse represents a monthly report response
type MonthlyReportResponse struct {
	Year              int                      `json:"year"`
	Month             int                      `json:"month"`
	TotalIncome       float64                  `json:"total_income"`
	TotalExpense      float64                  `json:"total_expense"`
	Balance           float64                  `json:"balance"`
	TransactionCount  int                      `json:"transaction_count"`
	CategoryBreakdown []*CategoryBreakdownItem `json:"category_breakdown"`
	DailyBreakdown    []*DailyBreakdownItem    `json:"daily_breakdown"`
}

// YearlyReportResponse represents a yearly report response
type YearlyReportResponse struct {
	Year              int                      `json:"year"`
	TotalIncome       float64                  `json:"total_income"`
	TotalExpense      float64                  `json:"total_expense"`
	Balance           float64                  `json:"balance"`
	TransactionCount  int                      `json:"transaction_count"`
	MonthlyBreakdown  []*MonthlyBreakdownItem  `json:"monthly_breakdown"`
	CategoryBreakdown []*CategoryBreakdownItem `json:"category_breakdown"`
}

// CategoryBreakdownResponse represents a category breakdown response
type CategoryBreakdownResponse struct {
	StartDate   string                   `json:"start_date"`
	EndDate     string                   `json:"end_date"`
	TotalAmount float64                  `json:"total_amount"`
	Categories  []*CategoryBreakdownItem `json:"categories"`
}

// TrendsResponse represents a trends response
type TrendsResponse struct {
	Period string       `json:"period"`
	Trends []*TrendItem `json:"trends"`
}

// CategoryBreakdownItem represents a category breakdown item
type CategoryBreakdownItem struct {
	CategoryID   uuid.UUID `json:"category_id"`
	CategoryName string    `json:"category_name"`
	Type         string    `json:"type"`
	Amount       float64   `json:"amount"`
	Percentage   float64   `json:"percentage"`
	Count        int       `json:"count"`
}

// DailyBreakdownItem represents a daily breakdown item
type DailyBreakdownItem struct {
	Date    string  `json:"date"`
	Income  float64 `json:"income"`
	Expense float64 `json:"expense"`
	Balance float64 `json:"balance"`
}

// MonthlyBreakdownItem represents a monthly breakdown item
type MonthlyBreakdownItem struct {
	Month     int     `json:"month"`
	MonthName string  `json:"month_name"`
	Income    float64 `json:"income"`
	Expense   float64 `json:"expense"`
	Balance   float64 `json:"balance"`
	Count     int     `json:"count"`
}

// TrendItem represents a trend item
type TrendItem struct {
	Period  string  `json:"period"`
	Income  float64 `json:"income"`
	Expense float64 `json:"expense"`
	Balance float64 `json:"balance"`
}
