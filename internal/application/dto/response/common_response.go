package response

// CommonResponse represents a common response wrapper
type CommonResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
	Details string `json:"details,omitempty"`
}

// ValidationErrorResponse represents a validation error response
type ValidationErrorResponse struct {
	Success  bool              `json:"success"`
	Error    string            `json:"error"`
	Messages map[string]string `json:"messages,omitempty"`
}

// PaginationResponse represents pagination metadata
type PaginationResponse struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// NewSuccessResponse creates a new success response
func NewSuccessResponse(message string, data interface{}) *CommonResponse {
	return &CommonResponse{
		Success: true,
		Message: message,
		Data:    data,
	}
}

// NewErrorResponse creates a new error response
func NewErrorResponse(error string, details string) *ErrorResponse {
	return &ErrorResponse{
		Success: false,
		Error:   error,
		Details: details,
	}
}

// NewValidationErrorResponse creates a new validation error response
func NewValidationErrorResponse(messages map[string]string) *ValidationErrorResponse {
	return &ValidationErrorResponse{
		Success:  false,
		Error:    "Validation failed",
		Messages: messages,
	}
}
