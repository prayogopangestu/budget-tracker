package request

// UpdateUserRequest represents an update user request
type UpdateUserRequest struct {
	FirstName *string `json:"first_name,omitempty" validate:"omitempty,min=1"`
	LastName  *string `json:"last_name,omitempty" validate:"omitempty,min=1"`
	Password  *string `json:"password,omitempty" validate:"omitempty,min=8"`
}

// DeleteUserRequest represents a delete user request
type DeleteUserRequest struct {
	Password string `json:"password" validate:"required"`
}

// ListUsersRequest represents a list users request
type ListUsersRequest struct {
	Page     int    `json:"page" validate:"min=1"`
	PageSize int    `json:"page_size" validate:"min=1,max=100"`
	Search   string `json:"search,omitempty"`
}
