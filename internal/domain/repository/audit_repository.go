package repository

import (
	"time"

	"backend-budget-tracker/internal/domain/entity"
	"github.com/google/uuid"
)

// AuditRepository defines the interface for audit event data operations
type AuditRepository interface {
	// Create creates a new audit event
	Create(audit *entity.AuditEvent) error

	// FindByID finds an audit event by ID
	FindByID(id uuid.UUID) (*entity.AuditEvent, error)

	// FindByUserID finds audit events for a user
	FindByUserID(userID uuid.UUID, limit, offset int) ([]*entity.AuditEvent, error)

	// FindByUserIDAndEventType finds audit events for a user by event type
	FindByUserIDAndEventType(userID uuid.UUID, eventType string, limit, offset int) ([]*entity.AuditEvent, error)

	// FindByUserIDAndDateRange finds audit events for a user within a date range
	FindByUserIDAndDateRange(userID uuid.UUID, startDate, endDate time.Time, limit, offset int) ([]*entity.AuditEvent, error)
}
