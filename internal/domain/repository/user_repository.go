package repository

import (
	"backend-budget-tracker/internal/domain/entity"
	"backend-budget-tracker/internal/domain/valueobject"
	"github.com/google/uuid"
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	// Create creates a new user
	Create(user *entity.User) error

	// FindByID finds a user by ID
	FindByID(id uuid.UUID) (*entity.User, error)

	// FindByEmail finds a user by email
	FindByEmail(email string) (*entity.User, error)

	// Update updates a user
	Update(user *entity.User) error

	// Delete deletes a user
	Delete(id uuid.UUID) error

	// List lists all users (admin only)
	List(limit, offset int) ([]*entity.User, error)

	// UpdateRole updates a user's role (admin only)
	UpdateRole(id uuid.UUID, role valueobject.Role) error
}
