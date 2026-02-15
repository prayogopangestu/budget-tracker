package unit

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"backend-budget-tracker/internal/domain/entity"
	"backend-budget-tracker/internal/domain/repository"
	"backend-budget-tracker/internal/domain/valueobject"
)

// MockTransactionRepository is a mock implementation of TransactionRepository
type MockTransactionRepository struct {
	mock.Mock
}

func (m *MockTransactionRepository) Create(transaction *entity.Transaction) error {
	args := m.Called(transaction)
	return args.Error(0)
}

func (m *MockTransactionRepository) FindByID(id uuid.UUID) (*entity.Transaction, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Transaction), args.Error(1)
}

func (m *MockTransactionRepository) FindByUserID(userID uuid.UUID, limit, offset int) ([]*entity.Transaction, error) {
	args := m.Called(userID, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Transaction), args.Error(1)
}

func (m *MockTransactionRepository) FindByUserIDAndDateRange(userID uuid.UUID, startDate, endDate time.Time, limit, offset int) ([]*entity.Transaction, error) {
	args := m.Called(userID, startDate, endDate, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Transaction), args.Error(1)
}

func (m *MockTransactionRepository) FindByCategoryID(categoryID uuid.UUID, limit, offset int) ([]*entity.Transaction, error) {
	args := m.Called(categoryID, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Transaction), args.Error(1)
}

func (m *MockTransactionRepository) FindByUserIDAndType(userID uuid.UUID, transactionType valueobject.TransactionType, limit, offset int) ([]*entity.Transaction, error) {
	args := m.Called(userID, transactionType, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Transaction), args.Error(1)
}

func (m *MockTransactionRepository) Update(transaction *entity.Transaction) error {
	args := m.Called(transaction)
	return args.Error(0)
}

func (m *MockTransactionRepository) Delete(id uuid.UUID) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockTransactionRepository) GetSummary(userID uuid.UUID, startDate, endDate time.Time) (*repository.TransactionSummary, error) {
	args := m.Called(userID, startDate, endDate)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.TransactionSummary), args.Error(1)
}

func (m *MockTransactionRepository) GetCategorySummary(userID uuid.UUID, startDate, endDate time.Time) ([]*repository.CategorySummary, error) {
	args := m.Called(userID, startDate, endDate)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.CategorySummary), args.Error(1)
}

// TestTransactionCreation tests transaction creation
func TestTransactionCreation(t *testing.T) {
	mockRepo := new(MockTransactionRepository)

	money := valueobject.NewMoney(100.50)
	transDate, _ := time.Parse("2006-01-02", "2024-01-15")

	transaction := &entity.Transaction{
		ID:              uuid.New(),
		UserID:          uuid.New(),
		CategoryID:      uuid.New(),
		Amount:          money,
		Type:            valueobject.TransactionTypeExpense,
		Description:     "Test transaction",
		TransactionDate: transDate,
	}

	mockRepo.On("Create", mock.AnythingOfType("*entity.Transaction")).Return(nil)

	err := mockRepo.Create(transaction)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

// TestTransactionFindByID tests finding a transaction by ID
func TestTransactionFindByID(t *testing.T) {
	mockRepo := new(MockTransactionRepository)

	transID := uuid.New()
	money := valueobject.NewMoney(100.50)
	transDate, _ := time.Parse("2006-01-02", "2024-01-15")

	expectedTransaction := &entity.Transaction{
		ID:              transID,
		UserID:          uuid.New(),
		CategoryID:      uuid.New(),
		Amount:          money,
		Type:            valueobject.TransactionTypeExpense,
		Description:     "Test transaction",
		TransactionDate: transDate,
	}

	mockRepo.On("FindByID", transID).Return(expectedTransaction, nil)

	transaction, err := mockRepo.FindByID(transID)

	assert.NoError(t, err)
	assert.NotNil(t, transaction)
	assert.Equal(t, transID, transaction.ID)
	mockRepo.AssertExpectations(t)
}

// TestTransactionFindByUserID tests finding transactions by user ID
func TestTransactionFindByUserID(t *testing.T) {
	mockRepo := new(MockTransactionRepository)

	userID := uuid.New()
	money := valueobject.NewMoney(100.50)
	transDate, _ := time.Parse("2006-01-02", "2024-01-15")

	expectedTransactions := []*entity.Transaction{
		{
			ID:              uuid.New(),
			UserID:          userID,
			CategoryID:      uuid.New(),
			Amount:          money,
			Type:            valueobject.TransactionTypeExpense,
			Description:     "Transaction 1",
			TransactionDate: transDate,
		},
		{
			ID:              uuid.New(),
			UserID:          userID,
			CategoryID:      uuid.New(),
			Amount:          money,
			Type:            valueobject.TransactionTypeIncome,
			Description:     "Transaction 2",
			TransactionDate: transDate,
		},
	}

	mockRepo.On("FindByUserID", userID, 10, 0).Return(expectedTransactions, nil)

	transactions, err := mockRepo.FindByUserID(userID, 10, 0)

	assert.NoError(t, err)
	assert.NotNil(t, transactions)
	assert.Len(t, transactions, 2)
	mockRepo.AssertExpectations(t)
}

// TestTransactionUpdate tests updating a transaction
func TestTransactionUpdate(t *testing.T) {
	mockRepo := new(MockTransactionRepository)

	money := valueobject.NewMoney(150.00)
	transDate, _ := time.Parse("2006-01-02", "2024-01-15")

	transaction := &entity.Transaction{
		ID:              uuid.New(),
		UserID:          uuid.New(),
		CategoryID:      uuid.New(),
		Amount:          money,
		Type:            valueobject.TransactionTypeExpense,
		Description:     "Updated transaction",
		TransactionDate: transDate,
	}

	mockRepo.On("Update", mock.AnythingOfType("*entity.Transaction")).Return(nil)

	err := mockRepo.Update(transaction)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

// TestTransactionDelete tests deleting a transaction
func TestTransactionDelete(t *testing.T) {
	mockRepo := new(MockTransactionRepository)

	transID := uuid.New()

	mockRepo.On("Delete", transID).Return(nil)

	err := mockRepo.Delete(transID)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

// TestTransactionGetSummary tests getting transaction summary
func TestTransactionGetSummary(t *testing.T) {
	mockRepo := new(MockTransactionRepository)

	userID := uuid.New()
	startDate, _ := time.Parse("2006-01-02", "2024-01-01")
	endDate, _ := time.Parse("2006-01-02", "2024-01-31")

	expectedSummary := &repository.TransactionSummary{
		TotalIncome:  valueobject.NewMoney(1000.00),
		TotalExpense: valueobject.NewMoney(500.00),
		Balance:      valueobject.NewMoney(500.00),
		Count:        10,
	}

	mockRepo.On("GetSummary", userID, startDate, endDate).Return(expectedSummary, nil)

	summary, err := mockRepo.GetSummary(userID, startDate, endDate)

	assert.NoError(t, err)
	assert.NotNil(t, summary)
	assert.Equal(t, 1000.00, summary.TotalIncome.Amount())
	assert.Equal(t, 500.00, summary.TotalExpense.Amount())
	assert.Equal(t, 500.00, summary.Balance.Amount())
	mockRepo.AssertExpectations(t)
}

// TestMoneyValueObject tests the Money value object
func TestMoneyValueObject(t *testing.T) {
	// Test valid money
	money := valueobject.NewMoney(100.50)
	assert.NotNil(t, money)
	assert.Equal(t, 100.50, money.Amount())

	// Test negative amount
	negativeMoney := valueobject.NewMoney(-100.50)
	assert.True(t, negativeMoney.IsNegative())

	// Test zero amount
	zeroMoney := valueobject.NewMoney(0)
	assert.True(t, zeroMoney.IsZero())

	// Test positive amount
	positiveMoney := valueobject.NewMoney(100.50)
	assert.True(t, positiveMoney.IsPositive())

	// Test addition
	money1 := valueobject.NewMoney(100.00)
	money2 := valueobject.NewMoney(50.00)
	sum := money1.Add(money2)
	assert.Equal(t, 150.00, sum.Amount())

	// Test subtraction
	diff := money1.Subtract(money2)
	assert.Equal(t, 50.00, diff.Amount())

	// Test multiplication
	multiplied := money1.Multiply(2.0)
	assert.Equal(t, 200.00, multiplied.Amount())
}

// TestTransactionType tests TransactionType value object
func TestTransactionType(t *testing.T) {
	// Test valid types
	income, err := valueobject.NewTransactionType("income")
	assert.NoError(t, err)
	assert.Equal(t, valueobject.TransactionTypeIncome, income)

	expense, err := valueobject.NewTransactionType("expense")
	assert.NoError(t, err)
	assert.Equal(t, valueobject.TransactionTypeExpense, expense)

	// Test invalid type
	_, err = valueobject.NewTransactionType("invalid")
	assert.Error(t, err)
}
