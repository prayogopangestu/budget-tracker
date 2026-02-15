package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"backend-budget-tracker/internal/application/port/input"
	"backend-budget-tracker/internal/domain/entity"
	"backend-budget-tracker/internal/domain/repository"
	"backend-budget-tracker/internal/domain/service"
	"backend-budget-tracker/internal/domain/valueobject"
	"backend-budget-tracker/internal/infrastructure/messaging/kafka"
	"github.com/google/uuid"
)

var (
	ErrTransactionNotFound = errors.New("transaction not found")
	ErrInvalidCategory     = errors.New("invalid category")
	ErrInvalidDate         = errors.New("invalid date")
)

// TransactionUseCase implements the transaction business logic
type TransactionUseCase struct {
	transactionRepo    repository.TransactionRepository
	categoryRepo       repository.CategoryRepository
	transactionService *service.TransactionService
	kafkaProducer      *kafka.Producer
}

// NewTransactionUseCase creates a new transaction use case
func NewTransactionUseCase(
	transactionRepo repository.TransactionRepository,
	categoryRepo repository.CategoryRepository,
	transactionService *service.TransactionService,
	kafkaProducer *kafka.Producer,
) *TransactionUseCase {
	return &TransactionUseCase{
		transactionRepo:    transactionRepo,
		categoryRepo:       categoryRepo,
		transactionService: transactionService,
		kafkaProducer:      kafkaProducer,
	}
}

// CreateTransaction creates a new transaction
func (uc *TransactionUseCase) CreateTransaction(ctx context.Context, userID uuid.UUID, req input.CreateTransactionRequest) (*input.TransactionResponse, error) {
	// Parse date
	transactionDate, err := time.Parse("2006-01-02", req.TransactionDate)
	if err != nil {
		return nil, ErrInvalidDate
	}

	// Create transaction entity
	transaction := &entity.Transaction{
		ID:              uuid.New(),
		UserID:          userID,
		CategoryID:      req.CategoryID,
		Amount:          valueobject.NewMoney(req.Amount),
		Type:            valueobject.TransactionType(req.Type),
		Description:     req.Description,
		TransactionDate: transactionDate,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	// Validate transaction
	if err := uc.transactionService.ValidateTransaction(transaction); err != nil {
		return nil, err
	}

	// Check budget limit
	if err := uc.transactionService.CheckBudgetLimit(transaction); err != nil {
		return nil, err
	}

	// Save transaction
	if err := uc.transactionRepo.Create(transaction); err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// Publish event
	uc.publishTransactionEvent("transaction.created", transaction)

	return uc.toTransactionResponse(transaction), nil
}

// GetTransaction retrieves a transaction by ID
func (uc *TransactionUseCase) GetTransaction(ctx context.Context, userID, transactionID uuid.UUID) (*input.TransactionResponse, error) {
	transaction, err := uc.transactionRepo.FindByID(transactionID)
	if err != nil {
		return nil, ErrTransactionNotFound
	}

	// Check ownership
	if transaction.UserID != userID {
		return nil, ErrTransactionNotFound
	}

	return uc.toTransactionResponse(transaction), nil
}

// ListTransactions retrieves a list of transactions for a user
func (uc *TransactionUseCase) ListTransactions(ctx context.Context, userID uuid.UUID, req input.ListTransactionsRequest) (*input.ListTransactionsResponse, error) {
	// Set default pagination
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	var transactions []*entity.Transaction
	var err error

	// Build query based on filters
	if req.StartDate != nil && req.EndDate != nil {
		startDate, _ := time.Parse("2006-01-02", *req.StartDate)
		endDate, _ := time.Parse("2006-01-02", *req.EndDate)
		transactions, err = uc.transactionRepo.FindByUserIDAndDateRange(
			userID, startDate, endDate, req.PageSize, (req.Page-1)*req.PageSize,
		)
	} else if req.Type != nil {
		transactions, err = uc.transactionRepo.FindByUserIDAndType(
			userID, valueobject.TransactionType(*req.Type), req.PageSize, (req.Page-1)*req.PageSize,
		)
	} else {
		transactions, err = uc.transactionRepo.FindByUserID(
			userID, req.PageSize, (req.Page-1)*req.PageSize,
		)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to list transactions: %w", err)
	}

	// Convert to response
	transactionResponses := make([]*input.TransactionResponse, len(transactions))
	for i, t := range transactions {
		transactionResponses[i] = uc.toTransactionResponse(t)
	}

	return &input.ListTransactionsResponse{
		Transactions: transactionResponses,
		Total:        int64(len(transactions)),
		Page:         req.Page,
		PageSize:     req.PageSize,
		TotalPages:   1, // Simplified for now
	}, nil
}

// UpdateTransaction updates a transaction
func (uc *TransactionUseCase) UpdateTransaction(ctx context.Context, userID, transactionID uuid.UUID, req input.UpdateTransactionRequest) (*input.TransactionResponse, error) {
	transaction, err := uc.transactionRepo.FindByID(transactionID)
	if err != nil {
		return nil, ErrTransactionNotFound
	}

	// Check ownership
	if transaction.UserID != userID {
		return nil, ErrTransactionNotFound
	}

	// Update fields if provided
	if req.CategoryID != nil {
		transaction.CategoryID = *req.CategoryID
	}
	if req.Amount != nil {
		transaction.Amount = valueobject.NewMoney(*req.Amount)
	}
	if req.Description != nil {
		transaction.Description = *req.Description
	}
	if req.TransactionDate != nil {
		date, err := time.Parse("2006-01-02", *req.TransactionDate)
		if err != nil {
			return nil, ErrInvalidDate
		}
		transaction.TransactionDate = date
	}

	transaction.UpdatedAt = time.Now()

	// Validate transaction
	if err := uc.transactionService.ValidateTransaction(transaction); err != nil {
		return nil, err
	}

	// Update transaction
	if err := uc.transactionRepo.Update(transaction); err != nil {
		return nil, fmt.Errorf("failed to update transaction: %w", err)
	}

	// Publish event
	uc.publishTransactionEvent("transaction.updated", transaction)

	return uc.toTransactionResponse(transaction), nil
}

// DeleteTransaction deletes a transaction
func (uc *TransactionUseCase) DeleteTransaction(ctx context.Context, userID, transactionID uuid.UUID) error {
	transaction, err := uc.transactionRepo.FindByID(transactionID)
	if err != nil {
		return ErrTransactionNotFound
	}

	// Check ownership
	if transaction.UserID != userID {
		return ErrTransactionNotFound
	}

	// Delete transaction
	if err := uc.transactionRepo.Delete(transactionID); err != nil {
		return fmt.Errorf("failed to delete transaction: %w", err)
	}

	// Publish event
	uc.publishTransactionEvent("transaction.deleted", transaction)

	return nil
}

// GetSummary retrieves a summary of transactions
func (uc *TransactionUseCase) GetSummary(ctx context.Context, userID uuid.UUID, req input.GetSummaryRequest) (*input.TransactionSummaryResponse, error) {
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return nil, ErrInvalidDate
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return nil, ErrInvalidDate
	}

	summary, err := uc.transactionRepo.GetSummary(userID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get summary: %w", err)
	}

	return &input.TransactionSummaryResponse{
		TotalIncome:  summary.TotalIncome.Amount(),
		TotalExpense: summary.TotalExpense.Amount(),
		Balance:      summary.Balance.Amount(),
		Count:        summary.Count,
	}, nil
}

// toTransactionResponse converts a transaction entity to a transaction response
func (uc *TransactionUseCase) toTransactionResponse(transaction *entity.Transaction) *input.TransactionResponse {
	// Get category name
	category, _ := uc.categoryRepo.FindByID(transaction.CategoryID)
	categoryName := ""
	if category != nil {
		categoryName = category.Name
	}

	return &input.TransactionResponse{
		ID:              transaction.ID,
		UserID:          transaction.UserID,
		CategoryID:      transaction.CategoryID,
		CategoryName:    categoryName,
		Amount:          transaction.Amount.Amount(),
		Currency:        "USD",
		Type:            string(transaction.Type),
		Description:     transaction.Description,
		TransactionDate: transaction.TransactionDate.Format("2006-01-02"),
		CreatedAt:       transaction.CreatedAt.Format(time.RFC3339),
		UpdatedAt:       transaction.UpdatedAt.Format(time.RFC3339),
	}
}

// publishTransactionEvent publishes a transaction event to Kafka
func (uc *TransactionUseCase) publishTransactionEvent(eventType string, transaction *entity.Transaction) {
	if uc.kafkaProducer != nil {
		// TODO: Implement proper event publishing
		_ = uc.kafkaProducer.Publish(context.Background(), eventType, transaction.ID.String(), map[string]interface{}{
			"transaction_id": transaction.ID,
			"user_id":       transaction.UserID,
			"amount":        transaction.Amount.Amount(),
			"type":          string(transaction.Type),
			"timestamp":     time.Now().Unix(),
		})
	}
}
