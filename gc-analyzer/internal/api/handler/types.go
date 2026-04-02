package handler

// ErrorResponse represents an API error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// SuccessResponse represents a generic success response
type SuccessResponse struct {
	Message string `json:"message"`
}

// PaginationQuery represents common pagination parameters
type PaginationQuery struct {
	Page     int `form:"page" binding:"min=1"`
	PageSize int `form:"page_size" binding:"min=1,max=100"`
}

// DefaultPageSize is the default page size for pagination
const DefaultPageSize = 20

// GetPage returns the page number with default
func (p *PaginationQuery) GetPage() int {
	if p.Page < 1 {
		return 1
	}
	return p.Page
}

// GetPageSize returns the page size with default and max
func (p *PaginationQuery) GetPageSize() int {
	if p.PageSize < 1 {
		return DefaultPageSize
	}
	if p.PageSize > 100 {
		return 100
	}
	return p.PageSize
}
