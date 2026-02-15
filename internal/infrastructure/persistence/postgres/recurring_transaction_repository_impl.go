package postgres

import (
	"database/sql"

	"backend-budget-tracker/internal/domain/entity"
	"backend-budget-tracker/internal/domain/repository"
	"backend-budget-tracker/internal/domain/valueobject"
	"github.com/google/uuid"
)

// RecurringTransactionRepositoryImpl implements the RecurringTransactionRepository interface
type RecurringTransactionRepositoryImpl struct {
	db *sql.DB
}

// NewRecurringTransactionRepository creates a new recurring transaction repository
func NewRecurringTransactionRepository(db *sql.DB) repository.RecurringTransactionRepository {
	return &RecurringTransactionRepositoryImpl{db: db}
}

// Create creates a new recurring transaction
func (r *RecurringTransactionRepositoryImpl) Create(recurring *entity.RecurringTransaction) error {
	query := `
		INSERT INTO recurring_transactions (id, user_id, category_id, name, amount, type, frequency, next_occurrence, active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.db.Exec(query,
		recurring.ID,
		recurring.UserID,
		recurring.CategoryID,
		recurring.Name,
		recurring.Amount.Cents(),
		recurring.Type,
		recurring.Frequency,
		recurring.NextOccurrence,
		recurring.Active,
		recurring.CreatedAt,
		recurring.UpdatedAt,
	)
	return err
}

// FindByID finds a recurring transaction by ID
func (r *RecurringTransactionRepositoryImpl) FindByID(id uuid.UUID) (*entity.RecurringTransaction, error) {
	query := `
		SELECT id, user_id, category_id, name, amount, type, frequency, next_occurrence, active, created_at, updated_at
		FROM recurring_transactions
		WHERE id = $1
	`
	row := r.db.QueryRow(query, id)

	var recurring entity.RecurringTransaction
	var amountCents int64
	err := row.Scan(
		&recurring.ID,
		&recurring.UserID,
		&recurring.CategoryID,
		&recurring.Name,
		&amountCents,
		&recurring.Type,
		&recurring.Frequency,
		&recurring.NextOccurrence,
		&recurring.Active,
		&recurring.CreatedAt,
		&recurring.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	recurring.Amount = valueobject.NewMoneyFromCents(amountCents)
	return &recurring, nil
}

// FindByUserID finds all recurring transactions for a user
func (r *RecurringTransactionRepositoryImpl) FindByUserID(userID uuid.UUID) ([]*entity.RecurringTransaction, error) {
	query := `
		SELECT id, user_id, category_id, name, amount, type, frequency, next_occurrence, active, created_at, updated_at
		FROM recurring_transactions
		WHERE user_id = $1
		ORDER BY next_occurrence ASC
	`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	recurring := make([]*entity.RecurringTransaction, 0)
	for rows.Next() {
		var rec entity.RecurringTransaction
		var amountCents int64
		err := rows.Scan(
			&rec.ID,
			&rec.UserID,
			&rec.CategoryID,
			&rec.Name,
			&amountCents,
			&rec.Type,
			&rec.Frequency,
			&rec.NextOccurrence,
			&rec.Active,
			&rec.CreatedAt,
			&rec.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		rec.Amount = valueobject.NewMoneyFromCents(amountCents)
		recurring = append(recurring, &rec)
	}
	return recurring, nil
}

// FindActiveByUserID finds active recurring transactions for a user
func (r *RecurringTransactionRepositoryImpl) FindActiveByUserID(userID uuid.UUID) ([]*entity.RecurringTransaction, error) {
	query := `
		SELECT id, user_id, category_id, name, amount, type, frequency, next_occurrence, active, created_at, updated_at
		FROM recurring_transactions
		WHERE user_id = $1 AND active = true
		ORDER BY next_occurrence ASC
	`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	recurring := make([]*entity.RecurringTransaction, 0)
	for rows.Next() {
		var rec entity.RecurringTransaction
		var amountCents int64
		err := rows.Scan(
			&rec.ID,
			&rec.UserID,
			&rec.CategoryID,
			&rec.Name,
			&amountCents,
			&rec.Type,
			&rec.Frequency,
			&rec.NextOccurrence,
			&rec.Active,
			&rec.CreatedAt,
			&rec.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		rec.Amount = valueobject.NewMoneyFromCents(amountCents)
		recurring = append(recurring, &rec)
	}
	return recurring, nil
}

// FindDue finds recurring transactions that are due
func (r *RecurringTransactionRepositoryImpl) FindDue() ([]*entity.RecurringTransaction, error) {
	query := `
		SELECT id, user_id, category_id, name, amount, type, frequency, next_occurrence, active, created_at, updated_at
		FROM recurring_transactions
		WHERE active = true AND next_occurrence <= NOW()
		ORDER BY next_occurrence ASC
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	recurring := make([]*entity.RecurringTransaction, 0)
	for rows.Next() {
		var rec entity.RecurringTransaction
		var amountCents int64
		err := rows.Scan(
			&rec.ID,
			&rec.UserID,
			&rec.CategoryID,
			&rec.Name,
			&amountCents,
			&rec.Type,
			&rec.Frequency,
			&rec.NextOccurrence,
			&rec.Active,
			&rec.CreatedAt,
			&rec.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		rec.Amount = valueobject.NewMoneyFromCents(amountCents)
		recurring = append(recurring, &rec)
	}
	return recurring, nil
}

// Update updates a recurring transaction
func (r *RecurringTransactionRepositoryImpl) Update(recurring *entity.RecurringTransaction) error {
	query := `
		UPDATE recurring_transactions
		SET category_id = $2, name = $3, amount = $4, type = $5, frequency = $6, next_occurrence = $7, active = $8, updated_at = $9
		WHERE id = $1
	`
	_, err := r.db.Exec(query,
		recurring.ID,
		recurring.CategoryID,
		recurring.Name,
		recurring.Amount.Cents(),
		recurring.Type,
		recurring.Frequency,
		recurring.NextOccurrence,
		recurring.Active,
		recurring.UpdatedAt,
	)
	return err
}

// Delete deletes a recurring transaction
func (r *RecurringTransactionRepositoryImpl) Delete(id uuid.UUID) error {
	query := `DELETE FROM recurring_transactions WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}
