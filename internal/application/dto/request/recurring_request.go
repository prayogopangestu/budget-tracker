package request

import "github.com/google/uuid"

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
