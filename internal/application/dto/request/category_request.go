package request

// CreateCategoryRequest represents a create category request
type CreateCategoryRequest struct {
	Name  string `json:"name" validate:"required,min=1,max=100"`
	Type  string `json:"type" validate:"required,oneof=income expense"`
	Color string `json:"color" validate:"omitempty,hexcolor,len=7"`
}

// UpdateCategoryRequest represents an update category request
type UpdateCategoryRequest struct {
	Name  *string `json:"name,omitempty" validate:"omitempty,min=1,max=100"`
	Color *string `json:"color,omitempty" validate:"omitempty,hexcolor,len=7"`
}

// ListCategoriesRequest represents a list categories request
type ListCategoriesRequest struct {
	Page int    `json:"page" validate:"min=1"`
	Type string `json:"type,omitempty" validate:"omitempty,oneof=income expense"`
}
