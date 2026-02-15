package repository

import (
	"time"

	"backend-budget-tracker/internal/domain/entity"
	"backend-budget-tracker/internal/domain/valueobject"
	"github.com/google/uuid"
)

// TransactionRepository defines the interface for transaction data operations
type TransactionRepository interface {
	// Create creates a new transaction
	Create(transaction *entity.Transaction) error

	// FindByID finds a transaction by ID
	FindByID(id uuid.UUID) (*entity.Transaction, error)

	// FindByUserID finds all transactions for a user
	FindByUserID(userID uuid.UUID, limit, offset int) ([]*entity.Transaction, error)

	// FindByUserIDAndDateRange finds transactions for a user within a date range
	FindByUserIDAndDateRange(userID uuid.UUID, startDate, endDate time.Time, limit, offset int) ([]*entity.Transaction, error)

	// FindByCategoryID finds transactions for a category
	FindByCategoryID(categoryID uuid.UUID, limit, offset int) ([]*entity.Transaction, error)

	// FindByUserIDAndType finds transactions for a user by type
	FindByUserIDAndType(userID uuid.UUID, transactionType valueobject.TransactionType, limit, offset int) ([]*entity.Transaction, error)

	// Update updates a transaction
	Update(transaction *entity.Transaction) error

	// Delete deletes a transaction
	Delete(id uuid.UUID) error

	// GetSummary returns a summary of transactions for a user
	GetSummary(userID uuid.UUID, startDate, endDate time.Time) (*TransactionSummary, error)

	// GetCategorySummary returns a summary by category for a user
	GetCategorySummary(userID uuid.UUID, startDate, endDate time.Time) ([]*CategorySummary, error)
}

// TransactionSummary represents a summary of transactions
type TransactionSummary struct {
	TotalIncome  valueobject.Money
	TotalExpense valueobject.Money
	Balance      valueobject.Money
	Count        int
}

// CategorySummary represents a summary by category
type CategorySummary struct {
	CategoryID   uuid.UUID
	CategoryName string
	Type         valueobject.TransactionType
	TotalAmount  valueobject.Money
	Count        int
}
