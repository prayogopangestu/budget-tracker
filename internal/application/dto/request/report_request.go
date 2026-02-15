package request

// CategoryBreakdownRequest represents a category breakdown request
type CategoryBreakdownRequest struct {
	StartDate string `json:"start_date" validate:"required,datetime=2006-01-02"`
	EndDate   string `json:"end_date" validate:"required,datetime=2006-01-02"`
	Type      string `json:"type" validate:"omitempty,oneof=income expense"`
}

// TrendsRequest represents a trends request
type TrendsRequest struct {
	Period string `json:"period" validate:"required,oneof=monthly quarterly yearly"`
	Count  int    `json:"count" validate:"min=1,max=12"`
}
