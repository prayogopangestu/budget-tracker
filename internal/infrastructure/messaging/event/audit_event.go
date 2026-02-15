package event

import (
	"time"

	"github.com/google/uuid"
)

// AuditEventType represents the type of audit event
type AuditEventType string

const (
	AuditEventTransactionCreated AuditEventType = "transaction.created"
	AuditEventTransactionUpdated AuditEventType = "transaction.updated"
	AuditEventTransactionDeleted AuditEventType = "transaction.deleted"
	AuditEventBudgetExceeded     AuditEventType = "budget.exceeded"
	AuditEventRecurringProcessed AuditEventType = "recurring.processed"
)

// AuditEvent represents an audit event
type AuditEvent struct {
	EventID       string         `json:"event_id"`
	EventType     AuditEventType `json:"event_type"`
	UserID        uuid.UUID      `json:"user_id"`
	TransactionID *uuid.UUID     `json:"transaction_id,omitempty"`
	BudgetID      *uuid.UUID     `json:"budget_id,omitempty"`
	EventData     interface{}    `json:"event_data"`
	Timestamp     time.Time      `json:"timestamp"`
}

// NewAuditEvent creates a new audit event
func NewAuditEvent(eventType AuditEventType, userID uuid.UUID, transactionID, budgetID *uuid.UUID, eventData interface{}) *AuditEvent {
	return &AuditEvent{
		EventID:       uuid.New().String(),
		EventType:     eventType,
		UserID:        userID,
		TransactionID: transactionID,
		BudgetID:      budgetID,
		EventData:     eventData,
		Timestamp:     time.Now(),
	}
}

// NewTransactionAuditEvent creates a new transaction audit event
func NewTransactionAuditEvent(eventType AuditEventType, userID, transactionID uuid.UUID, eventData interface{}) *AuditEvent {
	return NewAuditEvent(eventType, userID, &transactionID, nil, eventData)
}

// NewBudgetAuditEvent creates a new budget audit event
func NewBudgetAuditEvent(eventType AuditEventType, userID, budgetID uuid.UUID, eventData interface{}) *AuditEvent {
	return NewAuditEvent(eventType, userID, nil, &budgetID, eventData)
}
