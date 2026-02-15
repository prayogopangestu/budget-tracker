package postgres

import (
	"database/sql"

	"backend-budget-tracker/internal/domain/entity"
	"backend-budget-tracker/internal/domain/repository"
	"backend-budget-tracker/internal/domain/valueobject"
	"github.com/google/uuid"
)

// CategoryRepositoryImpl implements the CategoryRepository interface
type CategoryRepositoryImpl struct {
	db *sql.DB
}

// NewCategoryRepository creates a new category repository
func NewCategoryRepository(db *sql.DB) repository.CategoryRepository {
	return &CategoryRepositoryImpl{db: db}
}

// Create creates a new category
func (r *CategoryRepositoryImpl) Create(category *entity.Category) error {
	query := `
		INSERT INTO categories (id, user_id, name, type, color, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.Exec(query,
		category.ID,
		category.UserID,
		category.Name,
		category.Type,
		category.Color,
		category.CreatedAt,
		category.UpdatedAt,
	)
	return err
}

// FindByID finds a category by ID
func (r *CategoryRepositoryImpl) FindByID(id uuid.UUID) (*entity.Category, error) {
	query := `
		SELECT id, user_id, name, type, color, created_at, updated_at
		FROM categories
		WHERE id = $1
	`
	row := r.db.QueryRow(query, id)

	var category entity.Category
	err := row.Scan(
		&category.ID,
		&category.UserID,
		&category.Name,
		&category.Type,
		&category.Color,
		&category.CreatedAt,
		&category.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &category, nil
}

// FindByUserID finds all categories for a user
func (r *CategoryRepositoryImpl) FindByUserID(userID uuid.UUID) ([]*entity.Category, error) {
	query := `
		SELECT id, user_id, name, type, color, created_at, updated_at
		FROM categories
		WHERE user_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]*entity.Category, 0)
	for rows.Next() {
		var category entity.Category
		err := rows.Scan(
			&category.ID,
			&category.UserID,
			&category.Name,
			&category.Type,
			&category.Color,
			&category.CreatedAt,
			&category.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		categories = append(categories, &category)
	}
	return categories, nil
}

// FindByUserIDAndType finds categories for a user by type
func (r *CategoryRepositoryImpl) FindByUserIDAndType(userID uuid.UUID, categoryType valueobject.TransactionType) ([]*entity.Category, error) {
	query := `
		SELECT id, user_id, name, type, color, created_at, updated_at
		FROM categories
		WHERE user_id = $1 AND type = $2
		ORDER BY created_at DESC
	`
	rows, err := r.db.Query(query, userID, categoryType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]*entity.Category, 0)
	for rows.Next() {
		var category entity.Category
		err := rows.Scan(
			&category.ID,
			&category.UserID,
			&category.Name,
			&category.Type,
			&category.Color,
			&category.CreatedAt,
			&category.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		categories = append(categories, &category)
	}
	return categories, nil
}

// Update updates a category
func (r *CategoryRepositoryImpl) Update(category *entity.Category) error {
	query := `
		UPDATE categories
		SET name = $2, type = $3, color = $4, updated_at = $5
		WHERE id = $1
	`
	_, err := r.db.Exec(query,
		category.ID,
		category.Name,
		category.Type,
		category.Color,
		category.UpdatedAt,
	)
	return err
}

// Delete deletes a category
func (r *CategoryRepositoryImpl) Delete(id uuid.UUID) error {
	query := `DELETE FROM categories WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

// ExistsByName checks if a category with the same name exists for a user
func (r *CategoryRepositoryImpl) ExistsByName(userID uuid.UUID, name string) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1 FROM categories
			WHERE user_id = $1 AND name = $2
		)
	`
	var exists bool
	err := r.db.QueryRow(query, userID, name).Scan(&exists)
	return exists, err
}

// HasTransactions checks if a category has transactions
func (r *CategoryRepositoryImpl) HasTransactions(categoryID uuid.UUID) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1 FROM transactions
			WHERE category_id = $1
		)
	`
	var exists bool
	err := r.db.QueryRow(query, categoryID).Scan(&exists)
	return exists, err
}
