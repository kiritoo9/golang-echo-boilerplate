package dto

// PaginationRequest represents common pagination query parameters
// This struct can be embedded in other request structs to reuse pagination functionality
type PaginationRequest struct {
	Page     int    `query:"page" example:"1"`
	Limit    int    `query:"limit" example:"10"`
	Search   string `query:"search" example:"keyword"`
	OrderBy  string `query:"order_by" example:"created_at"`
	OrderDir string `query:"order_dir" example:"desc"`
}
