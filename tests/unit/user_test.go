package unit

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"backend-budget-tracker/internal/domain/entity"
	domainError "backend-budget-tracker/internal/domain/error"
	"backend-budget-tracker/internal/domain/valueobject"
)

// MockUserRepository is a mock implementation of UserRepository
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *entity.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.User), args.Error(1)
}

func (m *MockUserRepository) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.User), args.Error(1)
}

func (m *MockUserRepository) Update(ctx context.Context, user *entity.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserRepository) List(ctx context.Context, limit, offset int) ([]*entity.User, error) {
	args := m.Called(ctx, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.User), args.Error(1)
}

// TestUserCreation tests user creation
func TestUserCreation(t *testing.T) {
	mockRepo := new(MockUserRepository)
	ctx := context.Background()

	user := &entity.User{
		ID:           uuid.New(),
		Email:        "test@example.com",
		FirstName:    "John",
		LastName:     "Doe",
		PasswordHash: "hashedpassword",
		Role:         valueobject.RoleUser,
	}

	mockRepo.On("Create", ctx, mock.AnythingOfType("*entity.User")).Return(nil)

	err := mockRepo.Create(ctx, user)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

// TestUserFindByID tests finding a user by ID
func TestUserFindByID(t *testing.T) {
	mockRepo := new(MockUserRepository)
	ctx := context.Background()

	userID := uuid.New()
	expectedUser := &entity.User{
		ID:           userID,
		Email:        "test@example.com",
		FirstName:    "John",
		LastName:     "Doe",
		PasswordHash: "hashedpassword",
		Role:         valueobject.RoleUser,
	}

	mockRepo.On("FindByID", ctx, userID).Return(expectedUser, nil)

	user, err := mockRepo.FindByID(ctx, userID)

	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, userID, user.ID)
	assert.Equal(t, "test@example.com", user.Email)
	mockRepo.AssertExpectations(t)
}

// TestUserFindByEmail tests finding a user by email
func TestUserFindByEmail(t *testing.T) {
	mockRepo := new(MockUserRepository)
	ctx := context.Background()

	email := "test@example.com"
	expectedUser := &entity.User{
		ID:           uuid.New(),
		Email:        email,
		FirstName:    "John",
		LastName:     "Doe",
		PasswordHash: "hashedpassword",
		Role:         valueobject.RoleUser,
	}

	mockRepo.On("FindByEmail", ctx, email).Return(expectedUser, nil)

	user, err := mockRepo.FindByEmail(ctx, email)

	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, email, user.Email)
	mockRepo.AssertExpectations(t)
}

// TestUserUpdate tests updating a user
func TestUserUpdate(t *testing.T) {
	mockRepo := new(MockUserRepository)
	ctx := context.Background()

	user := &entity.User{
		ID:           uuid.New(),
		Email:        "test@example.com",
		FirstName:    "Jane",
		LastName:     "Smith",
		PasswordHash: "hashedpassword",
		Role:         valueobject.RoleUser,
	}

	mockRepo.On("Update", ctx, mock.AnythingOfType("*entity.User")).Return(nil)

	err := mockRepo.Update(ctx, user)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

// TestUserDelete tests deleting a user
func TestUserDelete(t *testing.T) {
	mockRepo := new(MockUserRepository)
	ctx := context.Background()

	userID := uuid.New()

	mockRepo.On("Delete", ctx, userID).Return(nil)

	err := mockRepo.Delete(ctx, userID)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

// TestUserList tests listing users
func TestUserList(t *testing.T) {
	mockRepo := new(MockUserRepository)
	ctx := context.Background()

	expectedUsers := []*entity.User{
		{
			ID:           uuid.New(),
			Email:        "user1@example.com",
			FirstName:    "User",
			LastName:     "One",
			PasswordHash: "hashedpassword",
			Role:         valueobject.RoleUser,
		},
		{
			ID:           uuid.New(),
			Email:        "user2@example.com",
			FirstName:    "User",
			LastName:     "Two",
			PasswordHash: "hashedpassword",
			Role:         valueobject.RoleUser,
		},
	}

	mockRepo.On("List", ctx, 10, 0).Return(expectedUsers, nil)

	users, err := mockRepo.List(ctx, 10, 0)

	assert.NoError(t, err)
	assert.NotNil(t, users)
	assert.Len(t, users, 2)
	mockRepo.AssertExpectations(t)
}

// TestUserNotFound tests finding a non-existent user
func TestUserNotFound(t *testing.T) {
	mockRepo := new(MockUserRepository)
	ctx := context.Background()

	userID := uuid.New()

	mockRepo.On("FindByID", ctx, userID).Return(nil, domainError.ErrUserNotFound)

	user, err := mockRepo.FindByID(ctx, userID)

	assert.Error(t, err)
	assert.Nil(t, user)
	assert.Equal(t, domainError.ErrUserNotFound, err)
	mockRepo.AssertExpectations(t)
}
