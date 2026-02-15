package input

import (
	"context"

	"github.com/google/uuid"
)

// AuthInputPort defines the interface for authentication use cases
type AuthInputPort interface {
	// Register registers a new user
	Register(ctx context.Context, req RegisterRequest) (*AuthResponse, error)

	// Login authenticates a user and returns tokens
	Login(ctx context.Context, req LoginRequest) (*AuthResponse, error)

	// RefreshToken refreshes an access token using a refresh token
	RefreshToken(ctx context.Context, req RefreshTokenRequest) (*AuthResponse, error)

	// Logout logs out a user by invalidating the refresh token
	Logout(ctx context.Context, userID uuid.UUID) error

	// ValidateToken validates an access token and returns the user ID
	ValidateToken(ctx context.Context, token string) (*TokenPayload, error)
}

// RegisterRequest represents a registration request
type RegisterRequest struct {
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=8"`
	FirstName string `json:"first_name" validate:"required"`
	LastName  string `json:"last_name" validate:"required"`
}

// LoginRequest represents a login request
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// RefreshTokenRequest represents a refresh token request
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// AuthResponse represents an authentication response
type AuthResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	TokenType    string `json:"token_type"`
	User         *UserResponse
}

// UserResponse represents a user response
type UserResponse struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Role      string    `json:"role"`
	CreatedAt string    `json:"created_at"`
}

// TokenPayload represents the payload of a JWT token
type TokenPayload struct {
	UserID uuid.UUID `json:"user_id"`
	Email  string    `json:"email"`
	Role   string    `json:"role"`
}
