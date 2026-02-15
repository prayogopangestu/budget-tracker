package postgres

import (
	"database/sql"

	"backend-budget-tracker/internal/domain/entity"
	"backend-budget-tracker/internal/domain/repository"
	"backend-budget-tracker/internal/domain/valueobject"
	"github.com/google/uuid"
)

// BudgetRepositoryImpl implements the BudgetRepository interface
type BudgetRepositoryImpl struct {
	db *sql.DB
}

// NewBudgetRepository creates a new budget repository
func NewBudgetRepository(db *sql.DB) repository.BudgetRepository {
	return &BudgetRepositoryImpl{db: db}
}

// Create creates a new budget
func (r *BudgetRepositoryImpl) Create(budget *entity.Budget) error {
	query := `
		INSERT INTO budgets (id, user_id, category_id, name, amount, period_start, period_end, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.Exec(query,
		budget.ID,
		budget.UserID,
		budget.CategoryID,
		budget.Name,
		budget.Amount.Cents(),
		budget.PeriodStart,
		budget.PeriodEnd,
		budget.CreatedAt,
		budget.UpdatedAt,
	)
	return err
}

// FindByID finds a budget by ID
func (r *BudgetRepositoryImpl) FindByID(id uuid.UUID) (*entity.Budget, error) {
	query := `
		SELECT id, user_id, category_id, name, amount, period_start, period_end, created_at, updated_at
		FROM budgets
		WHERE id = $1
	`
	row := r.db.QueryRow(query, id)

	var budget entity.Budget
	var amountCents int64
	var categoryID sql.NullString
	err := row.Scan(
		&budget.ID,
		&budget.UserID,
		&categoryID,
		&budget.Name,
		&amountCents,
		&budget.PeriodStart,
		&budget.PeriodEnd,
		&budget.CreatedAt,
		&budget.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	budget.Amount = valueobject.NewMoneyFromCents(amountCents)
	if categoryID.Valid {
		budget.CategoryID, _ = uuid.Parse(categoryID.String)
	}
	return &budget, nil
}

// FindByUserID finds all budgets for a user
func (r *BudgetRepositoryImpl) FindByUserID(userID uuid.UUID) ([]*entity.Budget, error) {
	query := `
		SELECT id, user_id, category_id, name, amount, period_start, period_end, created_at, updated_at
		FROM budgets
		WHERE user_id = $1
		ORDER BY period_start DESC
	`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	budgets := make([]*entity.Budget, 0)
	for rows.Next() {
		var budget entity.Budget
		var amountCents int64
		var categoryID sql.NullString
		err := rows.Scan(
			&budget.ID,
			&budget.UserID,
			&categoryID,
			&budget.Name,
			&amountCents,
			&budget.PeriodStart,
			&budget.PeriodEnd,
			&budget.CreatedAt,
			&budget.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		budget.Amount = valueobject.NewMoneyFromCents(amountCents)
		if categoryID.Valid {
			budget.CategoryID, _ = uuid.Parse(categoryID.String)
		}
		budgets = append(budgets, &budget)
	}
	return budgets, nil
}

// FindActiveByUserID finds active budgets for a user
func (r *BudgetRepositoryImpl) FindActiveByUserID(userID uuid.UUID) ([]*entity.Budget, error) {
	query := `
		SELECT id, user_id, category_id, name, amount, period_start, period_end, created_at, updated_at
		FROM budgets
		WHERE user_id = $1 AND period_start <= NOW() AND period_end >= NOW()
		ORDER BY period_start DESC
	`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	budgets := make([]*entity.Budget, 0)
	for rows.Next() {
		var budget entity.Budget
		var amountCents int64
		var categoryID sql.NullString
		err := rows.Scan(
			&budget.ID,
			&budget.UserID,
			&categoryID,
			&budget.Name,
			&amountCents,
			&budget.PeriodStart,
			&budget.PeriodEnd,
			&budget.CreatedAt,
			&budget.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		budget.Amount = valueobject.NewMoneyFromCents(amountCents)
		if categoryID.Valid {
			budget.CategoryID, _ = uuid.Parse(categoryID.String)
		}
		budgets = append(budgets, &budget)
	}
	return budgets, nil
}

// FindByUserIDAndCategory finds a budget for a user and category
func (r *BudgetRepositoryImpl) FindByUserIDAndCategory(userID, categoryID uuid.UUID) (*entity.Budget, error) {
	query := `
		SELECT id, user_id, category_id, name, amount, period_start, period_end, created_at, updated_at
		FROM budgets
		WHERE user_id = $1 AND category_id = $2
		ORDER BY period_start DESC
		LIMIT 1
	`
	row := r.db.QueryRow(query, userID, categoryID)

	var budget entity.Budget
	var amountCents int64
	var budgetCategoryID sql.NullString
	err := row.Scan(
		&budget.ID,
		&budget.UserID,
		&budgetCategoryID,
		&budget.Name,
		&amountCents,
		&budget.PeriodStart,
		&budget.PeriodEnd,
		&budget.CreatedAt,
		&budget.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	budget.Amount = valueobject.NewMoneyFromCents(amountCents)
	if budgetCategoryID.Valid {
		budget.CategoryID, _ = uuid.Parse(budgetCategoryID.String)
	}
	return &budget, nil
}

// Update updates a budget
func (r *BudgetRepositoryImpl) Update(budget *entity.Budget) error {
	query := `
		UPDATE budgets
		SET category_id = $2, name = $3, amount = $4, period_start = $5, period_end = $6, updated_at = $7
		WHERE id = $1
	`
	_, err := r.db.Exec(query,
		budget.ID,
		budget.CategoryID,
		budget.Name,
		budget.Amount.Cents(),
		budget.PeriodStart,
		budget.PeriodEnd,
		budget.UpdatedAt,
	)
	return err
}

// Delete deletes a budget
func (r *BudgetRepositoryImpl) Delete(id uuid.UUID) error {
	query := `DELETE FROM budgets WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

// GetProgress returns the progress of a budget
func (r *BudgetRepositoryImpl) GetProgress(budgetID uuid.UUID) (*repository.BudgetProgress, error) {
	query := `
		SELECT
			b.id as budget_id,
			b.name as budget_name,
			b.category_id,
			c.name as category_name,
			b.amount as budget_amount,
			b.period_start,
			b.period_end,
			COALESCE(SUM(t.amount), 0) as spent_amount
		FROM budgets b
		LEFT JOIN categories c ON b.category_id = c.id
		LEFT JOIN transactions t ON b.category_id = t.category_id
			AND t.transaction_date >= b.period_start
			AND t.transaction_date <= b.period_end
			AND t.type = 'expense'
		WHERE b.id = $1
		GROUP BY b.id, b.name, b.category_id, c.name, b.amount, b.period_start, b.period_end
	`
	var progress repository.BudgetProgress
	var amountCents, spentCents int64
	var categoryID sql.NullString
	err := r.db.QueryRow(query, budgetID).Scan(
		&progress.BudgetID,
		&progress.BudgetName,
		&categoryID,
		&progress.CategoryName,
		&amountCents,
		&progress.PeriodStart,
		&progress.PeriodEnd,
		&spentCents,
	)
	if err != nil {
		return nil, err
	}
	progress.BudgetAmount = valueobject.NewMoneyFromCents(amountCents)
	progress.SpentAmount = valueobject.NewMoneyFromCents(spentCents)
	progress.Remaining = progress.BudgetAmount.Subtract(progress.SpentAmount)
	if progress.BudgetAmount.Amount() > 0 {
		progress.Percentage = (progress.SpentAmount.Amount() / progress.BudgetAmount.Amount()) * 100
	}
	progress.IsExceeded = progress.SpentAmount.GreaterThan(progress.BudgetAmount)
	if categoryID.Valid {
		progress.CategoryID, _ = uuid.Parse(categoryID.String)
	}
	return &progress, nil
}

// GetAllProgress returns the progress of all budgets for a user
func (r *BudgetRepositoryImpl) GetAllProgress(userID uuid.UUID) ([]*repository.BudgetProgress, error) {
	query := `
		SELECT
			b.id as budget_id,
			b.name as budget_name,
			b.category_id,
			c.name as category_name,
			b.amount as budget_amount,
			b.period_start,
			b.period_end,
			COALESCE(SUM(t.amount), 0) as spent_amount
		FROM budgets b
		LEFT JOIN categories c ON b.category_id = c.id
		LEFT JOIN transactions t ON b.category_id = t.category_id
			AND t.transaction_date >= b.period_start
			AND t.transaction_date <= b.period_end
			AND t.type = 'expense'
		WHERE b.user_id = $1
		GROUP BY b.id, b.name, b.category_id, c.name, b.amount, b.period_start, b.period_end
		ORDER BY b.period_start DESC
	`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	progresses := make([]*repository.BudgetProgress, 0)
	for rows.Next() {
		var progress repository.BudgetProgress
		var amountCents, spentCents int64
		var categoryID sql.NullString
		err := rows.Scan(
			&progress.BudgetID,
			&progress.BudgetName,
			&categoryID,
			&progress.CategoryName,
			&amountCents,
			&progress.PeriodStart,
			&progress.PeriodEnd,
			&spentCents,
		)
		if err != nil {
			return nil, err
		}
		progress.BudgetAmount = valueobject.NewMoneyFromCents(amountCents)
		progress.SpentAmount = valueobject.NewMoneyFromCents(spentCents)
		progress.Remaining = progress.BudgetAmount.Subtract(progress.SpentAmount)
		if progress.BudgetAmount.Amount() > 0 {
			progress.Percentage = (progress.SpentAmount.Amount() / progress.BudgetAmount.Amount()) * 100
		}
		progress.IsExceeded = progress.SpentAmount.GreaterThan(progress.BudgetAmount)
		if categoryID.Valid {
			progress.CategoryID, _ = uuid.Parse(categoryID.String)
		}
		progresses = append(progresses, &progress)
	}
	return progresses, nil
}
