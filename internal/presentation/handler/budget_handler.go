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

// BudgetHandler handles HTTP requests for budgets
type BudgetHandler struct {
	budgetUseCase input.BudgetInputPort
}

// NewBudgetHandler creates a new BudgetHandler
func NewBudgetHandler(budgetUseCase input.BudgetInputPort) *BudgetHandler {
	return &BudgetHandler{
		budgetUseCase: budgetUseCase,
	}
}

// CreateBudget creates a new budget
// @Summary Create budget
// @Description Create a new budget
// @Tags budgets
// @Security Bearer
// @Accept json
// @Produce json
// @Param request body request.CreateBudgetRequest true "Create budget request"
// @Success 201 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/budgets [post]
func (h *BudgetHandler) CreateBudget(c *gin.Context) {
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

	var req request.CreateBudgetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request", err.Error()))
		return
	}

	budgetResp, err := h.budgetUseCase.CreateBudget(c.Request.Context(), userUUID, input.CreateBudgetRequest{
		CategoryID:  req.CategoryID,
		Name:        req.Name,
		Amount:      req.Amount,
		PeriodStart: req.PeriodStart,
		PeriodEnd:   req.PeriodEnd,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Budget creation failed", err.Error()))
		return
	}

	c.JSON(http.StatusCreated, response.NewSuccessResponse("Budget created successfully", budgetResp))
}

// GetBudget retrieves a budget by ID
// @Summary Get budget
// @Description Get a budget by ID
// @Tags budgets
// @Security Bearer
// @Produce json
// @Param id path string true "Budget ID"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/v1/budgets/{id} [get]
func (h *BudgetHandler) GetBudget(c *gin.Context) {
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

	budgetID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid budget ID", err.Error()))
		return
	}

	budgetResp, err := h.budgetUseCase.GetBudget(c.Request.Context(), userUUID, budgetID)
	if err != nil {
		c.JSON(http.StatusNotFound, response.NewErrorResponse("Budget not found", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Budget retrieved successfully", budgetResp))
}

// ListBudgets retrieves a list of budgets
// @Summary List budgets
// @Description Get a list of budgets
// @Tags budgets
// @Security Bearer
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Param category_id query string false "Category ID"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/budgets [get]
func (h *BudgetHandler) ListBudgets(c *gin.Context) {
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

	var categoryID *uuid.UUID
	if catID := c.Query("category_id"); catID != "" {
		if parsedID, err := uuid.Parse(catID); err == nil {
			categoryID = &parsedID
		}
	}

	listReq := input.ListBudgetsRequest{
		Page:       page,
		PageSize:   pageSize,
		CategoryID: categoryID,
	}

	budgetsResp, err := h.budgetUseCase.ListBudgets(c.Request.Context(), userUUID, listReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Failed to retrieve budgets", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Budgets retrieved successfully", budgetsResp))
}

// UpdateBudget updates a budget
// @Summary Update budget
// @Description Update a budget
// @Tags budgets
// @Security Bearer
// @Accept json
// @Produce json
// @Param id path string true "Budget ID"
// @Param request body request.UpdateBudgetRequest true "Update budget request"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/v1/budgets/{id} [put]
func (h *BudgetHandler) UpdateBudget(c *gin.Context) {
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

	budgetID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid budget ID", err.Error()))
		return
	}

	var req request.UpdateBudgetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request", err.Error()))
		return
	}

	budgetResp, err := h.budgetUseCase.UpdateBudget(c.Request.Context(), userUUID, budgetID, input.UpdateBudgetRequest{
		Name:        req.Name,
		Amount:      req.Amount,
		PeriodStart: req.PeriodStart,
		PeriodEnd:   req.PeriodEnd,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Budget update failed", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Budget updated successfully", budgetResp))
}

// DeleteBudget deletes a budget
// @Summary Delete budget
// @Description Delete a budget
// @Tags budgets
// @Security Bearer
// @Produce json
// @Param id path string true "Budget ID"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/v1/budgets/{id} [delete]
func (h *BudgetHandler) DeleteBudget(c *gin.Context) {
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

	budgetID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid budget ID", err.Error()))
		return
	}

	if err := h.budgetUseCase.DeleteBudget(c.Request.Context(), userUUID, budgetID); err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Budget deletion failed", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Budget deleted successfully", nil))
}

// GetBudgetProgress retrieves the progress of budgets
// @Summary Get budget progress
// @Description Get the progress of all budgets
// @Tags budgets
// @Security Bearer
// @Produce json
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/budgets/progress [get]
func (h *BudgetHandler) GetBudgetProgress(c *gin.Context) {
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

	progressResp, err := h.budgetUseCase.GetBudgetProgress(c.Request.Context(), userUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Failed to retrieve budget progress", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Budget progress retrieved successfully", progressResp))
}
