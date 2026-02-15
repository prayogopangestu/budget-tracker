package entity

import (
	"time"

	"backend-budget-tracker/internal/domain/valueobject"
	"github.com/google/uuid"
)

// Budget represents a budget for a category
type Budget struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	CategoryID  uuid.UUID
	Name        string
	Amount      valueobject.Money
	PeriodStart time.Time
	PeriodEnd   time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewBudget creates a new Budget
func NewBudget(userID, categoryID uuid.UUID, name string, amount valueobject.Money, periodStart, periodEnd time.Time) *Budget {
	now := time.Now()
	return &Budget{
		ID:          uuid.New(),
		UserID:      userID,
		CategoryID:  categoryID,
		Name:        name,
		Amount:      amount,
		PeriodStart: periodStart,
		PeriodEnd:   periodEnd,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// Update updates the budget
func (b *Budget) Update(name string, amount valueobject.Money, periodStart, periodEnd time.Time) {
	b.Name = name
	b.Amount = amount
	b.PeriodStart = periodStart
	b.PeriodEnd = periodEnd
	b.UpdatedAt = time.Now()
}

// IsExpired checks if the budget period has ended
func (b *Budget) IsExpired() bool {
	return time.Now().After(b.PeriodEnd)
}

// IsActive checks if the budget is currently active
func (b *Budget) IsActive() bool {
	now := time.Now()
	return now.After(b.PeriodStart) && now.Before(b.PeriodEnd)
}

// RemainingDays returns the number of remaining days in the budget period
func (b *Budget) RemainingDays() int {
	if b.IsExpired() {
		return 0
	}
	return int(b.PeriodEnd.Sub(time.Now()).Hours() / 24)
}
