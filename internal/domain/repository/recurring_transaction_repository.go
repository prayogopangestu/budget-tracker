package repository

import (
	"backend-budget-tracker/internal/domain/entity"
	"github.com/google/uuid"
)

// RecurringTransactionRepository defines the interface for recurring transaction data operations
type RecurringTransactionRepository interface {
	// Create creates a new recurring transaction
	Create(recurring *entity.RecurringTransaction) error

	// FindByID finds a recurring transaction by ID
	FindByID(id uuid.UUID) (*entity.RecurringTransaction, error)

	// FindByUserID finds all recurring transactions for a user
	FindByUserID(userID uuid.UUID) ([]*entity.RecurringTransaction, error)

	// FindActiveByUserID finds active recurring transactions for a user
	FindActiveByUserID(userID uuid.UUID) ([]*entity.RecurringTransaction, error)

	// FindDue finds recurring transactions that are due
	FindDue() ([]*entity.RecurringTransaction, error)

	// Update updates a recurring transaction
	Update(recurring *entity.RecurringTransaction) error

	// Delete deletes a recurring transaction
	Delete(id uuid.UUID) error
}
