package entity

import (
	"time"

	"github.com/google/uuid"
)

// AuditEvent represents an audit event for transaction tracking
type AuditEvent struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	EventType string
	EventData map[string]interface{}
	CreatedAt time.Time
}

// NewAuditEvent creates a new AuditEvent
func NewAuditEvent(userID uuid.UUID, eventType string, eventData map[string]interface{}) *AuditEvent {
	return &AuditEvent{
		ID:        uuid.New(),
		UserID:    userID,
		EventType: eventType,
		EventData: eventData,
		CreatedAt: time.Now(),
	}
}
