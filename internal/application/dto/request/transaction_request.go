package request

import "github.com/google/uuid"

// CreateTransactionRequest represents a create transaction request
type CreateTransactionRequest struct {
	CategoryID      uuid.UUID `json:"category_id" validate:"required"`
	Amount          float64   `json:"amount" validate:"required,gt=0"`
	Type            string    `json:"type" validate:"required,oneof=income expense"`
	Description     string    `json:"description" validate:"omitempty,max=500"`
	TransactionDate string    `json:"transaction_date" validate:"required,datetime=2006-01-02"`
}

// UpdateTransactionRequest represents an update transaction request
type UpdateTransactionRequest struct {
	CategoryID      *uuid.UUID `json:"category_id,omitempty"`
	Amount          *float64   `json:"amount,omitempty" validate:"omitempty,gt=0"`
	Description     *string    `json:"description,omitempty" validate:"omitempty,max=500"`
	TransactionDate *string    `json:"transaction_date,omitempty" validate:"omitempty,datetime=2006-01-02"`
}

// ListTransactionsRequest represents a list transactions request
type ListTransactionsRequest struct {
	Page       int        `json:"page" validate:"min=1"`
	PageSize   int        `json:"page_size" validate:"min=1,max=100"`
	CategoryID *uuid.UUID `json:"category_id,omitempty"`
	Type       *string    `json:"type,omitempty" validate:"omitempty,oneof=income expense"`
	StartDate  *string    `json:"start_date,omitempty" validate:"omitempty,datetime=2006-01-02"`
	EndDate    *string    `json:"end_date,omitempty" validate:"omitempty,datetime=2006-01-02"`
	Search     string     `json:"search,omitempty"`
}

// GetSummaryRequest represents a get summary request
type GetSummaryRequest struct {
	StartDate string `json:"start_date" validate:"required,datetime=2006-01-02"`
	EndDate   string `json:"end_date" validate:"required,datetime=2006-01-02"`
}
