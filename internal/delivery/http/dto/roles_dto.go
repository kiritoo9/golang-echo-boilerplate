package dto

import "time"

// GetRolesRequest represents the query parameters for getting roles
type GetRolesRequest struct {
	PaginationRequest
}

// RoleResponse represents a role response
type RoleResponse struct {
	ID          string    `json:"id" example:"role-001"`
	Name        string    `json:"name" example:"Admin"`
	Description string    `json:"description" example:"Administrator role"`
	CreatedAt   time.Time `json:"created_at" example:"2024-01-01T00:00:00Z"`
}

// GetRolesResponse represents the response for getting roles list
type GetRolesResponse struct {
	Data       []RoleResponse     `json:"data"`
	Pagination PaginationResponse `json:"pagination"`
}

// PaginationResponse represents pagination metadata
type PaginationResponse struct {
	Page       int `json:"page" example:"1"`
	Limit      int `json:"limit" example:"10"`
	Total      int `json:"total" example:"50"`
	TotalPages int `json:"total_pages" example:"5"`
}
