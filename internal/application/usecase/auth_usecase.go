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
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidToken       = errors.New("invalid token")
	ErrTokenExpired       = errors.New("token expired")
)

// AuthUseCase implements the authentication business logic
type AuthUseCase struct {
	userRepo       repository.UserRepository
	jwtManager     *auth.JWTManager
	passwordHasher *auth.PasswordHasher
}

// NewAuthUseCase creates a new authentication use case
func NewAuthUseCase(
	userRepo repository.UserRepository,
	jwtManager *auth.JWTManager,
	passwordHasher *auth.PasswordHasher,
) *AuthUseCase {
	return &AuthUseCase{
		userRepo:       userRepo,
		jwtManager:     jwtManager,
		passwordHasher: passwordHasher,
	}
}

// Register registers a new user
func (uc *AuthUseCase) Register(ctx context.Context, req input.RegisterRequest) (*input.AuthResponse, error) {
	// Check if user already exists
	existingUser, _ := uc.userRepo.FindByEmail(req.Email)
	if existingUser != nil {
		return nil, ErrUserAlreadyExists
	}

	// Hash password
	passwordHash, err := uc.passwordHasher.Hash(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	user := &entity.User{
		ID:           uuid.New(),
		Email:        req.Email,
		PasswordHash: passwordHash,
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Role:         valueobject.RoleUser,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := uc.userRepo.Create(user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Generate tokens
	return uc.generateTokens(user)
}

// Login authenticates a user
func (uc *AuthUseCase) Login(ctx context.Context, req input.LoginRequest) (*input.AuthResponse, error) {
	// Find user
	user, err := uc.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	// Verify password
	if !uc.passwordHasher.Verify(req.Password, user.PasswordHash) {
		return nil, ErrInvalidCredentials
	}

	// Generate tokens
	return uc.generateTokens(user)
}

// RefreshToken refreshes an access token
func (uc *AuthUseCase) RefreshToken(ctx context.Context, req input.RefreshTokenRequest) (*input.AuthResponse, error) {
	// Validate refresh token
	claims, err := uc.jwtManager.ValidateToken(req.RefreshToken)
	if err != nil {
		return nil, ErrInvalidToken
	}

	// Get user
	user, err := uc.userRepo.FindByID(claims.UserID)
	if err != nil {
		return nil, ErrInvalidToken
	}

	// Generate new tokens
	return uc.generateTokens(user)
}

// Logout logs out a user
func (uc *AuthUseCase) Logout(ctx context.Context, userID uuid.UUID) error {
	// In a real implementation, you would invalidate the refresh token
	// This could be done by storing it in a blacklist or using a database
	return nil
}

// ValidateToken validates an access token
func (uc *AuthUseCase) ValidateToken(ctx context.Context, token string) (*input.TokenPayload, error) {
	claims, err := uc.jwtManager.ValidateToken(token)
	if err != nil {
		return nil, ErrInvalidToken
	}

	return &input.TokenPayload{
		UserID: claims.UserID,
		Email:  claims.Email,
		Role:   claims.Role,
	}, nil
}

// generateTokens generates access and refresh tokens
func (uc *AuthUseCase) generateTokens(user *entity.User) (*input.AuthResponse, error) {
	accessToken, err := uc.jwtManager.GenerateAccessToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := uc.jwtManager.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return &input.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    900, // 15 minutes in seconds
		TokenType:    "Bearer",
		User: &input.UserResponse{
			ID:        user.ID,
			Email:     user.Email,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			Role:      string(user.Role),
			CreatedAt: user.CreatedAt.Format(time.RFC3339),
		},
	}, nil
}
