package response

import "github.com/google/uuid"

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
