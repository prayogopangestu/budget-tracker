package input

import (
	"context"

	"github.com/google/uuid"
)

// UserInputPort defines the interface for user management use cases
type UserInputPort interface {
	// GetProfile retrieves the current user's profile
	GetProfile(ctx context.Context, userID uuid.UUID) (*UserResponse, error)

	// UpdateProfile updates the current user's profile
	UpdateProfile(ctx context.Context, userID uuid.UUID, req UpdateUserRequest) (*UserResponse, error)

	// DeleteProfile deletes the current user's profile
	DeleteProfile(ctx context.Context, userID uuid.UUID, req DeleteUserRequest) error

	// GetUserByID retrieves a user by ID (admin only)
	GetUserByID(ctx context.Context, userID uuid.UUID, targetID uuid.UUID) (*UserResponse, error)

	// ListUsers retrieves a list of users (admin only)
	ListUsers(ctx context.Context, userID uuid.UUID, req ListUsersRequest) (*ListUsersResponse, error)
}

// UpdateUserRequest represents an update user request
type UpdateUserRequest struct {
	FirstName *string `json:"first_name,omitempty" validate:"omitempty,min=1"`
	LastName  *string `json:"last_name,omitempty" validate:"omitempty,min=1"`
	Password  *string `json:"password,omitempty" validate:"omitempty,min=8"`
}

// DeleteUserRequest represents a delete user request
type DeleteUserRequest struct {
	Password string `json:"password" validate:"required"`
}

// ListUsersRequest represents a list users request
type ListUsersRequest struct {
	Page     int    `json:"page" validate:"min=1"`
	PageSize int    `json:"page_size" validate:"min=1,max=100"`
	Search   string `json:"search,omitempty"`
}

// ListUsersResponse represents a list users response
type ListUsersResponse struct {
	Users      []*UserResponse `json:"users"`
	Total      int64           `json:"total"`
	Page       int             `json:"page"`
	PageSize   int             `json:"page_size"`
	TotalPages int             `json:"total_pages"`
}
