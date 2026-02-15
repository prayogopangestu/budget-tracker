package entity

import (
	"time"

	"backend-budget-tracker/internal/domain/valueobject"
	"github.com/google/uuid"
)

// Category represents a transaction category
type Category struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Name      string
	Type      valueobject.TransactionType
	Color     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewCategory creates a new Category
func NewCategory(userID uuid.UUID, name string, categoryType valueobject.TransactionType, color string) *Category {
	now := time.Now()
	return &Category{
		ID:        uuid.New(),
		UserID:    userID,
		Name:      name,
		Type:      categoryType,
		Color:     color,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// Update updates the category
func (c *Category) Update(name string, color string) {
	c.Name = name
	c.Color = color
	c.UpdatedAt = time.Now()
}
