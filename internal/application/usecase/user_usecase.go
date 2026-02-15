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
	"backend-budget-tracker/internal/infrastructure/auth"
	"github.com/google/uuid"
)

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrInvalidPassword   = errors.New("invalid password")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrCannotDeleteSelf  = errors.New("cannot delete your own account")
	ErrCannotModifyAdmin = errors.New("cannot modify admin account")
)

// UserUseCase implements the user management business logic
type UserUseCase struct {
	userRepo       repository.UserRepository
	passwordHasher *auth.PasswordHasher
}

// NewUserUseCase creates a new user use case
func NewUserUseCase(
	userRepo repository.UserRepository,
	passwordHasher *auth.PasswordHasher,
) *UserUseCase {
	return &UserUseCase{
		userRepo:       userRepo,
		passwordHasher: passwordHasher,
	}
}

// GetProfile retrieves the current user's profile
func (uc *UserUseCase) GetProfile(ctx context.Context, userID uuid.UUID) (*input.UserResponse, error) {
	user, err := uc.userRepo.FindByID(userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	return uc.toUserResponse(user), nil
}

// UpdateProfile updates the current user's profile
func (uc *UserUseCase) UpdateProfile(ctx context.Context, userID uuid.UUID, req input.UpdateUserRequest) (*input.UserResponse, error) {
	user, err := uc.userRepo.FindByID(userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	// Update fields if provided
	if req.FirstName != nil {
		user.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		user.LastName = *req.LastName
	}
	if req.Password != nil {
		passwordHash, err := uc.passwordHasher.Hash(*req.Password)
		if err != nil {
			return nil, fmt.Errorf("failed to hash password: %w", err)
		}
		user.PasswordHash = passwordHash
	}

	user.UpdatedAt = time.Now()

	if err := uc.userRepo.Update(user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return uc.toUserResponse(user), nil
}

// DeleteProfile deletes the current user's profile
func (uc *UserUseCase) DeleteProfile(ctx context.Context, userID uuid.UUID, req input.DeleteUserRequest) error {
	user, err := uc.userRepo.FindByID(userID)
	if err != nil {
		return ErrUserNotFound
	}

	// Verify password
	if !uc.passwordHasher.Verify(req.Password, user.PasswordHash) {
		return ErrInvalidPassword
	}

	// Delete user
	if err := uc.userRepo.Delete(userID); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}

// GetUserByID retrieves a user by ID (admin only)
func (uc *UserUseCase) GetUserByID(ctx context.Context, userID, targetID uuid.UUID) (*input.UserResponse, error) {
	// Check if requester is admin
	requester, err := uc.userRepo.FindByID(userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	if requester.Role != valueobject.RoleAdmin {
		return nil, ErrUnauthorized
	}

	target, err := uc.userRepo.FindByID(targetID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	return uc.toUserResponse(target), nil
}

// ListUsers retrieves a list of users (admin only)
func (uc *UserUseCase) ListUsers(ctx context.Context, userID uuid.UUID, req input.ListUsersRequest) (*input.ListUsersResponse, error) {
	// Check if requester is admin
	requester, err := uc.userRepo.FindByID(userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	if requester.Role != valueobject.RoleAdmin {
		return nil, ErrUnauthorized
	}

	// Set default pagination
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	// Get users
	users, err := uc.userRepo.List(req.PageSize, (req.Page-1)*req.PageSize)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	// Convert to response
	userResponses := make([]*input.UserResponse, len(users))
	for i, user := range users {
		userResponses[i] = uc.toUserResponse(user)
	}

	total := int64(len(users))
	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize > 0 {
		totalPages++
	}

	return &input.ListUsersResponse{
		Users:      userResponses,
		Total:      total,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
	}, nil
}

// toUserResponse converts a user entity to a user response
func (uc *UserUseCase) toUserResponse(user *entity.User) *input.UserResponse {
	return &input.UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Role:      string(user.Role),
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
	}
}
