package response

import "github.com/google/uuid"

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
