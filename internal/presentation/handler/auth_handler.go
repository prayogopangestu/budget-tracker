package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"backend-budget-tracker/internal/application/dto/request"
	"backend-budget-tracker/internal/application/dto/response"
	"backend-budget-tracker/internal/application/port/input"
)

// AuthHandler handles HTTP requests for authentication
type AuthHandler struct {
	authUseCase input.AuthInputPort
}

// NewAuthHandler creates a new AuthHandler
func NewAuthHandler(authUseCase input.AuthInputPort) *AuthHandler {
	return &AuthHandler{
		authUseCase: authUseCase,
	}
}

// Register handles user registration
// @Summary Register a new user
// @Description Register a new user with email and password
// @Tags auth
// @Accept json
// @Produce json
// @Param request body request.RegisterRequest true "Registration request"
// @Success 201 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 409 {object} response.ErrorResponse
// @Router /api/v1/auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req request.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request", err.Error()))
		return
	}

	authResp, err := h.authUseCase.Register(c.Request.Context(), input.RegisterRequest{
		Email:     req.Email,
		Password:  req.Password,
		FirstName: req.FirstName,
		LastName:  req.LastName,
	})
	if err != nil {
		c.JSON(http.StatusConflict, response.NewErrorResponse("Registration failed", err.Error()))
		return
	}

	c.JSON(http.StatusCreated, response.NewSuccessResponse("User registered successfully", authResp))
}

// Login handles user login
// @Summary Login user
// @Description Authenticate user with email and password
// @Tags auth
// @Accept json
// @Produce json
// @Param request body request.LoginRequest true "Login request"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req request.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request", err.Error()))
		return
	}

	authResp, err := h.authUseCase.Login(c.Request.Context(), input.LoginRequest{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		c.JSON(http.StatusUnauthorized, response.NewErrorResponse("Authentication failed", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Login successful", authResp))
}

// RefreshToken handles token refresh
// @Summary Refresh access token
// @Description Refresh an access token using a refresh token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body request.RefreshTokenRequest true "Refresh token request"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req request.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request", err.Error()))
		return
	}

	authResp, err := h.authUseCase.RefreshToken(c.Request.Context(), input.RefreshTokenRequest{
		RefreshToken: req.RefreshToken,
	})
	if err != nil {
		c.JSON(http.StatusUnauthorized, response.NewErrorResponse("Token refresh failed", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Token refreshed successfully", authResp))
}

// Logout handles user logout
// @Summary Logout user
// @Description Logout user by invalidating the refresh token
// @Tags auth
// @Security Bearer
// @Produce json
// @Success 200 {object} response.CommonResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, response.NewErrorResponse("Unauthorized", "User ID not found"))
		return
	}

	userUUID, err := uuid.Parse(userID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid user ID", err.Error()))
		return
	}

	if err := h.authUseCase.Logout(c.Request.Context(), userUUID); err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Logout failed", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Logout successful", nil))
}

// ValidateToken handles token validation
// @Summary Validate token
// @Description Validate an access token
// @Tags auth
// @Produce json
// @Success 200 {object} response.CommonResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/auth/validate [get]
func (h *AuthHandler) ValidateToken(c *gin.Context) {
	token := c.GetHeader("Authorization")
	if token == "" {
		c.JSON(http.StatusUnauthorized, response.NewErrorResponse("Unauthorized", "Token not provided"))
		return
	}

	// Remove "Bearer " prefix if present
	if len(token) > 7 && token[:7] == "Bearer " {
		token = token[7:]
	}

	payload, err := h.authUseCase.ValidateToken(c.Request.Context(), token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, response.NewErrorResponse("Invalid token", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Token is valid", payload))
}
