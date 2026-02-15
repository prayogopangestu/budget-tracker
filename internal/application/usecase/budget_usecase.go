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
	"backend-budget-tracker/internal/infrastructure/messaging/kafka"
	"github.com/google/uuid"
)

var (
	ErrBudgetNotFound   = errors.New("budget not found")
	ErrInvalidDateRange = errors.New("invalid date range")
)

// BudgetUseCase implements the budget management business logic
type BudgetUseCase struct {
	budgetRepo    repository.BudgetRepository
	categoryRepo  repository.CategoryRepository
	kafkaProducer *kafka.Producer
}

// NewBudgetUseCase creates a new budget use case
func NewBudgetUseCase(
	budgetRepo repository.BudgetRepository,
	categoryRepo repository.CategoryRepository,
	kafkaProducer *kafka.Producer,
) *BudgetUseCase {
	return &BudgetUseCase{
		budgetRepo:    budgetRepo,
		categoryRepo:  categoryRepo,
		kafkaProducer: kafkaProducer,
	}
}

// CreateBudget creates a new budget
func (uc *BudgetUseCase) CreateBudget(ctx context.Context, userID uuid.UUID, req input.CreateBudgetRequest) (*input.BudgetResponse, error) {
	// Parse dates
	periodStart, err := time.Parse("2006-01-02", req.PeriodStart)
	if err != nil {
		return nil, ErrInvalidDateRange
	}

	periodEnd, err := time.Parse("2006-01-02", req.PeriodEnd)
	if err != nil {
		return nil, ErrInvalidDateRange
	}

	// Validate date range
	if periodStart.After(periodEnd) {
		return nil, ErrInvalidDateRange
	}

	// Validate category if provided
	categoryID := uuid.Nil
	if req.CategoryID != nil {
		category, err := uc.categoryRepo.FindByID(*req.CategoryID)
		if err != nil {
			return nil, fmt.Errorf("category not found")
		}
		if category.UserID != userID {
			return nil, fmt.Errorf("category not found")
		}
		categoryID = *req.CategoryID
	}

	// Create budget entity
	budget := &entity.Budget{
		ID:          uuid.New(),
		UserID:      userID,
		CategoryID:  categoryID,
		Name:        req.Name,
		Amount:      valueobject.NewMoney(req.Amount),
		PeriodStart: periodStart,
		PeriodEnd:   periodEnd,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Save budget
	if err := uc.budgetRepo.Create(budget); err != nil {
		return nil, fmt.Errorf("failed to create budget: %w", err)
	}

	return uc.toBudgetResponse(budget), nil
}

// GetBudget retrieves a budget by ID
func (uc *BudgetUseCase) GetBudget(ctx context.Context, userID, budgetID uuid.UUID) (*input.BudgetResponse, error) {
	budget, err := uc.budgetRepo.FindByID(budgetID)
	if err != nil {
		return nil, ErrBudgetNotFound
	}

	// Check ownership
	if budget.UserID != userID {
		return nil, ErrBudgetNotFound
	}

	return uc.toBudgetResponse(budget), nil
}

// ListBudgets retrieves a list of budgets for a user
func (uc *BudgetUseCase) ListBudgets(ctx context.Context, userID uuid.UUID, req input.ListBudgetsRequest) (*input.ListBudgetsResponse, error) {
	// Set default pagination
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	budgets, err := uc.budgetRepo.FindByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list budgets: %w", err)
	}

	// Filter by category if provided
	var filteredBudgets []*entity.Budget
	if req.CategoryID != nil {
		for _, b := range budgets {
			if b.CategoryID == *req.CategoryID {
				filteredBudgets = append(filteredBudgets, b)
			}
		}
	} else {
		filteredBudgets = budgets
	}

	// Apply pagination
	start := (req.Page - 1) * req.PageSize
	end := start + req.PageSize
	if end > len(filteredBudgets) {
		end = len(filteredBudgets)
	}
	if start >= len(filteredBudgets) {
		filteredBudgets = []*entity.Budget{}
	} else {
		filteredBudgets = filteredBudgets[start:end]
	}

	// Convert to response
	budgetResponses := make([]*input.BudgetResponse, len(filteredBudgets))
	for i, b := range filteredBudgets {
		budgetResponses[i] = uc.toBudgetResponse(b)
	}

	total := int64(len(budgets))
	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize > 0 {
		totalPages++
	}

	return &input.ListBudgetsResponse{
		Budgets:    budgetResponses,
		Total:      total,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
	}, nil
}

// UpdateBudget updates a budget
func (uc *BudgetUseCase) UpdateBudget(ctx context.Context, userID, budgetID uuid.UUID, req input.UpdateBudgetRequest) (*input.BudgetResponse, error) {
	budget, err := uc.budgetRepo.FindByID(budgetID)
	if err != nil {
		return nil, ErrBudgetNotFound
	}

	// Check ownership
	if budget.UserID != userID {
		return nil, ErrBudgetNotFound
	}

	// Update fields if provided
	if req.Name != nil {
		budget.Name = *req.Name
	}
	if req.Amount != nil {
		budget.Amount = valueobject.NewMoney(*req.Amount)
	}
	if req.PeriodStart != nil {
		periodStart, err := time.Parse("2006-01-02", *req.PeriodStart)
		if err != nil {
			return nil, ErrInvalidDateRange
		}
		budget.PeriodStart = periodStart
	}
	if req.PeriodEnd != nil {
		periodEnd, err := time.Parse("2006-01-02", *req.PeriodEnd)
		if err != nil {
			return nil, ErrInvalidDateRange
		}
		budget.PeriodEnd = periodEnd
	}

	// Validate date range
	if budget.PeriodStart.After(budget.PeriodEnd) {
		return nil, ErrInvalidDateRange
	}

	budget.UpdatedAt = time.Now()

	// Update budget
	if err := uc.budgetRepo.Update(budget); err != nil {
		return nil, fmt.Errorf("failed to update budget: %w", err)
	}

	return uc.toBudgetResponse(budget), nil
}

// DeleteBudget deletes a budget
func (uc *BudgetUseCase) DeleteBudget(ctx context.Context, userID, budgetID uuid.UUID) error {
	budget, err := uc.budgetRepo.FindByID(budgetID)
	if err != nil {
		return ErrBudgetNotFound
	}

	// Check ownership
	if budget.UserID != userID {
		return ErrBudgetNotFound
	}

	// Delete budget
	if err := uc.budgetRepo.Delete(budgetID); err != nil {
		return fmt.Errorf("failed to delete budget: %w", err)
	}

	return nil
}

// GetBudgetProgress retrieves the progress of budgets
func (uc *BudgetUseCase) GetBudgetProgress(ctx context.Context, userID uuid.UUID) ([]*input.BudgetProgressResponse, error) {
	progressList, err := uc.budgetRepo.GetAllProgress(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get budget progress: %w", err)
	}

	responses := make([]*input.BudgetProgressResponse, len(progressList))
	for i, p := range progressList {
		responses[i] = &input.BudgetProgressResponse{
			BudgetID:     p.BudgetID,
			BudgetName:   p.BudgetName,
			CategoryID:   &p.CategoryID,
			CategoryName: p.CategoryName,
			Amount:       p.BudgetAmount.Amount(),
			Spent:        p.SpentAmount.Amount(),
			Remaining:    p.Remaining.Amount(),
			Percentage:   p.Percentage,
			IsExceeded:   p.IsExceeded,
			PeriodStart:  p.PeriodStart.Format("2006-01-02"),
			PeriodEnd:    p.PeriodEnd.Format("2006-01-02"),
		}
	}

	return responses, nil
}

// toBudgetResponse converts a budget entity to a budget response
func (uc *BudgetUseCase) toBudgetResponse(budget *entity.Budget) *input.BudgetResponse {
	var categoryID *uuid.UUID
	if budget.CategoryID != uuid.Nil {
		categoryID = &budget.CategoryID
	}

	return &input.BudgetResponse{
		ID:          budget.ID,
		UserID:      budget.UserID,
		CategoryID:  categoryID,
		Name:        budget.Name,
		Amount:      budget.Amount.Amount(),
		Currency:    "USD",
		PeriodStart: budget.PeriodStart.Format("2006-01-02"),
		PeriodEnd:   budget.PeriodEnd.Format("2006-01-02"),
		IsActive:    budget.IsActive(),
		CreatedAt:   budget.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   budget.UpdatedAt.Format(time.RFC3339),
	}
}
