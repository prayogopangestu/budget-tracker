package entity

import (
	"time"

	"backend-budget-tracker/internal/domain/valueobject"
	"github.com/google/uuid"
)

// Transaction represents a financial transaction
type Transaction struct {
	ID              uuid.UUID
	UserID          uuid.UUID
	CategoryID      uuid.UUID
	Amount          valueobject.Money
	Type            valueobject.TransactionType
	Description     string
	TransactionDate time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// NewTransaction creates a new Transaction
func NewTransaction(userID, categoryID uuid.UUID, amount valueobject.Money, transactionType valueobject.TransactionType, description string, transactionDate time.Time) *Transaction {
	now := time.Now()
	return &Transaction{
		ID:              uuid.New(),
		UserID:          userID,
		CategoryID:      categoryID,
		Amount:          amount,
		Type:            transactionType,
		Description:     description,
		TransactionDate: transactionDate,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
}

// Update updates the transaction
func (t *Transaction) Update(amount valueobject.Money, description string, transactionDate time.Time) {
	t.Amount = amount
	t.Description = description
	t.TransactionDate = transactionDate
	t.UpdatedAt = time.Now()
}
