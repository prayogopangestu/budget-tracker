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

// CategoryHandler handles HTTP requests for categories
type CategoryHandler struct {
	categoryUseCase input.CategoryInputPort
}

// NewCategoryHandler creates a new CategoryHandler
func NewCategoryHandler(categoryUseCase input.CategoryInputPort) *CategoryHandler {
	return &CategoryHandler{
		categoryUseCase: categoryUseCase,
	}
}

// CreateCategory creates a new category
// @Summary Create category
// @Description Create a new category
// @Tags categories
// @Security Bearer
// @Accept json
// @Produce json
// @Param request body request.CreateCategoryRequest true "Create category request"
// @Success 201 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/categories [post]
func (h *CategoryHandler) CreateCategory(c *gin.Context) {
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

	var req request.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request", err.Error()))
		return
	}

	categoryResp, err := h.categoryUseCase.CreateCategory(c.Request.Context(), userUUID, input.CreateCategoryRequest{
		Name:  req.Name,
		Type:  req.Type,
		Color: req.Color,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Category creation failed", err.Error()))
		return
	}

	c.JSON(http.StatusCreated, response.NewSuccessResponse("Category created successfully", categoryResp))
}

// GetCategory retrieves a category by ID
// @Summary Get category
// @Description Get a category by ID
// @Tags categories
// @Security Bearer
// @Produce json
// @Param id path string true "Category ID"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/v1/categories/{id} [get]
func (h *CategoryHandler) GetCategory(c *gin.Context) {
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

	categoryID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid category ID", err.Error()))
		return
	}

	categoryResp, err := h.categoryUseCase.GetCategory(c.Request.Context(), userUUID, categoryID)
	if err != nil {
		c.JSON(http.StatusNotFound, response.NewErrorResponse("Category not found", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Category retrieved successfully", categoryResp))
}

// ListCategories retrieves a list of categories
// @Summary List categories
// @Description Get a list of categories
// @Tags categories
// @Security Bearer
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param type query string false "Category type (income/expense)"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/categories [get]
func (h *CategoryHandler) ListCategories(c *gin.Context) {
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
	categoryType := c.Query("type")

	listReq := input.ListCategoriesRequest{
		Page: page,
		Type: categoryType,
	}

	categoriesResp, err := h.categoryUseCase.ListCategories(c.Request.Context(), userUUID, listReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Failed to retrieve categories", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Categories retrieved successfully", categoriesResp))
}

// UpdateCategory updates a category
// @Summary Update category
// @Description Update a category
// @Tags categories
// @Security Bearer
// @Accept json
// @Produce json
// @Param id path string true "Category ID"
// @Param request body request.UpdateCategoryRequest true "Update category request"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/v1/categories/{id} [put]
func (h *CategoryHandler) UpdateCategory(c *gin.Context) {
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

	categoryID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid category ID", err.Error()))
		return
	}

	var req request.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid request", err.Error()))
		return
	}

	categoryResp, err := h.categoryUseCase.UpdateCategory(c.Request.Context(), userUUID, categoryID, input.UpdateCategoryRequest{
		Name:  req.Name,
		Color: req.Color,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Category update failed", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Category updated successfully", categoryResp))
}

// DeleteCategory deletes a category
// @Summary Delete category
// @Description Delete a category
// @Tags categories
// @Security Bearer
// @Produce json
// @Param id path string true "Category ID"
// @Success 200 {object} response.CommonResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/v1/categories/{id} [delete]
func (h *CategoryHandler) DeleteCategory(c *gin.Context) {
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

	categoryID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, response.NewErrorResponse("Invalid category ID", err.Error()))
		return
	}

	if err := h.categoryUseCase.DeleteCategory(c.Request.Context(), userUUID, categoryID); err != nil {
		c.JSON(http.StatusInternalServerError, response.NewErrorResponse("Category deletion failed", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessResponse("Category deleted successfully", nil))
}
