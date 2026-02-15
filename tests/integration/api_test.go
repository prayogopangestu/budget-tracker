//go:build integration
// +build integration

package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"backend-budget-tracker/internal/application/dto/request"
	"backend-budget-tracker/internal/application/dto/response"
)

// APITestSuite is the test suite for API integration tests
type APITestSuite struct {
	suite.Suite
	router *gin.Engine
}

// SetupSuite sets up the test suite
func (s *APITestSuite) SetupSuite() {
	gin.SetMode(gin.TestMode)
	// TODO: Initialize the router with real dependencies
	// s.router = setupTestRouter()
}

// SetupTest runs before each test
func (s *APITestSuite) SetupTest() {
	// Reset any test data before each test
}

// TearDownSuite tears down the test suite
func (s *APITestSuite) TearDownSuite() {
	// Clean up any resources
}

// TestHealthCheck tests the health check endpoint
func (s *APITestSuite) TestHealthCheck() {
	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	assert.Equal(s.T(), http.StatusOK, w.Code)
	assert.Contains(s.T(), w.Body.String(), "ok")
}

// TestRegisterUser tests user registration
func (s *APITestSuite) TestRegisterUser() {
	reqBody := request.RegisterRequest{
		Email:     "test@example.com",
		Password:  "password123",
		FirstName: "John",
		LastName:  "Doe",
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	assert.Equal(s.T(), http.StatusCreated, w.Code)

	var resp response.CommonResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(s.T(), err)
	assert.True(s.T(), resp.Success)
}

// TestRegisterUserInvalidEmail tests user registration with invalid email
func (s *APITestSuite) TestRegisterUserInvalidEmail() {
	reqBody := request.RegisterRequest{
		Email:     "invalid-email",
		Password:  "password123",
		FirstName: "John",
		LastName:  "Doe",
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	assert.Equal(s.T(), http.StatusBadRequest, w.Code)
}

// TestRegisterUserWeakPassword tests user registration with weak password
func (s *APITestSuite) TestRegisterUserWeakPassword() {
	reqBody := request.RegisterRequest{
		Email:     "test@example.com",
		Password:  "123",
		FirstName: "John",
		LastName:  "Doe",
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	assert.Equal(s.T(), http.StatusBadRequest, w.Code)
}

// TestLogin tests user login
func (s *APITestSuite) TestLogin() {
	// First, register a user
	registerReq := request.RegisterRequest{
		Email:     "login@example.com",
		Password:  "password123",
		FirstName: "Jane",
		LastName:  "Smith",
	}

	body, _ := json.Marshal(registerReq)
	req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.router.ServeHTTP(w, req)

	// Now login
	loginReq := request.LoginRequest{
		Email:    "login@example.com",
		Password: "password123",
	}

	body, _ = json.Marshal(loginReq)
	req, _ = http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	s.router.ServeHTTP(w, req)

	assert.Equal(s.T(), http.StatusOK, w.Code)

	var resp response.CommonResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(s.T(), err)
	assert.True(s.T(), resp.Success)

	authResp, ok := resp.Data.(*response.AuthResponse)
	assert.True(s.T(), ok)
	assert.NotEmpty(s.T(), authResp.AccessToken)
	assert.NotEmpty(s.T(), authResp.RefreshToken)
}

// TestLoginInvalidCredentials tests login with invalid credentials
func (s *APITestSuite) TestLoginInvalidCredentials() {
	loginReq := request.LoginRequest{
		Email:    "nonexistent@example.com",
		Password: "wrongpassword",
	}

	body, _ := json.Marshal(loginReq)
	req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.router.ServeHTTP(w, req)

	assert.Equal(s.T(), http.StatusUnauthorized, w.Code)
}

// TestCreateCategory tests creating a category
func (s *APITestSuite) TestCreateCategory() {
	// First, register and login to get a token
	token := s.getAuthToken()

	reqBody := request.CreateCategoryRequest{
		Name:  "Food",
		Type:  "expense",
		Color: "#FF5733",
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", "/api/v1/categories", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	s.router.ServeHTTP(w, req)

	assert.Equal(s.T(), http.StatusCreated, w.Code)

	var resp response.CommonResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(s.T(), err)
	assert.True(s.T(), resp.Success)
}

// TestCreateTransaction tests creating a transaction
func (s *APITestSuite) TestCreateTransaction() {
	token := s.getAuthToken()

	// First create a category
	categoryReq := request.CreateCategoryRequest{
		Name:  "Food",
		Type:  "expense",
		Color: "#FF5733",
	}
	body, _ := json.Marshal(categoryReq)
	req, _ := http.NewRequest("POST", "/api/v1/categories", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	s.router.ServeHTTP(w, req)

	var categoryResp response.CommonResponse
	json.Unmarshal(w.Body.Bytes(), &categoryResp)
	category := categoryResp.Data.(*response.CategoryResponse)

	// Now create a transaction
	transReq := request.CreateTransactionRequest{
		CategoryID:      category.ID,
		Amount:          50.00,
		Type:            "expense",
		Description:     "Lunch",
		TransactionDate: "2024-01-15",
	}

	body, _ = json.Marshal(transReq)
	req, _ = http.NewRequest("POST", "/api/v1/transactions", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	s.router.ServeHTTP(w, req)

	assert.Equal(s.T(), http.StatusCreated, w.Code)

	var resp response.CommonResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(s.T(), err)
	assert.True(s.T(), resp.Success)
}

// TestListTransactions tests listing transactions
func (s *APITestSuite) TestListTransactions() {
	token := s.getAuthToken()

	req, _ := http.NewRequest("GET", "/api/v1/transactions", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	s.router.ServeHTTP(w, req)

	assert.Equal(s.T(), http.StatusOK, w.Code)

	var resp response.CommonResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(s.T(), err)
	assert.True(s.T(), resp.Success)
}

// TestUnauthorizedAccess tests accessing protected routes without authentication
func (s *APITestSuite) TestUnauthorizedAccess() {
	req, _ := http.NewRequest("GET", "/api/v1/users/profile", nil)
	w := httptest.NewRecorder()
	s.router.ServeHTTP(w, req)

	assert.Equal(s.T(), http.StatusUnauthorized, w.Code)
}

// getAuthToken is a helper method to get an auth token
func (s *APITestSuite) getAuthToken() string {
	registerReq := request.RegisterRequest{
		Email:     "token@example.com",
		Password:  "password123",
		FirstName: "Token",
		LastName:  "User",
	}

	body, _ := json.Marshal(registerReq)
	req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.router.ServeHTTP(w, req)

	loginReq := request.LoginRequest{
		Email:    "token@example.com",
		Password: "password123",
	}

	body, _ = json.Marshal(loginReq)
	req, _ = http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	s.router.ServeHTTP(w, req)

	var resp response.CommonResponse
	json.Unmarshal(w.Body.Bytes(), &resp)
	authResp := resp.Data.(*response.AuthResponse)
	return authResp.AccessToken
}

// TestAPITestSuite runs the test suite
func TestAPITestSuite(t *testing.T) {
	suite.Run(t, new(APITestSuite))
}
