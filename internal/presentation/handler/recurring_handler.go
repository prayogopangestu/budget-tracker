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

// RecurringHandler handles HTTP requests for recurring transactions
type RecurringHandler struct {
	recurringUseCase input.RecurringInputPort
}

// NewRecurringHandler creates a new RecurringHandler
func NewRecurringHandler(recurringUseCase input.RecurringInputPort) *RecurringHandler {
	return &RecurringHandler{
		recurringUseCase: recurringUseCase,
	}
}

// CreateRecurringTransaction creates a new recurring transaction
// @Summary Create recurring transaction
// @Description Create a new recurring transaction
// @Tags recurring
// @Security Bearer
// @Accept json
// @Produce json
// @Param request body request.CreateRecurringTransactionRequest true "Create recurring transaction request"
// @Success 201 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/recurring [post]
func (h *RecurringHandler) CreateRecurringTransaction(c *gin.Context) {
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

	var req request.CreateRecurringTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request", err.Error()))
		return
	}

	recurringResp, err := h.recurringUseCase.CreateRecurringTransaction(c.Request.Context(), userUUID, input.CreateRecurringTransactionRequest{
		CategoryID: req.CategoryID,
		Name:       req.Name,
		Amount:     req.Amount,
		Type:       req.Type,
		Frequency:  req.Frequency,
		StartDate:  req.StartDate,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Recurring transaction creation failed", err.Error()))
		return
	}

	c.JSON(http.StatusCreated, response.NewSuccessResponse("Recurring transaction created successfully", recurringResp))
}

// GetRecurringTransaction retrieves a recurring transaction by ID
// @Summary Get recurring transaction
// @Description Get a recurring transaction by ID
// @Tags recurring
// @Security Bearer
// @Produce json
// @Param id path string true "Recurring transaction ID"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/v1/recurring/{id} [get]
func (h *RecurringHandler) GetRecurringTransaction(c *gin.Context) {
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

	recurringID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid recurring transaction ID", err.Error()))
		return
	}

	recurringResp, err := h.recurringUseCase.GetRecurringTransaction(c.Request.Context(), userUUID, recurringID)
	if err != nil {
		c.JSON(http.StatusNotFound, response.NewErrorResponse("Recurring transaction not found", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Recurring transaction retrieved successfully", recurringResp))
}

// ListRecurringTransactions retrieves a list of recurring transactions
// @Summary List recurring transactions
// @Description Get a list of recurring transactions
// @Tags recurring
// @Security Bearer
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Param type query string false "Transaction type (income/expense)"
// @Param active query bool false "Filter by active status"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/recurring [get]
func (h *RecurringHandler) ListRecurringTransactions(c *gin.Context) {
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
	transType := c.Query("type")

	var active *bool
	if a := c.Query("active"); a != "" {
		if activeBool, err := strconv.ParseBool(a); err == nil {
			active = &activeBool
		}
	}

	listReq := input.ListRecurringTransactionsRequest{
		Page:     page,
		PageSize: pageSize,
		Type:     transType,
		Active:   active,
	}

	recurringResp, err := h.recurringUseCase.ListRecurringTransactions(c.Request.Context(), userUUID, listReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Failed to retrieve recurring transactions", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Recurring transactions retrieved successfully", recurringResp))
}

// UpdateRecurringTransaction updates a recurring transaction
// @Summary Update recurring transaction
// @Description Update a recurring transaction
// @Tags recurring
// @Security Bearer
// @Accept json
// @Produce json
// @Param id path string true "Recurring transaction ID"
// @Param request body request.UpdateRecurringTransactionRequest true "Update recurring transaction request"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/v1/recurring/{id} [put]
func (h *RecurringHandler) UpdateRecurringTransaction(c *gin.Context) {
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

	recurringID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid recurring transaction ID", err.Error()))
		return
	}

	var req request.UpdateRecurringTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request", err.Error()))
		return
	}

	recurringResp, err := h.recurringUseCase.UpdateRecurringTransaction(c.Request.Context(), userUUID, recurringID, input.UpdateRecurringTransactionRequest{
		CategoryID: req.CategoryID,
		Name:       req.Name,
		Amount:     req.Amount,
		Frequency:  req.Frequency,
		Active:     req.Active,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Recurring transaction update failed", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Recurring transaction updated successfully", recurringResp))
}

// DeleteRecurringTransaction deletes a recurring transaction
// @Summary Delete recurring transaction
// @Description Delete a recurring transaction
// @Tags recurring
// @Security Bearer
// @Produce json
// @Param id path string true "Recurring transaction ID"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/v1/recurring/{id} [delete]
func (h *RecurringHandler) DeleteRecurringTransaction(c *gin.Context) {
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

	recurringID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid recurring transaction ID", err.Error()))
		return
	}

	if err := h.recurringUseCase.DeleteRecurringTransaction(c.Request.Context(), userUUID, recurringID); err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Recurring transaction deletion failed", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Recurring transaction deleted successfully", nil))
}

// SkipNextOccurrence skips the next occurrence of a recurring transaction
// @Summary Skip next occurrence
// @Description Skip the next occurrence of a recurring transaction
// @Tags recurring
// @Security Bearer
// @Produce json
// @Param id path string true "Recurring transaction ID"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/v1/recurring/{id}/skip [post]
func (h *RecurringHandler) SkipNextOccurrence(c *gin.Context) {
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

	recurringID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid recurring transaction ID", err.Error()))
		return
	}

	recurringResp, err := h.recurringUseCase.SkipNextOccurrence(c.Request.Context(), userUUID, recurringID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Failed to skip next occurrence", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Next occurrence skipped successfully", recurringResp))
}
