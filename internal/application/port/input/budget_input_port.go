package input

import (
	"context"

	"github.com/google/uuid"
)

// BudgetInputPort defines the interface for budget use cases
type BudgetInputPort interface {
	// CreateBudget creates a new budget
	CreateBudget(ctx context.Context, userID uuid.UUID, req CreateBudgetRequest) (*BudgetResponse, error)

	// GetBudget retrieves a budget by ID
	GetBudget(ctx context.Context, userID, budgetID uuid.UUID) (*BudgetResponse, error)

	// ListBudgets retrieves a list of budgets for a user
	ListBudgets(ctx context.Context, userID uuid.UUID, req ListBudgetsRequest) (*ListBudgetsResponse, error)

	// UpdateBudget updates a budget
	UpdateBudget(ctx context.Context, userID, budgetID uuid.UUID, req UpdateBudgetRequest) (*BudgetResponse, error)

	// DeleteBudget deletes a budget
	DeleteBudget(ctx context.Context, userID, budgetID uuid.UUID) error

	// GetBudgetProgress retrieves the progress of budgets
	GetBudgetProgress(ctx context.Context, userID uuid.UUID) ([]*BudgetProgressResponse, error)
}

// CreateBudgetRequest represents a create budget request
type CreateBudgetRequest struct {
	CategoryID  *uuid.UUID `json:"category_id,omitempty" validate:"omitempty"`
	Name        string     `json:"name" validate:"required,min=1,max=100"`
	Amount      float64    `json:"amount" validate:"required,gt=0"`
	PeriodStart string     `json:"period_start" validate:"required,datetime=2006-01-02"`
	PeriodEnd   string     `json:"period_end" validate:"required,datetime=2006-01-02"`
}

// UpdateBudgetRequest represents an update budget request
type UpdateBudgetRequest struct {
	Name        *string  `json:"name,omitempty" validate:"omitempty,min=1,max=100"`
	Amount      *float64 `json:"amount,omitempty" validate:"omitempty,gt=0"`
	PeriodStart *string  `json:"period_start,omitempty" validate:"omitempty,datetime=2006-01-02"`
	PeriodEnd   *string  `json:"period_end,omitempty" validate:"omitempty,datetime=2006-01-02"`
}

// ListBudgetsRequest represents a list budgets request
type ListBudgetsRequest struct {
	Page       int        `json:"page" validate:"min=1"`
	PageSize   int        `json:"page_size" validate:"min=1,max=100"`
	CategoryID *uuid.UUID `json:"category_id,omitempty"`
}

// BudgetResponse represents a budget response
type BudgetResponse struct {
	ID          uuid.UUID  `json:"id"`
	UserID      uuid.UUID  `json:"user_id"`
	CategoryID  *uuid.UUID `json:"category_id"`
	Name        string     `json:"name"`
	Amount      float64    `json:"amount"`
	Currency    string     `json:"currency"`
	PeriodStart string     `json:"period_start"`
	PeriodEnd   string     `json:"period_end"`
	IsActive    bool       `json:"is_active"`
	CreatedAt   string     `json:"created_at"`
	UpdatedAt   string     `json:"updated_at"`
}

// ListBudgetsResponse represents a list budgets response
type ListBudgetsResponse struct {
	Budgets    []*BudgetResponse `json:"budgets"`
	Total      int64             `json:"total"`
	Page       int               `json:"page"`
	PageSize   int               `json:"page_size"`
	TotalPages int               `json:"total_pages"`
}

// BudgetProgressResponse represents a budget progress response
type BudgetProgressResponse struct {
	BudgetID     uuid.UUID  `json:"budget_id"`
	BudgetName   string     `json:"budget_name"`
	CategoryID   *uuid.UUID `json:"category_id"`
	CategoryName string     `json:"category_name"`
	Amount       float64    `json:"amount"`
	Spent        float64    `json:"spent"`
	Remaining    float64    `json:"remaining"`
	Percentage   float64    `json:"percentage"`
	IsExceeded   bool       `json:"is_exceeded"`
	PeriodStart  string     `json:"period_start"`
	PeriodEnd    string     `json:"period_end"`
}
