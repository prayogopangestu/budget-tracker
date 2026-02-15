package service

import (
	"errors"
	"fmt"
	"time"

	"backend-budget-tracker/internal/domain/entity"
	"backend-budget-tracker/internal/domain/repository"
	"backend-budget-tracker/internal/domain/valueobject"
	"github.com/google/uuid"
)

var (
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrBudgetExceeded    = errors.New("budget exceeded")
)

// TransactionService handles business logic for transactions
type TransactionService struct {
	transactionRepo repository.TransactionRepository
	budgetRepo      repository.BudgetRepository
	categoryRepo    repository.CategoryRepository
}

// NewTransactionService creates a new transaction service
func NewTransactionService(
	transactionRepo repository.TransactionRepository,
	budgetRepo repository.BudgetRepository,
	categoryRepo repository.CategoryRepository,
) *TransactionService {
	return &TransactionService{
		transactionRepo: transactionRepo,
		budgetRepo:      budgetRepo,
		categoryRepo:    categoryRepo,
	}
}

// ValidateTransaction validates a transaction before saving
func (s *TransactionService) ValidateTransaction(transaction *entity.Transaction) error {
	// Validate amount
	if transaction.Amount.IsZero() || transaction.Amount.IsNegative() {
		return fmt.Errorf("transaction amount must be positive")
	}

	// Validate category exists
	category, err := s.categoryRepo.FindByID(transaction.CategoryID)
	if err != nil {
		return fmt.Errorf("category not found: %w", err)
	}

	// Validate transaction type matches category type
	if transaction.Type != category.Type {
		return fmt.Errorf("transaction type %s does not match category type %s",
			transaction.Type, category.Type)
	}

	return nil
}

// CheckBudgetLimit checks if adding a transaction would exceed budget limits
func (s *TransactionService) CheckBudgetLimit(transaction *entity.Transaction) error {
	// Only check for expense transactions
	if transaction.Type != valueobject.TransactionTypeExpense {
		return nil
	}

	// Get active budgets for the user
	budgets, err := s.budgetRepo.FindActiveByUserID(transaction.UserID)
	if err != nil {
		return fmt.Errorf("failed to get budgets: %w", err)
	}

	// Check each active budget
	for _, budget := range budgets {
		// Filter budgets for this category or all categories
		if budget.CategoryID != uuid.Nil && budget.CategoryID != transaction.CategoryID {
			continue
		}

		// Get current spending for this budget period
		transactions, err := s.transactionRepo.FindByUserIDAndDateRange(
			transaction.UserID,
			budget.PeriodStart,
			budget.PeriodEnd,
			0, // no limit
			0, // no offset
		)
		if err != nil {
			return fmt.Errorf("failed to get spending: %w", err)
		}

		// Calculate current spending
		var spending valueobject.Money
		for _, t := range transactions {
			if t.Type == valueobject.TransactionTypeExpense &&
				(budget.CategoryID == uuid.Nil || t.CategoryID == budget.CategoryID) {
				spending = spending.Add(t.Amount)
			}
		}

		// Check if adding this transaction would exceed the budget
		totalSpending := spending.Add(transaction.Amount)
		if totalSpending.GreaterThan(budget.Amount) {
			return fmt.Errorf("%w: budget %s limit exceeded", ErrBudgetExceeded, budget.Name)
		}
	}

	return nil
}

// CalculateBalance calculates the user's current balance
func (s *TransactionService) CalculateBalance(userID uuid.UUID, startDate, endDate time.Time) (*valueobject.Money, error) {
	summary, err := s.transactionRepo.GetSummary(userID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get summary: %w", err)
	}

	return &summary.Balance, nil
}

// GetCategorySpending gets total spending for a category
func (s *TransactionService) GetCategorySpending(userID, categoryID uuid.UUID, startDate, endDate time.Time) (*valueobject.Money, error) {
	transactions, err := s.transactionRepo.FindByCategoryID(categoryID, 0, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get category transactions: %w", err)
	}

	var total valueobject.Money
	for _, t := range transactions {
		if t.UserID == userID && t.TransactionDate.After(startDate) && t.TransactionDate.Before(endDate) {
			total = total.Add(t.Amount)
		}
	}

	return &total, nil
}

// GetMonthlySpending gets total spending for a specific month
func (s *TransactionService) GetMonthlySpending(userID uuid.UUID, year, month int) (*valueobject.Money, error) {
	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	endDate := startDate.AddDate(0, 1, 0)

	summary, err := s.transactionRepo.GetSummary(userID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get monthly summary: %w", err)
	}

	return &summary.TotalExpense, nil
}

// GetMonthlyIncome gets total income for a specific month
func (s *TransactionService) GetMonthlyIncome(userID uuid.UUID, year, month int) (*valueobject.Money, error) {
	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	endDate := startDate.AddDate(0, 1, 0)

	summary, err := s.transactionRepo.GetSummary(userID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get monthly summary: %w", err)
	}

	return &summary.TotalIncome, nil
}

// GetBudgetProgress calculates the progress of budgets using repository method
func (s *TransactionService) GetBudgetProgress(userID uuid.UUID) ([]*repository.BudgetProgress, error) {
	return s.budgetRepo.GetAllProgress(userID)
}
