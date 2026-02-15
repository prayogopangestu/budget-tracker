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

// TransactionHandler handles HTTP requests for transactions
type TransactionHandler struct {
	transactionUseCase input.TransactionInputPort
}

// NewTransactionHandler creates a new TransactionHandler
func NewTransactionHandler(transactionUseCase input.TransactionInputPort) *TransactionHandler {
	return &TransactionHandler{
		transactionUseCase: transactionUseCase,
	}
}

// CreateTransaction creates a new transaction
// @Summary Create transaction
// @Description Create a new transaction
// @Tags transactions
// @Security Bearer
// @Accept json
// @Produce json
// @Param request body request.CreateTransactionRequest true "Create transaction request"
// @Success 201 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/transactions [post]
func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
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

	var req request.CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request", err.Error()))
		return
	}

	transactionResp, err := h.transactionUseCase.CreateTransaction(c.Request.Context(), userUUID, input.CreateTransactionRequest{
		CategoryID:      req.CategoryID,
		Amount:          req.Amount,
		Type:            req.Type,
		Description:     req.Description,
		TransactionDate: req.TransactionDate,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Transaction creation failed", err.Error()))
		return
	}

	c.JSON(http.StatusCreated, response.NewSuccessResponse("Transaction created successfully", transactionResp))
}

// GetTransaction retrieves a transaction by ID
// @Summary Get transaction
// @Description Get a transaction by ID
// @Tags transactions
// @Security Bearer
// @Produce json
// @Param id path string true "Transaction ID"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/v1/transactions/{id} [get]
func (h *TransactionHandler) GetTransaction(c *gin.Context) {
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

	transactionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid transaction ID", err.Error()))
		return
	}

	transactionResp, err := h.transactionUseCase.GetTransaction(c.Request.Context(), userUUID, transactionID)
	if err != nil {
		c.JSON(http.StatusNotFound, response.NewErrorResponse("Transaction not found", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Transaction retrieved successfully", transactionResp))
}

// ListTransactions retrieves a list of transactions
// @Summary List transactions
// @Description Get a list of transactions
// @Tags transactions
// @Security Bearer
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Param category_id query string false "Category ID"
// @Param type query string false "Transaction type (income/expense)"
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Param search query string false "Search term"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/transactions [get]
func (h *TransactionHandler) ListTransactions(c *gin.Context) {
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

	var transType *string
	if t := c.Query("type"); t != "" {
		transType = &t
	}

	var startDate, endDate *string
	if sd := c.Query("start_date"); sd != "" {
		startDate = &sd
	}
	if ed := c.Query("end_date"); ed != "" {
		endDate = &ed
	}

	search := c.Query("search")

	listReq := input.ListTransactionsRequest{
		Page:       page,
		PageSize:   pageSize,
		CategoryID: categoryID,
		Type:       transType,
		StartDate:  startDate,
		EndDate:    endDate,
		Search:     search,
	}

	transactionsResp, err := h.transactionUseCase.ListTransactions(c.Request.Context(), userUUID, listReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Failed to retrieve transactions", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Transactions retrieved successfully", transactionsResp))
}

// UpdateTransaction updates a transaction
// @Summary Update transaction
// @Description Update a transaction
// @Tags transactions
// @Security Bearer
// @Accept json
// @Produce json
// @Param id path string true "Transaction ID"
// @Param request body request.UpdateTransactionRequest true "Update transaction request"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/v1/transactions/{id} [put]
func (h *TransactionHandler) UpdateTransaction(c *gin.Context) {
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

	transactionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid transaction ID", err.Error()))
		return
	}

	var req request.UpdateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request", err.Error()))
		return
	}

	transactionResp, err := h.transactionUseCase.UpdateTransaction(c.Request.Context(), userUUID, transactionID, input.UpdateTransactionRequest{
		CategoryID:      req.CategoryID,
		Amount:          req.Amount,
		Description:     req.Description,
		TransactionDate: req.TransactionDate,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Transaction update failed", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Transaction updated successfully", transactionResp))
}

// DeleteTransaction deletes a transaction
// @Summary Delete transaction
// @Description Delete a transaction
// @Tags transactions
// @Security Bearer
// @Produce json
// @Param id path string true "Transaction ID"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/v1/transactions/{id} [delete]
func (h *TransactionHandler) DeleteTransaction(c *gin.Context) {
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

	transactionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid transaction ID", err.Error()))
		return
	}

	if err := h.transactionUseCase.DeleteTransaction(c.Request.Context(), userUUID, transactionID); err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Transaction deletion failed", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Transaction deleted successfully", nil))
}

// GetSummary retrieves a summary of transactions
// @Summary Get transaction summary
// @Description Get a summary of transactions
// @Tags transactions
// @Security Bearer
// @Produce json
// @Param start_date query string true "Start date (YYYY-MM-DD)"
// @Param end_date query string true "End date (YYYY-MM-DD)"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/transactions/summary [get]
func (h *TransactionHandler) GetSummary(c *gin.Context) {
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

	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	if startDate == "" || endDate == "" {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request", "start_date and end_date are required"))
		return
	}

	summaryResp, err := h.transactionUseCase.GetSummary(c.Request.Context(), userUUID, input.GetSummaryRequest{
		StartDate: startDate,
		EndDate:   endDate,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Failed to retrieve summary", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Summary retrieved successfully", summaryResp))
}
