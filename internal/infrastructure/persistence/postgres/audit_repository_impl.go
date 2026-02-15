package postgres

import (
	"database/sql"
	"encoding/json"
	"time"

	"backend-budget-tracker/internal/domain/entity"
	"backend-budget-tracker/internal/domain/repository"
	"github.com/google/uuid"
)

// AuditRepositoryImpl implements the AuditRepository interface
type AuditRepositoryImpl struct {
	db *sql.DB
}

// NewAuditRepository creates a new audit repository
func NewAuditRepository(db *sql.DB) repository.AuditRepository {
	return &AuditRepositoryImpl{db: db}
}

// Create creates a new audit event
func (r *AuditRepositoryImpl) Create(audit *entity.AuditEvent) error {
	// Marshal event_data to JSON
	eventDataJSON, err := json.Marshal(audit.EventData)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO audit_events (id, user_id, event_type, event_data, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err = r.db.Exec(query,
		audit.ID,
		audit.UserID,
		audit.EventType,
		eventDataJSON,
		audit.CreatedAt,
	)
	return err
}

// FindByID finds an audit event by ID
func (r *AuditRepositoryImpl) FindByID(id uuid.UUID) (*entity.AuditEvent, error) {
	query := `
		SELECT id, user_id, event_type, event_data, created_at
		FROM audit_events
		WHERE id = $1
	`
	row := r.db.QueryRow(query, id)

	var audit entity.AuditEvent
	var eventDataJSON []byte
	err := row.Scan(
		&audit.ID,
		&audit.UserID,
		&audit.EventType,
		&eventDataJSON,
		&audit.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	// Unmarshal event_data from JSON
	if err := json.Unmarshal(eventDataJSON, &audit.EventData); err != nil {
		return nil, err
	}

	return &audit, nil
}

// FindByUserID finds audit events for a user
func (r *AuditRepositoryImpl) FindByUserID(userID uuid.UUID, limit, offset int) ([]*entity.AuditEvent, error) {
	query := `
		SELECT id, user_id, event_type, event_data, created_at
		FROM audit_events
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.Query(query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	audits := make([]*entity.AuditEvent, 0)
	for rows.Next() {
		var audit entity.AuditEvent
		var eventDataJSON []byte
		err := rows.Scan(
			&audit.ID,
			&audit.UserID,
			&audit.EventType,
			&eventDataJSON,
			&audit.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		// Unmarshal event_data from JSON
		if err := json.Unmarshal(eventDataJSON, &audit.EventData); err != nil {
			return nil, err
		}

		audits = append(audits, &audit)
	}
	return audits, nil
}

// FindByUserIDAndEventType finds audit events for a user by event type
func (r *AuditRepositoryImpl) FindByUserIDAndEventType(userID uuid.UUID, eventType string, limit, offset int) ([]*entity.AuditEvent, error) {
	query := `
		SELECT id, user_id, event_type, event_data, created_at
		FROM audit_events
		WHERE user_id = $1 AND event_type = $2
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4
	`
	rows, err := r.db.Query(query, userID, eventType, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	audits := make([]*entity.AuditEvent, 0)
	for rows.Next() {
		var audit entity.AuditEvent
		var eventDataJSON []byte
		err := rows.Scan(
			&audit.ID,
			&audit.UserID,
			&audit.EventType,
			&eventDataJSON,
			&audit.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		// Unmarshal event_data from JSON
		if err := json.Unmarshal(eventDataJSON, &audit.EventData); err != nil {
			return nil, err
		}

		audits = append(audits, &audit)
	}
	return audits, nil
}

// FindByUserIDAndDateRange finds audit events for a user within a date range
func (r *AuditRepositoryImpl) FindByUserIDAndDateRange(userID uuid.UUID, startDate, endDate time.Time, limit, offset int) ([]*entity.AuditEvent, error) {
	query := `
		SELECT id, user_id, event_type, event_data, created_at
		FROM audit_events
		WHERE user_id = $1 AND created_at >= $2 AND created_at <= $3
		ORDER BY created_at DESC
		LIMIT $4 OFFSET $5
	`
	rows, err := r.db.Query(query, userID, startDate, endDate, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	audits := make([]*entity.AuditEvent, 0)
	for rows.Next() {
		var audit entity.AuditEvent
		var eventDataJSON []byte
		err := rows.Scan(
			&audit.ID,
			&audit.UserID,
			&audit.EventType,
			&eventDataJSON,
			&audit.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		// Unmarshal event_data from JSON
		if err := json.Unmarshal(eventDataJSON, &audit.EventData); err != nil {
			return nil, err
		}

		audits = append(audits, &audit)
	}
	return audits, nil
}
