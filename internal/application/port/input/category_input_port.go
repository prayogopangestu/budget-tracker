package input

import (
	"context"

	"github.com/google/uuid"
)

// CategoryInputPort defines the interface for category use cases
type CategoryInputPort interface {
	// CreateCategory creates a new category
	CreateCategory(ctx context.Context, userID uuid.UUID, req CreateCategoryRequest) (*CategoryResponse, error)

	// GetCategory retrieves a category by ID
	GetCategory(ctx context.Context, userID, categoryID uuid.UUID) (*CategoryResponse, error)

	// ListCategories retrieves a list of categories for a user
	ListCategories(ctx context.Context, userID uuid.UUID, req ListCategoriesRequest) (*ListCategoriesResponse, error)

	// UpdateCategory updates a category
	UpdateCategory(ctx context.Context, userID, categoryID uuid.UUID, req UpdateCategoryRequest) (*CategoryResponse, error)

	// DeleteCategory deletes a category
	DeleteCategory(ctx context.Context, userID, categoryID uuid.UUID) error
}

// CreateCategoryRequest represents a create category request
type CreateCategoryRequest struct {
	Name  string `json:"name" validate:"required,min=1,max=100"`
	Type  string `json:"type" validate:"required,oneof=income expense"`
	Color string `json:"color" validate:"omitempty,hexcolor,len=7"`
}

// UpdateCategoryRequest represents an update category request
type UpdateCategoryRequest struct {
	Name  *string `json:"name,omitempty" validate:"omitempty,min=1,max=100"`
	Color *string `json:"color,omitempty" validate:"omitempty,hexcolor,len=7"`
}

// ListCategoriesRequest represents a list categories request
type ListCategoriesRequest struct {
	Page int    `json:"page" validate:"min=1"`
	Type string `json:"type,omitempty" validate:"omitempty,oneof=income expense"`
}

// CategoryResponse represents a category response
type CategoryResponse struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Color     string    `json:"color"`
	CreatedAt string    `json:"created_at"`
	UpdatedAt string    `json:"updated_at"`
}

// ListCategoriesResponse represents a list categories response
type ListCategoriesResponse struct {
	Categories []*CategoryResponse `json:"categories"`
	Total      int64               `json:"total"`
	Page       int                 `json:"page"`
	PageSize   int                 `json:"page_size"`
	TotalPages int                 `json:"total_pages"`
}
