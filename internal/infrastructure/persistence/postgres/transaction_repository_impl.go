package postgres

import (
	"database/sql"
	"time"

	"backend-budget-tracker/internal/domain/entity"
	"backend-budget-tracker/internal/domain/repository"
	"backend-budget-tracker/internal/domain/valueobject"
	"github.com/google/uuid"
)

// TransactionRepositoryImpl implements the TransactionRepository interface
type TransactionRepositoryImpl struct {
	db *sql.DB
}

// NewTransactionRepository creates a new transaction repository
func NewTransactionRepository(db *sql.DB) repository.TransactionRepository {
	return &TransactionRepositoryImpl{db: db}
}

// Create creates a new transaction
func (r *TransactionRepositoryImpl) Create(transaction *entity.Transaction) error {
	query := `
		INSERT INTO transactions (id, user_id, category_id, amount, type, description, transaction_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.Exec(query,
		transaction.ID,
		transaction.UserID,
		transaction.CategoryID,
		transaction.Amount.Cents(),
		transaction.Type,
		transaction.Description,
		transaction.TransactionDate,
		transaction.CreatedAt,
		transaction.UpdatedAt,
	)
	return err
}

// FindByID finds a transaction by ID
func (r *TransactionRepositoryImpl) FindByID(id uuid.UUID) (*entity.Transaction, error) {
	query := `
		SELECT id, user_id, category_id, amount, type, description, transaction_date, created_at, updated_at
		FROM transactions
		WHERE id = $1
	`
	row := r.db.QueryRow(query, id)

	var transaction entity.Transaction
	var amountCents int64
	err := row.Scan(
		&transaction.ID,
		&transaction.UserID,
		&transaction.CategoryID,
		&amountCents,
		&transaction.Type,
		&transaction.Description,
		&transaction.TransactionDate,
		&transaction.CreatedAt,
		&transaction.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	transaction.Amount = valueobject.NewMoneyFromCents(amountCents)
	return &transaction, nil
}

// FindByUserID finds all transactions for a user
func (r *TransactionRepositoryImpl) FindByUserID(userID uuid.UUID, limit, offset int) ([]*entity.Transaction, error) {
	query := `
		SELECT id, user_id, category_id, amount, type, description, transaction_date, created_at, updated_at
		FROM transactions
		WHERE user_id = $1
		ORDER BY transaction_date DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.Query(query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	transactions := make([]*entity.Transaction, 0)
	for rows.Next() {
		var transaction entity.Transaction
		var amountCents int64
		err := rows.Scan(
			&transaction.ID,
			&transaction.UserID,
			&transaction.CategoryID,
			&amountCents,
			&transaction.Type,
			&transaction.Description,
			&transaction.TransactionDate,
			&transaction.CreatedAt,
			&transaction.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		transaction.Amount = valueobject.NewMoneyFromCents(amountCents)
		transactions = append(transactions, &transaction)
	}
	return transactions, nil
}

// FindByUserIDAndDateRange finds transactions for a user within a date range
func (r *TransactionRepositoryImpl) FindByUserIDAndDateRange(userID uuid.UUID, startDate, endDate time.Time, limit, offset int) ([]*entity.Transaction, error) {
	query := `
		SELECT id, user_id, category_id, amount, type, description, transaction_date, created_at, updated_at
		FROM transactions
		WHERE user_id = $1 AND transaction_date >= $2 AND transaction_date <= $3
		ORDER BY transaction_date DESC
		LIMIT $4 OFFSET $5
	`
	rows, err := r.db.Query(query, userID, startDate, endDate, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	transactions := make([]*entity.Transaction, 0)
	for rows.Next() {
		var transaction entity.Transaction
		var amountCents int64
		err := rows.Scan(
			&transaction.ID,
			&transaction.UserID,
			&transaction.CategoryID,
			&amountCents,
			&transaction.Type,
			&transaction.Description,
			&transaction.TransactionDate,
			&transaction.CreatedAt,
			&transaction.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		transaction.Amount = valueobject.NewMoneyFromCents(amountCents)
		transactions = append(transactions, &transaction)
	}
	return transactions, nil
}

// FindByCategoryID finds transactions for a category
func (r *TransactionRepositoryImpl) FindByCategoryID(categoryID uuid.UUID, limit, offset int) ([]*entity.Transaction, error) {
	query := `
		SELECT id, user_id, category_id, amount, type, description, transaction_date, created_at, updated_at
		FROM transactions
		WHERE category_id = $1
		ORDER BY transaction_date DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.Query(query, categoryID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	transactions := make([]*entity.Transaction, 0)
	for rows.Next() {
		var transaction entity.Transaction
		var amountCents int64
		err := rows.Scan(
			&transaction.ID,
			&transaction.UserID,
			&transaction.CategoryID,
			&amountCents,
			&transaction.Type,
			&transaction.Description,
			&transaction.TransactionDate,
			&transaction.CreatedAt,
			&transaction.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		transaction.Amount = valueobject.NewMoneyFromCents(amountCents)
		transactions = append(transactions, &transaction)
	}
	return transactions, nil
}

// FindByUserIDAndType finds transactions for a user by type
func (r *TransactionRepositoryImpl) FindByUserIDAndType(userID uuid.UUID, transactionType valueobject.TransactionType, limit, offset int) ([]*entity.Transaction, error) {
	query := `
		SELECT id, user_id, category_id, amount, type, description, transaction_date, created_at, updated_at
		FROM transactions
		WHERE user_id = $1 AND type = $2
		ORDER BY transaction_date DESC
		LIMIT $3 OFFSET $4
	`
	rows, err := r.db.Query(query, userID, transactionType, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	transactions := make([]*entity.Transaction, 0)
	for rows.Next() {
		var transaction entity.Transaction
		var amountCents int64
		err := rows.Scan(
			&transaction.ID,
			&transaction.UserID,
			&transaction.CategoryID,
			&amountCents,
			&transaction.Type,
			&transaction.Description,
			&transaction.TransactionDate,
			&transaction.CreatedAt,
			&transaction.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		transaction.Amount = valueobject.NewMoneyFromCents(amountCents)
		transactions = append(transactions, &transaction)
	}
	return transactions, nil
}

// Update updates a transaction
func (r *TransactionRepositoryImpl) Update(transaction *entity.Transaction) error {
	query := `
		UPDATE transactions
		SET category_id = $2, amount = $3, description = $4, transaction_date = $5, updated_at = $6
		WHERE id = $1
	`
	_, err := r.db.Exec(query,
		transaction.ID,
		transaction.CategoryID,
		transaction.Amount.Cents(),
		transaction.Description,
		transaction.TransactionDate,
		transaction.UpdatedAt,
	)
	return err
}

// Delete deletes a transaction
func (r *TransactionRepositoryImpl) Delete(id uuid.UUID) error {
	query := `DELETE FROM transactions WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

// GetSummary returns a summary of transactions for a user
func (r *TransactionRepositoryImpl) GetSummary(userID uuid.UUID, startDate, endDate time.Time) (*repository.TransactionSummary, error) {
	query := `
		SELECT
			COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END), 0) as total_income,
			COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END), 0) as total_expense,
			COUNT(*) as count
		FROM transactions
		WHERE user_id = $1 AND transaction_date >= $2 AND transaction_date <= $3
	`
	var summary repository.TransactionSummary
	var totalIncomeCents, totalExpenseCents int64
	err := r.db.QueryRow(query, userID, startDate, endDate).Scan(
		&totalIncomeCents,
		&totalExpenseCents,
		&summary.Count,
	)
	if err != nil {
		return nil, err
	}
	summary.TotalIncome = valueobject.NewMoneyFromCents(totalIncomeCents)
	summary.TotalExpense = valueobject.NewMoneyFromCents(totalExpenseCents)
	summary.Balance = summary.TotalIncome.Subtract(summary.TotalExpense)
	return &summary, nil
}

// GetCategorySummary returns a summary by category for a user
func (r *TransactionRepositoryImpl) GetCategorySummary(userID uuid.UUID, startDate, endDate time.Time) ([]*repository.CategorySummary, error) {
	query := `
		SELECT
			c.id as category_id,
			c.name as category_name,
			t.type,
			COALESCE(SUM(t.amount), 0) as total_amount,
			COUNT(*) as count
		FROM transactions t
		JOIN categories c ON t.category_id = c.id
		WHERE t.user_id = $1 AND t.transaction_date >= $2 AND t.transaction_date <= $3
		GROUP BY c.id, c.name, t.type
		ORDER BY total_amount DESC
	`
	rows, err := r.db.Query(query, userID, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	summaries := make([]*repository.CategorySummary, 0)
	for rows.Next() {
		var summary repository.CategorySummary
		var amountCents int64
		err := rows.Scan(
			&summary.CategoryID,
			&summary.CategoryName,
			&summary.Type,
			&amountCents,
			&summary.Count,
		)
		if err != nil {
			return nil, err
		}
		summary.TotalAmount = valueobject.NewMoneyFromCents(amountCents)
		summaries = append(summaries, &summary)
	}
	return summaries, nil
}
