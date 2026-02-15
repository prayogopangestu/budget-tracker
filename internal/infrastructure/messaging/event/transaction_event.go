package event

import (
	"time"

	"github.com/google/uuid"
)

// TransactionEventType represents the type of transaction event
type TransactionEventType string

const (
	TransactionCreated TransactionEventType = "created"
	TransactionUpdated TransactionEventType = "updated"
	TransactionDeleted TransactionEventType = "deleted"
)

// TransactionEvent represents a transaction event
type TransactionEvent struct {
	EventID         string               `json:"event_id"`
	EventType       TransactionEventType `json:"event_type"`
	TransactionID   uuid.UUID            `json:"transaction_id"`
	UserID          uuid.UUID            `json:"user_id"`
	CategoryID      uuid.UUID            `json:"category_id"`
	Amount          float64              `json:"amount"`
	Type            string               `json:"type"`
	Description     string               `json:"description"`
	TransactionDate string               `json:"transaction_date"`
	Timestamp       time.Time            `json:"timestamp"`
}

// NewTransactionEvent creates a new transaction event
func NewTransactionEvent(eventType TransactionEventType, transactionID, userID, categoryID uuid.UUID, amount float64, tType, description, transactionDate string) *TransactionEvent {
	return &TransactionEvent{
		EventID:         uuid.New().String(),
		EventType:       eventType,
		TransactionID:   transactionID,
		UserID:          userID,
		CategoryID:      categoryID,
		Amount:          amount,
		Type:            tType,
		Description:     description,
		TransactionDate: transactionDate,
		Timestamp:       time.Now(),
	}
}
