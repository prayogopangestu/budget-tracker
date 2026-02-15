package repository

import (
	"backend-budget-tracker/internal/domain/entity"
	"backend-budget-tracker/internal/domain/valueobject"
	"github.com/google/uuid"
)

// CategoryRepository defines the interface for category data operations
type CategoryRepository interface {
	// Create creates a new category
	Create(category *entity.Category) error

	// FindByID finds a category by ID
	FindByID(id uuid.UUID) (*entity.Category, error)

	// FindByUserID finds all categories for a user
	FindByUserID(userID uuid.UUID) ([]*entity.Category, error)

	// FindByUserIDAndType finds categories for a user by type
	FindByUserIDAndType(userID uuid.UUID, categoryType valueobject.TransactionType) ([]*entity.Category, error)

	// Update updates a category
	Update(category *entity.Category) error

	// Delete deletes a category
	Delete(id uuid.UUID) error

	// ExistsByName checks if a category with the same name exists for a user
	ExistsByName(userID uuid.UUID, name string) (bool, error)

	// HasTransactions checks if a category has transactions
	HasTransactions(categoryID uuid.UUID) (bool, error)
}
