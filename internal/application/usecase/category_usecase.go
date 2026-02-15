package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"backend-budget-tracker/internal/application/port/input"
	"backend-budget-tracker/internal/domain/entity"
	"backend-budget-tracker/internal/domain/repository"
	"backend-budget-tracker/internal/domain/valueobject"
	"github.com/google/uuid"
)

var (
	ErrCategoryNotFound = errors.New("category not found")
	ErrCategoryExists   = errors.New("category with this name already exists")
	ErrHasTransactions  = errors.New("category has transactions and cannot be deleted")
)

// CategoryUseCase implements the category management business logic
type CategoryUseCase struct {
	categoryRepo repository.CategoryRepository
}

// NewCategoryUseCase creates a new category use case
func NewCategoryUseCase(categoryRepo repository.CategoryRepository) *CategoryUseCase {
	return &CategoryUseCase{
		categoryRepo: categoryRepo,
	}
}

// CreateCategory creates a new category
func (uc *CategoryUseCase) CreateCategory(ctx context.Context, userID uuid.UUID, req input.CreateCategoryRequest) (*input.CategoryResponse, error) {
	// Check if category with same name exists
	exists, err := uc.categoryRepo.ExistsByName(userID, req.Name)
	if err != nil {
		return nil, fmt.Errorf("failed to check category existence: %w", err)
	}
	if exists {
		return nil, ErrCategoryExists
	}

	// Set default color if not provided
	color := req.Color
	if color == "" {
		color = "#000000"
	}

	// Create category entity
	category := &entity.Category{
		ID:        uuid.New(),
		UserID:    userID,
		Name:      req.Name,
		Type:      valueobject.TransactionType(req.Type),
		Color:     color,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Save category
	if err := uc.categoryRepo.Create(category); err != nil {
		return nil, fmt.Errorf("failed to create category: %w", err)
	}

	return uc.toCategoryResponse(category), nil
}

// GetCategory retrieves a category by ID
func (uc *CategoryUseCase) GetCategory(ctx context.Context, userID, categoryID uuid.UUID) (*input.CategoryResponse, error) {
	category, err := uc.categoryRepo.FindByID(categoryID)
	if err != nil {
		return nil, ErrCategoryNotFound
	}

	// Check ownership
	if category.UserID != userID {
		return nil, ErrCategoryNotFound
	}

	return uc.toCategoryResponse(category), nil
}

// ListCategories retrieves a list of categories for a user
func (uc *CategoryUseCase) ListCategories(ctx context.Context, userID uuid.UUID, req input.ListCategoriesRequest) (*input.ListCategoriesResponse, error) {
	// Set default pagination
	if req.Page == 0 {
		req.Page = 1
	}

	var categories []*entity.Category
	var err error

	// Build query based on filters
	if req.Type != "" {
		categories, err = uc.categoryRepo.FindByUserIDAndType(userID, valueobject.TransactionType(req.Type))
	} else {
		categories, err = uc.categoryRepo.FindByUserID(userID)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to list categories: %w", err)
	}

	// Convert to response
	categoryResponses := make([]*input.CategoryResponse, len(categories))
	for i, c := range categories {
		categoryResponses[i] = uc.toCategoryResponse(c)
	}

	return &input.ListCategoriesResponse{
		Categories: categoryResponses,
		Total:      int64(len(categories)),
		Page:       req.Page,
		PageSize:   len(categories),
		TotalPages: 1,
	}, nil
}

// UpdateCategory updates a category
func (uc *CategoryUseCase) UpdateCategory(ctx context.Context, userID, categoryID uuid.UUID, req input.UpdateCategoryRequest) (*input.CategoryResponse, error) {
	category, err := uc.categoryRepo.FindByID(categoryID)
	if err != nil {
		return nil, ErrCategoryNotFound
	}

	// Check ownership
	if category.UserID != userID {
		return nil, ErrCategoryNotFound
	}

	// Update fields if provided
	if req.Name != nil {
		// Check if new name conflicts with existing category
		exists, err := uc.categoryRepo.ExistsByName(userID, *req.Name)
		if err != nil {
			return nil, fmt.Errorf("failed to check category existence: %w", err)
		}
		if exists && *req.Name != category.Name {
			return nil, ErrCategoryExists
		}
		category.Name = *req.Name
	}
	if req.Color != nil {
		category.Color = *req.Color
	}

	category.UpdatedAt = time.Now()

	// Update category
	if err := uc.categoryRepo.Update(category); err != nil {
		return nil, fmt.Errorf("failed to update category: %w", err)
	}

	return uc.toCategoryResponse(category), nil
}

// DeleteCategory deletes a category
func (uc *CategoryUseCase) DeleteCategory(ctx context.Context, userID, categoryID uuid.UUID) error {
	category, err := uc.categoryRepo.FindByID(categoryID)
	if err != nil {
		return ErrCategoryNotFound
	}

	// Check ownership
	if category.UserID != userID {
		return ErrCategoryNotFound
	}

	// Check if category has transactions
	hasTransactions, err := uc.categoryRepo.HasTransactions(categoryID)
	if err != nil {
		return fmt.Errorf("failed to check transactions: %w", err)
	}
	if hasTransactions {
		return ErrHasTransactions
	}

	// Delete category
	if err := uc.categoryRepo.Delete(categoryID); err != nil {
		return fmt.Errorf("failed to delete category: %w", err)
	}

	return nil
}

// toCategoryResponse converts a category entity to a category response
func (uc *CategoryUseCase) toCategoryResponse(category *entity.Category) *input.CategoryResponse {
	return &input.CategoryResponse{
		ID:        category.ID,
		UserID:    category.UserID,
		Name:      category.Name,
		Type:      string(category.Type),
		Color:     category.Color,
		CreatedAt: category.CreatedAt.Format(time.RFC3339),
		UpdatedAt: category.UpdatedAt.Format(time.RFC3339),
	}
}
