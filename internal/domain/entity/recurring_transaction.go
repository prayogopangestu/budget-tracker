package entity

import (
	"time"

	"backend-budget-tracker/internal/domain/valueobject"
	"github.com/google/uuid"
)

// RecurringTransaction represents a recurring transaction
type RecurringTransaction struct {
	ID             uuid.UUID
	UserID         uuid.UUID
	CategoryID     uuid.UUID
	Name           string
	Amount         valueobject.Money
	Type           valueobject.TransactionType
	Frequency      valueobject.Frequency
	NextOccurrence time.Time
	Active         bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// NewRecurringTransaction creates a new RecurringTransaction
func NewRecurringTransaction(userID, categoryID uuid.UUID, name string, amount valueobject.Money, transactionType valueobject.TransactionType, frequency valueobject.Frequency, nextOccurrence time.Time) *RecurringTransaction {
	now := time.Now()
	return &RecurringTransaction{
		ID:             uuid.New(),
		UserID:         userID,
		CategoryID:     categoryID,
		Name:           name,
		Amount:         amount,
		Type:           transactionType,
		Frequency:      frequency,
		NextOccurrence: nextOccurrence,
		Active:         true,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}

// Update updates the recurring transaction
func (r *RecurringTransaction) Update(name string, amount valueobject.Money, frequency valueobject.Frequency, nextOccurrence time.Time) {
	r.Name = name
	r.Amount = amount
	r.Frequency = frequency
	r.NextOccurrence = nextOccurrence
	r.UpdatedAt = time.Now()
}

// Activate activates the recurring transaction
func (r *RecurringTransaction) Activate() {
	r.Active = true
	r.UpdatedAt = time.Now()
}

// Deactivate deactivates the recurring transaction
func (r *RecurringTransaction) Deactivate() {
	r.Active = false
	r.UpdatedAt = time.Now()
}

// AdvanceNextOccurrence advances the next occurrence based on frequency
func (r *RecurringTransaction) AdvanceNextOccurrence() {
	r.NextOccurrence = r.Frequency.NextOccurrence(r.NextOccurrence)
	r.UpdatedAt = time.Now()
}

// IsDue checks if the recurring transaction is due (next occurrence is today or past)
func (r *RecurringTransaction) IsDue() bool {
	return r.Active && time.Now().After(r.NextOccurrence) || time.Now().Equal(r.NextOccurrence)
}
