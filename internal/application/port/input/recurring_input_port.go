package input

import (
	"context"

	"github.com/google/uuid"
)

// RecurringInputPort defines the interface for recurring transaction use cases
type RecurringInputPort interface {
	// CreateRecurringTransaction creates a new recurring transaction
	CreateRecurringTransaction(ctx context.Context, userID uuid.UUID, req CreateRecurringTransactionRequest) (*RecurringTransactionResponse, error)

	// GetRecurringTransaction retrieves a recurring transaction by ID
	GetRecurringTransaction(ctx context.Context, userID, recurringID uuid.UUID) (*RecurringTransactionResponse, error)

	// ListRecurringTransactions retrieves a list of recurring transactions for a user
	ListRecurringTransactions(ctx context.Context, userID uuid.UUID, req ListRecurringTransactionsRequest) (*ListRecurringTransactionsResponse, error)

	// UpdateRecurringTransaction updates a recurring transaction
	UpdateRecurringTransaction(ctx context.Context, userID, recurringID uuid.UUID, req UpdateRecurringTransactionRequest) (*RecurringTransactionResponse, error)

	// DeleteRecurringTransaction deletes a recurring transaction
	DeleteRecurringTransaction(ctx context.Context, userID, recurringID uuid.UUID) error

	// SkipNextOccurrence skips the next occurrence of a recurring transaction
	SkipNextOccurrence(ctx context.Context, userID, recurringID uuid.UUID) (*RecurringTransactionResponse, error)

	// ProcessDueTransactions processes all due recurring transactions
	ProcessDueTransactions(ctx context.Context) error
}

// CreateRecurringTransactionRequest represents a create recurring transaction request
type CreateRecurringTransactionRequest struct {
	CategoryID uuid.UUID `json:"category_id" validate:"required"`
	Name       string    `json:"name" validate:"required,min=1,max=100"`
	Amount     float64   `json:"amount" validate:"required,gt=0"`
	Type       string    `json:"type" validate:"required,oneof=income expense"`
	Frequency  string    `json:"frequency" validate:"required,oneof=daily weekly biweekly monthly quarterly yearly"`
	StartDate  string    `json:"start_date" validate:"required,datetime=2006-01-02"`
}

// UpdateRecurringTransactionRequest represents an update recurring transaction request
type UpdateRecurringTransactionRequest struct {
	CategoryID *uuid.UUID `json:"category_id,omitempty"`
	Name       *string    `json:"name,omitempty" validate:"omitempty,min=1,max=100"`
	Amount     *float64   `json:"amount,omitempty" validate:"omitempty,gt=0"`
	Frequency  *string    `json:"frequency,omitempty" validate:"omitempty,oneof=daily weekly biweekly monthly quarterly yearly"`
	Active     *bool      `json:"active,omitempty"`
}

// ListRecurringTransactionsRequest represents a list recurring transactions request
type ListRecurringTransactionsRequest struct {
	Page     int    `json:"page" validate:"min=1"`
	PageSize int    `json:"page_size" validate:"min=1,max=100"`
	Type     string `json:"type,omitempty" validate:"omitempty,oneof=income expense"`
	Active   *bool  `json:"active,omitempty"`
}

// RecurringTransactionResponse represents a recurring transaction response
type RecurringTransactionResponse struct {
	ID             uuid.UUID `json:"id"`
	UserID         uuid.UUID `json:"user_id"`
	CategoryID     uuid.UUID `json:"category_id"`
	CategoryName   string    `json:"category_name"`
	Name           string    `json:"name"`
	Amount         float64   `json:"amount"`
	Currency       string    `json:"currency"`
	Type           string    `json:"type"`
	Frequency      string    `json:"frequency"`
	NextOccurrence string    `json:"next_occurrence"`
	Active         bool      `json:"active"`
	CreatedAt      string    `json:"created_at"`
	UpdatedAt      string    `json:"updated_at"`
}

// ListRecurringTransactionsResponse represents a list recurring transactions response
type ListRecurringTransactionsResponse struct {
	RecurringTransactions []*RecurringTransactionResponse `json:"recurring_transactions"`
	Total                 int64                           `json:"total"`
	Page                  int                             `json:"page"`
	PageSize              int                             `json:"page_size"`
	TotalPages            int                             `json:"total_pages"`
}
