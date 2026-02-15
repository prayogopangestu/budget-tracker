package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"backend-budget-tracker/internal/application/port/input"
	"backend-budget-tracker/internal/domain/repository"
	"github.com/google/uuid"
)

var (
	ErrInvalidPeriod = errors.New("invalid period")
)

// ReportUseCase implements the report generation business logic
type ReportUseCase struct {
	transactionRepo repository.TransactionRepository
	categoryRepo    repository.CategoryRepository
}

// NewReportUseCase creates a new report use case
func NewReportUseCase(
	transactionRepo repository.TransactionRepository,
	categoryRepo repository.CategoryRepository,
) *ReportUseCase {
	return &ReportUseCase{
		transactionRepo: transactionRepo,
		categoryRepo:    categoryRepo,
	}
}

// GetMonthlyReport retrieves a monthly report
func (uc *ReportUseCase) GetMonthlyReport(ctx context.Context, userID uuid.UUID, year, month int) (*input.MonthlyReportResponse, error) {
	// Validate date
	if year < 2000 || year > 2100 || month < 1 || month > 12 {
		return nil, ErrInvalidDate
	}

	// Get date range for the month
	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	endDate := startDate.AddDate(0, 1, 0)

	// Get summary
	summary, err := uc.transactionRepo.GetSummary(userID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get summary: %w", err)
	}

	// Get category breakdown
	categorySummaries, err := uc.transactionRepo.GetCategorySummary(userID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get category summary: %w", err)
	}

	// Build category breakdown items
	categoryBreakdown := make([]*input.CategoryBreakdownItem, len(categorySummaries))
	for i, cs := range categorySummaries {
		category, _ := uc.categoryRepo.FindByID(cs.CategoryID)
		categoryName := ""
		if category != nil {
			categoryName = category.Name
		}

		percentage := 0.0
		if summary.TotalExpense.Amount() > 0 {
			percentage = (cs.TotalAmount.Amount() / summary.TotalExpense.Amount()) * 100
		}

		categoryBreakdown[i] = &input.CategoryBreakdownItem{
			CategoryID:   cs.CategoryID,
			CategoryName: categoryName,
			Type:         string(cs.Type),
			Amount:       cs.TotalAmount.Amount(),
			Percentage:   percentage,
			Count:        cs.Count,
		}
	}

	// Build daily breakdown
	dailyBreakdown := uc.buildDailyBreakdown(userID, startDate, endDate)

	return &input.MonthlyReportResponse{
		Year:              year,
		Month:             month,
		TotalIncome:       summary.TotalIncome.Amount(),
		TotalExpense:      summary.TotalExpense.Amount(),
		Balance:           summary.Balance.Amount(),
		TransactionCount:  summary.Count,
		CategoryBreakdown: categoryBreakdown,
		DailyBreakdown:    dailyBreakdown,
	}, nil
}

// GetYearlyReport retrieves a yearly report
func (uc *ReportUseCase) GetYearlyReport(ctx context.Context, userID uuid.UUID, year int) (*input.YearlyReportResponse, error) {
	// Validate date
	if year < 2000 || year > 2100 {
		return nil, ErrInvalidDate
	}

	// Get date range for the year
	startDate := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(year+1, 1, 1, 0, 0, 0, 0, time.UTC)

	// Get summary
	summary, err := uc.transactionRepo.GetSummary(userID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get summary: %w", err)
	}

	// Build monthly breakdown
	monthlyBreakdown := make([]*input.MonthlyBreakdownItem, 12)
	for month := 1; month <= 12; month++ {
		monthStart := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
		monthEnd := monthStart.AddDate(0, 1, 0)

		monthSummary, err := uc.transactionRepo.GetSummary(userID, monthStart, monthEnd)
		if err != nil {
			continue
		}

		monthlyBreakdown[month-1] = &input.MonthlyBreakdownItem{
			Month:     month,
			MonthName: monthStart.Format("January"),
			Income:    monthSummary.TotalIncome.Amount(),
			Expense:   monthSummary.TotalExpense.Amount(),
			Balance:   monthSummary.Balance.Amount(),
			Count:     monthSummary.Count,
		}
	}

	// Get category breakdown for the year
	categorySummaries, err := uc.transactionRepo.GetCategorySummary(userID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get category summary: %w", err)
	}

	// Build category breakdown items
	categoryBreakdown := make([]*input.CategoryBreakdownItem, len(categorySummaries))
	for i, cs := range categorySummaries {
		category, _ := uc.categoryRepo.FindByID(cs.CategoryID)
		categoryName := ""
		if category != nil {
			categoryName = category.Name
		}

		percentage := 0.0
		if summary.TotalExpense.Amount() > 0 {
			percentage = (cs.TotalAmount.Amount() / summary.TotalExpense.Amount()) * 100
		}

		categoryBreakdown[i] = &input.CategoryBreakdownItem{
			CategoryID:   cs.CategoryID,
			CategoryName: categoryName,
			Type:         string(cs.Type),
			Amount:       cs.TotalAmount.Amount(),
			Percentage:   percentage,
			Count:        cs.Count,
		}
	}

	return &input.YearlyReportResponse{
		Year:              year,
		TotalIncome:       summary.TotalIncome.Amount(),
		TotalExpense:      summary.TotalExpense.Amount(),
		Balance:           summary.Balance.Amount(),
		TransactionCount:  summary.Count,
		MonthlyBreakdown:  monthlyBreakdown,
		CategoryBreakdown: categoryBreakdown,
	}, nil
}

// GetCategoryBreakdown retrieves a category breakdown report
func (uc *ReportUseCase) GetCategoryBreakdown(ctx context.Context, userID uuid.UUID, req input.CategoryBreakdownRequest) (*input.CategoryBreakdownResponse, error) {
	// Parse dates
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return nil, ErrInvalidDate
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return nil, ErrInvalidDate
	}

	// Get category summary
	categorySummaries, err := uc.transactionRepo.GetCategorySummary(userID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get category summary: %w", err)
	}

	// Calculate total
	var total float64
	for _, cs := range categorySummaries {
		if req.Type == "" || string(cs.Type) == req.Type {
			total += cs.TotalAmount.Amount()
		}
	}

	// Build category breakdown items
	categories := make([]*input.CategoryBreakdownItem, 0)
	for _, cs := range categorySummaries {
		if req.Type != "" && string(cs.Type) != req.Type {
			continue
		}

		category, _ := uc.categoryRepo.FindByID(cs.CategoryID)
		categoryName := ""
		if category != nil {
			categoryName = category.Name
		}

		percentage := 0.0
		if total > 0 {
			percentage = (cs.TotalAmount.Amount() / total) * 100
		}

		categories = append(categories, &input.CategoryBreakdownItem{
			CategoryID:   cs.CategoryID,
			CategoryName: categoryName,
			Type:         string(cs.Type),
			Amount:       cs.TotalAmount.Amount(),
			Percentage:   percentage,
			Count:        cs.Count,
		})
	}

	return &input.CategoryBreakdownResponse{
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
		TotalAmount: total,
		Categories:  categories,
	}, nil
}

// GetTrends retrieves trends data
func (uc *ReportUseCase) GetTrends(ctx context.Context, userID uuid.UUID, req input.TrendsRequest) (*input.TrendsResponse, error) {
	// Validate period
	if req.Period != "monthly" && req.Period != "quarterly" && req.Period != "yearly" {
		return nil, ErrInvalidPeriod
	}

	// Set default count
	if req.Count == 0 {
		req.Count = 6
	}

	var trends []*input.TrendItem

	switch req.Period {
	case "monthly":
		for i := req.Count - 1; i >= 0; i-- {
			date := time.Now().AddDate(0, -i, 0)
			startDate := time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, time.UTC)
			endDate := startDate.AddDate(0, 1, 0)

			summary, err := uc.transactionRepo.GetSummary(userID, startDate, endDate)
			if err != nil {
				continue
			}

			trends = append(trends, &input.TrendItem{
				Period:  startDate.Format("2006-01"),
				Income:  summary.TotalIncome.Amount(),
				Expense: summary.TotalExpense.Amount(),
				Balance: summary.Balance.Amount(),
			})
		}
	case "quarterly":
		for i := req.Count - 1; i >= 0; i-- {
			quarter := int((time.Now().Month() - 1) / 3)
			year := time.Now().Year() - i/4
			quarter = (quarter - i%4 + 4) % 4

			startMonth := time.Month(quarter*3 + 1)
			startDate := time.Date(year, startMonth, 1, 0, 0, 0, 0, time.UTC)
			endDate := startDate.AddDate(0, 3, 0)

			summary, err := uc.transactionRepo.GetSummary(userID, startDate, endDate)
			if err != nil {
				continue
			}

			trends = append(trends, &input.TrendItem{
				Period:  fmt.Sprintf("%d-Q%d", year, quarter+1),
				Income:  summary.TotalIncome.Amount(),
				Expense: summary.TotalExpense.Amount(),
				Balance: summary.Balance.Amount(),
			})
		}
	case "yearly":
		for i := req.Count - 1; i >= 0; i-- {
			year := time.Now().Year() - i
			startDate := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
			endDate := time.Date(year+1, 1, 1, 0, 0, 0, 0, time.UTC)

			summary, err := uc.transactionRepo.GetSummary(userID, startDate, endDate)
			if err != nil {
				continue
			}

			trends = append(trends, &input.TrendItem{
				Period:  fmt.Sprintf("%d", year),
				Income:  summary.TotalIncome.Amount(),
				Expense: summary.TotalExpense.Amount(),
				Balance: summary.Balance.Amount(),
			})
		}
	}

	return &input.TrendsResponse{
		Period: req.Period,
		Trends: trends,
	}, nil
}

// buildDailyBreakdown builds daily breakdown for a month
func (uc *ReportUseCase) buildDailyBreakdown(userID uuid.UUID, startDate, endDate time.Time) []*input.DailyBreakdownItem {
	dailyBreakdown := make([]*input.DailyBreakdownItem, 0)

	for date := startDate; date.Before(endDate); date = date.AddDate(0, 0, 1) {
		dayStart := date
		dayEnd := date.AddDate(0, 0, 1)

		summary, err := uc.transactionRepo.GetSummary(userID, dayStart, dayEnd)
		if err != nil {
			continue
		}

		dailyBreakdown = append(dailyBreakdown, &input.DailyBreakdownItem{
			Date:    date.Format("2006-01-02"),
			Income:  summary.TotalIncome.Amount(),
			Expense: summary.TotalExpense.Amount(),
			Balance: summary.Balance.Amount(),
		})
	}

	return dailyBreakdown
}
