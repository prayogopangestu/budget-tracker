package input

import (
	"context"

	"github.com/google/uuid"
)

// TransactionInputPort defines the interface for transaction use cases
type TransactionInputPort interface {
	// CreateTransaction creates a new transaction
	CreateTransaction(ctx context.Context, userID uuid.UUID, req CreateTransactionRequest) (*TransactionResponse, error)

	// GetTransaction retrieves a transaction by ID
	GetTransaction(ctx context.Context, userID, transactionID uuid.UUID) (*TransactionResponse, error)

	// ListTransactions retrieves a list of transactions for a user
	ListTransactions(ctx context.Context, userID uuid.UUID, req ListTransactionsRequest) (*ListTransactionsResponse, error)

	// UpdateTransaction updates a transaction
	UpdateTransaction(ctx context.Context, userID, transactionID uuid.UUID, req UpdateTransactionRequest) (*TransactionResponse, error)

	// DeleteTransaction deletes a transaction
	DeleteTransaction(ctx context.Context, userID, transactionID uuid.UUID) error

	// GetSummary retrieves a summary of transactions
	GetSummary(ctx context.Context, userID uuid.UUID, req GetSummaryRequest) (*TransactionSummaryResponse, error)
}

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

// TransactionResponse represents a transaction response
type TransactionResponse struct {
	ID              uuid.UUID `json:"id"`
	UserID          uuid.UUID `json:"user_id"`
	CategoryID      uuid.UUID `json:"category_id"`
	CategoryName    string    `json:"category_name"`
	Amount          float64   `json:"amount"`
	Currency        string    `json:"currency"`
	Type            string    `json:"type"`
	Description     string    `json:"description"`
	TransactionDate string    `json:"transaction_date"`
	CreatedAt       string    `json:"created_at"`
	UpdatedAt       string    `json:"updated_at"`
}

// ListTransactionsResponse represents a list transactions response
type ListTransactionsResponse struct {
	Transactions []*TransactionResponse `json:"transactions"`
	Total        int64                  `json:"total"`
	Page         int                    `json:"page"`
	PageSize     int                    `json:"page_size"`
	TotalPages   int                    `json:"total_pages"`
}

// TransactionSummaryResponse represents a transaction summary response
type TransactionSummaryResponse struct {
	TotalIncome  float64 `json:"total_income"`
	TotalExpense float64 `json:"total_expense"`
	Balance      float64 `json:"balance"`
	Count        int     `json:"count"`
}
