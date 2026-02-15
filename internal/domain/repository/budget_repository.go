package repository

import (
	"time"

	"backend-budget-tracker/internal/domain/entity"
	"backend-budget-tracker/internal/domain/valueobject"
	"github.com/google/uuid"
)

// BudgetRepository defines the interface for budget data operations
type BudgetRepository interface {
	// Create creates a new budget
	Create(budget *entity.Budget) error

	// FindByID finds a budget by ID
	FindByID(id uuid.UUID) (*entity.Budget, error)

	// FindByUserID finds all budgets for a user
	FindByUserID(userID uuid.UUID) ([]*entity.Budget, error)

	// FindActiveByUserID finds active budgets for a user
	FindActiveByUserID(userID uuid.UUID) ([]*entity.Budget, error)

	// FindByUserIDAndCategory finds a budget for a user and category
	FindByUserIDAndCategory(userID, categoryID uuid.UUID) (*entity.Budget, error)

	// Update updates a budget
	Update(budget *entity.Budget) error

	// Delete deletes a budget
	Delete(id uuid.UUID) error

	// GetProgress returns the progress of a budget
	GetProgress(budgetID uuid.UUID) (*BudgetProgress, error)

	// GetAllProgress returns the progress of all budgets for a user
	GetAllProgress(userID uuid.UUID) ([]*BudgetProgress, error)
}

// BudgetProgress represents the progress of a budget
type BudgetProgress struct {
	BudgetID     uuid.UUID
	BudgetName   string
	CategoryID   uuid.UUID
	CategoryName string
	BudgetAmount valueobject.Money
	SpentAmount  valueobject.Money
	Remaining    valueobject.Money
	Percentage   float64
	IsExceeded   bool
	PeriodStart  time.Time
	PeriodEnd    time.Time
}
