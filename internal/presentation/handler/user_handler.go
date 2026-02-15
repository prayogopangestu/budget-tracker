package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"backend-budget-tracker/internal/application/dto/request"
	"backend-budget-tracker/internal/application/dto/response"
	"backend-budget-tracker/internal/application/port/input"
)

// UserHandler handles HTTP requests for user management
type UserHandler struct {
	userUseCase input.UserInputPort
}

// NewUserHandler creates a new UserHandler
func NewUserHandler(userUseCase input.UserInputPort) *UserHandler {
	return &UserHandler{
		userUseCase: userUseCase,
	}
}

// GetProfile retrieves the current user's profile
// @Summary Get user profile
// @Description Get the current user's profile
// @Tags users
// @Security Bearer
// @Produce json
// @Success 200 {object} response.CommonResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/v1/users/profile [get]
func (h *UserHandler) GetProfile(c *gin.Context) {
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

	userResp, err := h.userUseCase.GetProfile(c.Request.Context(), userUUID)
	if err != nil {
		c.JSON(http.StatusNotFound, response.NewErrorResponse("User not found", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Profile retrieved successfully", userResp))
}

// UpdateProfile updates the current user's profile
// @Summary Update user profile
// @Description Update the current user's profile
// @Tags users
// @Security Bearer
// @Accept json
// @Produce json
// @Param request body request.UpdateUserRequest true "Update user request"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/users/profile [put]
func (h *UserHandler) UpdateProfile(c *gin.Context) {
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

	var req request.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request", err.Error()))
		return
	}

	userResp, err := h.userUseCase.UpdateProfile(c.Request.Context(), userUUID, input.UpdateUserRequest{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Password:  req.Password,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Profile update failed", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Profile updated successfully", userResp))
}

// DeleteProfile deletes the current user's profile
// @Summary Delete user profile
// @Description Delete the current user's profile
// @Tags users
// @Security Bearer
// @Accept json
// @Produce json
// @Param request body request.DeleteUserRequest true "Delete user request"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/users/profile [delete]
func (h *UserHandler) DeleteProfile(c *gin.Context) {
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

	var req request.DeleteUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request", err.Error()))
		return
	}

	if err := h.userUseCase.DeleteProfile(c.Request.Context(), userUUID, input.DeleteUserRequest{
		Password: req.Password,
	}); err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Profile deletion failed", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Profile deleted successfully", nil))
}

// GetUserByID retrieves a user by ID (admin only)
// @Summary Get user by ID
// @Description Get a user by ID (admin only)
// @Tags users
// @Security Bearer
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/v1/users/{id} [get]
func (h *UserHandler) GetUserByID(c *gin.Context) {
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

	targetID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid target user ID", err.Error()))
		return
	}

	userResp, err := h.userUseCase.GetUserByID(c.Request.Context(), userUUID, targetID)
	if err != nil {
		c.JSON(http.StatusNotFound, response.NewErrorResponse("User not found", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("User retrieved successfully", userResp))
}

// ListUsers retrieves a list of users (admin only)
// @Summary List users
// @Description Get a list of users (admin only)
// @Tags users
// @Security Bearer
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Param search query string false "Search term"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Router /api/v1/users [get]
func (h *UserHandler) ListUsers(c *gin.Context) {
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

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	search := c.Query("search")

	listReq := input.ListUsersRequest{
		Page:     page,
		PageSize: pageSize,
		Search:   search,
	}

	usersResp, err := h.userUseCase.ListUsers(c.Request.Context(), userUUID, listReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Failed to retrieve users", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Users retrieved successfully", usersResp))
}
