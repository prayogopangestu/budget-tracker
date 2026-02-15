package request

import "github.com/google/uuid"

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
