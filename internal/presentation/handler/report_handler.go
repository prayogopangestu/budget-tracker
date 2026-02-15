package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"backend-budget-tracker/internal/application/dto/response"
	"backend-budget-tracker/internal/application/port/input"
)

// ReportHandler handles HTTP requests for reports
type ReportHandler struct {
	reportUseCase input.ReportInputPort
}

// NewReportHandler creates a new ReportHandler
func NewReportHandler(reportUseCase input.ReportInputPort) *ReportHandler {
	return &ReportHandler{
		reportUseCase: reportUseCase,
	}
}

// GetMonthlyReport retrieves a monthly report
// @Summary Get monthly report
// @Description Get a monthly financial report
// @Tags reports
// @Security Bearer
// @Produce json
// @Param year path int true "Year"
// @Param month path int true "Month (1-12)"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/reports/monthly/{year}/{month} [get]
func (h *ReportHandler) GetMonthlyReport(c *gin.Context) {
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

	year, err := strconv.Atoi(c.Param("year"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid year", err.Error()))
		return
	}

	month, err := strconv.Atoi(c.Param("month"))
	if err != nil || month < 1 || month > 12 {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid month", "Month must be between 1 and 12"))
		return
	}

	reportResp, err := h.reportUseCase.GetMonthlyReport(c.Request.Context(), userUUID, year, month)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Failed to retrieve monthly report", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Monthly report retrieved successfully", reportResp))
}

// GetYearlyReport retrieves a yearly report
// @Summary Get yearly report
// @Description Get a yearly financial report
// @Tags reports
// @Security Bearer
// @Produce json
// @Param year path int true "Year"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/reports/yearly/{year} [get]
func (h *ReportHandler) GetYearlyReport(c *gin.Context) {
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

	year, err := strconv.Atoi(c.Param("year"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid year", err.Error()))
		return
	}

	reportResp, err := h.reportUseCase.GetYearlyReport(c.Request.Context(), userUUID, year)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Failed to retrieve yearly report", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Yearly report retrieved successfully", reportResp))
}

// GetCategoryBreakdown retrieves a category breakdown report
// @Summary Get category breakdown
// @Description Get a category breakdown report
// @Tags reports
// @Security Bearer
// @Produce json
// @Param start_date query string true "Start date (YYYY-MM-DD)"
// @Param end_date query string true "End date (YYYY-MM-DD)"
// @Param type query string false "Transaction type (income/expense)"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/reports/category-breakdown [get]
func (h *ReportHandler) GetCategoryBreakdown(c *gin.Context) {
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
	transType := c.Query("type")

	if startDate == "" || endDate == "" {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request", "start_date and end_date are required"))
		return
	}

	breakdownReq := input.CategoryBreakdownRequest{
		StartDate: startDate,
		EndDate:   endDate,
		Type:      transType,
	}

	breakdownResp, err := h.reportUseCase.GetCategoryBreakdown(c.Request.Context(), userUUID, breakdownReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Failed to retrieve category breakdown", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Category breakdown retrieved successfully", breakdownResp))
}

// GetTrends retrieves trends data
// @Summary Get trends
// @Description Get financial trends data
// @Tags reports
// @Security Bearer
// @Produce json
// @Param period query string true "Period (monthly/quarterly/yearly)"
// @Param count query int false "Number of periods" default(6)
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/reports/trends [get]
func (h *ReportHandler) GetTrends(c *gin.Context) {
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

	period := c.Query("period")
	if period == "" {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request", "period is required"))
		return
	}

	count, _ := strconv.Atoi(c.DefaultQuery("count", "6"))

	trendsReq := input.TrendsRequest{
		Period: period,
		Count:  count,
	}

	trendsResp, err := h.reportUseCase.GetTrends(c.Request.Context(), userUUID, trendsReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Failed to retrieve trends", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Trends retrieved successfully", trendsResp))
}
