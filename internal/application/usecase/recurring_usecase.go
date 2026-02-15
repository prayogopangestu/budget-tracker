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
	ErrRecurringNotFound = errors.New("recurring transaction not found")
	ErrInvalidFrequency  = errors.New("invalid frequency")
)

// RecurringUseCase implements the recurring transaction business logic
type RecurringUseCase struct {
	recurringRepo   repository.RecurringTransactionRepository
	transactionRepo repository.TransactionRepository
	categoryRepo    repository.CategoryRepository
	kafkaProducer   *kafka.Producer
}

// NewRecurringUseCase creates a new recurring transaction use case
func NewRecurringUseCase(
	recurringRepo repository.RecurringTransactionRepository,
	transactionRepo repository.TransactionRepository,
	categoryRepo repository.CategoryRepository,
	kafkaProducer *kafka.Producer,
) *RecurringUseCase {
	return &RecurringUseCase{
		recurringRepo:   recurringRepo,
		transactionRepo: transactionRepo,
		categoryRepo:    categoryRepo,
		kafkaProducer:   kafkaProducer,
	}
}

// CreateRecurringTransaction creates a new recurring transaction
func (uc *RecurringUseCase) CreateRecurringTransaction(ctx context.Context, userID uuid.UUID, req input.CreateRecurringTransactionRequest) (*input.RecurringTransactionResponse, error) {
	// Parse date
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return nil, ErrInvalidDate
	}

	// Validate frequency
	if !isValidFrequency(req.Frequency) {
		return nil, ErrInvalidFrequency
	}

	// Create recurring transaction entity
	recurring := &entity.RecurringTransaction{
		ID:             uuid.New(),
		UserID:         userID,
		CategoryID:     req.CategoryID,
		Name:           req.Name,
		Amount:         valueobject.NewMoney(req.Amount),
		Type:           valueobject.TransactionType(req.Type),
		Frequency:      valueobject.Frequency(req.Frequency),
		NextOccurrence: startDate,
		Active:         true,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// Save recurring transaction
	if err := uc.recurringRepo.Create(recurring); err != nil {
		return nil, fmt.Errorf("failed to create recurring transaction: %w", err)
	}

	return uc.toRecurringTransactionResponse(recurring), nil
}

// GetRecurringTransaction retrieves a recurring transaction by ID
func (uc *RecurringUseCase) GetRecurringTransaction(ctx context.Context, userID, recurringID uuid.UUID) (*input.RecurringTransactionResponse, error) {
	recurring, err := uc.recurringRepo.FindByID(recurringID)
	if err != nil {
		return nil, ErrRecurringNotFound
	}

	// Check ownership
	if recurring.UserID != userID {
		return nil, ErrRecurringNotFound
	}

	return uc.toRecurringTransactionResponse(recurring), nil
}

// ListRecurringTransactions retrieves a list of recurring transactions for a user
func (uc *RecurringUseCase) ListRecurringTransactions(ctx context.Context, userID uuid.UUID, req input.ListRecurringTransactionsRequest) (*input.ListRecurringTransactionsResponse, error) {
	// Set default pagination
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	recurring, err := uc.recurringRepo.FindByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list recurring transactions: %w", err)
	}

	// Filter by type if provided
	var filtered []*entity.RecurringTransaction
	if req.Type != "" {
		for _, r := range recurring {
			if string(r.Type) == req.Type {
				filtered = append(filtered, r)
			}
		}
	} else {
		filtered = recurring
	}

	// Filter by active status if provided
	if req.Active != nil {
		var activeFiltered []*entity.RecurringTransaction
		for _, r := range filtered {
			if r.Active == *req.Active {
				activeFiltered = append(activeFiltered, r)
			}
		}
		filtered = activeFiltered
	}

	// Apply pagination
	start := (req.Page - 1) * req.PageSize
	end := start + req.PageSize
	if end > len(filtered) {
		end = len(filtered)
	}
	if start >= len(filtered) {
		filtered = []*entity.RecurringTransaction{}
	} else {
		filtered = filtered[start:end]
	}

	// Convert to response
	responses := make([]*input.RecurringTransactionResponse, len(filtered))
	for i, r := range filtered {
		responses[i] = uc.toRecurringTransactionResponse(r)
	}

	return &input.ListRecurringTransactionsResponse{
		RecurringTransactions: responses,
		Total:                 int64(len(filtered)),
		Page:                  req.Page,
		PageSize:              req.PageSize,
		TotalPages:            1,
	}, nil
}

// UpdateRecurringTransaction updates a recurring transaction
func (uc *RecurringUseCase) UpdateRecurringTransaction(ctx context.Context, userID, recurringID uuid.UUID, req input.UpdateRecurringTransactionRequest) (*input.RecurringTransactionResponse, error) {
	recurring, err := uc.recurringRepo.FindByID(recurringID)
	if err != nil {
		return nil, ErrRecurringNotFound
	}

	// Check ownership
	if recurring.UserID != userID {
		return nil, ErrRecurringNotFound
	}

	// Update fields if provided
	if req.CategoryID != nil {
		recurring.CategoryID = *req.CategoryID
	}
	if req.Name != nil {
		recurring.Name = *req.Name
	}
	if req.Amount != nil {
		recurring.Amount = valueobject.NewMoney(*req.Amount)
	}
	if req.Frequency != nil {
		if !isValidFrequency(*req.Frequency) {
			return nil, ErrInvalidFrequency
		}
		recurring.Frequency = valueobject.Frequency(*req.Frequency)
	}
	if req.Active != nil {
		recurring.Active = *req.Active
	}

	recurring.UpdatedAt = time.Now()

	// Update recurring transaction
	if err := uc.recurringRepo.Update(recurring); err != nil {
		return nil, fmt.Errorf("failed to update recurring transaction: %w", err)
	}

	return uc.toRecurringTransactionResponse(recurring), nil
}

// DeleteRecurringTransaction deletes a recurring transaction
func (uc *RecurringUseCase) DeleteRecurringTransaction(ctx context.Context, userID, recurringID uuid.UUID) error {
	recurring, err := uc.recurringRepo.FindByID(recurringID)
	if err != nil {
		return ErrRecurringNotFound
	}

	// Check ownership
	if recurring.UserID != userID {
		return ErrRecurringNotFound
	}

	// Delete recurring transaction
	if err := uc.recurringRepo.Delete(recurringID); err != nil {
		return fmt.Errorf("failed to delete recurring transaction: %w", err)
	}

	return nil
}

// SkipNextOccurrence skips the next occurrence of a recurring transaction
func (uc *RecurringUseCase) SkipNextOccurrence(ctx context.Context, userID, recurringID uuid.UUID) (*input.RecurringTransactionResponse, error) {
	recurring, err := uc.recurringRepo.FindByID(recurringID)
	if err != nil {
		return nil, ErrRecurringNotFound
	}

	// Check ownership
	if recurring.UserID != userID {
		return nil, ErrRecurringNotFound
	}

	// Calculate next occurrence
	nextOccurrence := recurring.Frequency.NextOccurrence(recurring.NextOccurrence)
	recurring.NextOccurrence = nextOccurrence
	recurring.UpdatedAt = time.Now()

	// Update recurring transaction
	if err := uc.recurringRepo.Update(recurring); err != nil {
		return nil, fmt.Errorf("failed to update recurring transaction: %w", err)
	}

	return uc.toRecurringTransactionResponse(recurring), nil
}

// ProcessDueTransactions processes all due recurring transactions
func (uc *RecurringUseCase) ProcessDueTransactions(ctx context.Context) error {
	now := time.Now()

	// Get all active recurring transactions with due dates
	recurring, err := uc.recurringRepo.FindDue()
	if err != nil {
		return fmt.Errorf("failed to find due recurring transactions: %w", err)
	}

	// Process each due transaction
	for _, r := range recurring {
		// Create transaction
		transaction := &entity.Transaction{
			ID:              uuid.New(),
			UserID:          r.UserID,
			CategoryID:      r.CategoryID,
			Amount:          r.Amount,
			Type:            r.Type,
			Description:     fmt.Sprintf("Recurring: %s", r.Name),
			TransactionDate: now,
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}

		if err := uc.transactionRepo.Create(transaction); err != nil {
			// Log error but continue processing others
			fmt.Printf("Failed to create transaction for recurring %s: %v\n", r.ID, err)
			continue
		}

		// Update next occurrence
		r.NextOccurrence = r.Frequency.NextOccurrence(r.NextOccurrence)
		r.UpdatedAt = time.Now()

		if err := uc.recurringRepo.Update(r); err != nil {
			fmt.Printf("Failed to update recurring transaction %s: %v\n", r.ID, err)
		}

		// Publish event
		uc.publishRecurringEvent("recurring.processed", r)
	}

	return nil
}

// toRecurringTransactionResponse converts a recurring transaction entity to a response
func (uc *RecurringUseCase) toRecurringTransactionResponse(recurring *entity.RecurringTransaction) *input.RecurringTransactionResponse {
	// Get category name
	category, _ := uc.categoryRepo.FindByID(recurring.CategoryID)
	categoryName := ""
	if category != nil {
		categoryName = category.Name
	}

	return &input.RecurringTransactionResponse{
		ID:             recurring.ID,
		UserID:         recurring.UserID,
		CategoryID:     recurring.CategoryID,
		CategoryName:   categoryName,
		Name:           recurring.Name,
		Amount:         recurring.Amount.Amount(),
		Currency:       "USD",
		Type:           string(recurring.Type),
		Frequency:      string(recurring.Frequency),
		NextOccurrence: recurring.NextOccurrence.Format("2006-01-02"),
		Active:         recurring.Active,
		CreatedAt:      recurring.CreatedAt.Format(time.RFC3339),
		UpdatedAt:      recurring.UpdatedAt.Format(time.RFC3339),
	}
}

// publishRecurringEvent publishes a recurring transaction event to Kafka
func (uc *RecurringUseCase) publishRecurringEvent(eventType string, recurring *entity.RecurringTransaction) {
	if uc.kafkaProducer != nil {
		_ = uc.kafkaProducer.Publish(context.Background(), eventType, recurring.ID.String(), map[string]interface{}{
			"recurring_id": recurring.ID,
			"user_id":      recurring.UserID,
			"amount":       recurring.Amount.Amount(),
			"type":         string(recurring.Type),
			"timestamp":    time.Now().Unix(),
		})
	}
}

// isValidFrequency checks if a frequency value is valid
func isValidFrequency(frequency string) bool {
	switch frequency {
	case "daily", "weekly", "biweekly", "monthly", "quarterly", "yearly":
		return true
	default:
		return false
	}
}
