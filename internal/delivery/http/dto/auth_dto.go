package dto

// LoginRequest represents the request body for login
type LoginRequest struct {
	Email    string `json:"email" example:"admin@example.com" validate:"required,email"`
	Password string `json:"password" example:"password123" validate:"required,min=6,max=100"`
}

// RefreshTokenRequest represents the request body for refresh token
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
}

// LoginResponse represents the response for successful login
type LoginResponse struct {
	AccessToken  string `json:"access_token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	RefreshToken string `json:"refresh_token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
}

// ErrorResponse represents a generic error response
type ErrorResponse struct {
	Error string `json:"error" example:"Invalid Credential"`
}

// MessageResponse represents a generic message response
type MessageResponse struct {
	Message string `json:"message" example:"Logout successful"`
}

// AccountRequest represents account information for registration
type AccountRequest struct {
	Email    string `json:"email" example:"user@example.com" validate:"required,email"`
	Password string `json:"password" example:"password123" validate:"required,min=6,max=100"`
	FullName string `json:"full_name" example:"John Doe" validate:"required"`
	Phone    string `json:"phone" example:"628123456789" validate:"required"`
}

// TenantRequest represents tenant information for registration
type TenantRequest struct {
	Name           string `json:"name" example:"My Company" validate:"required"`
	Description    string `json:"description" example:"A great company"`
	Address        string `json:"address" example:"123 Main Street"`
	Phone          string `json:"phone" example:"628123456789"`
	Email          string `json:"email" example:"contact@company.com"`
	Website        string `json:"website" example:"https://company.com"`
	ProfilePicture string `json:"profile_picture" example:"base64string"`
	ProfileBanner  string `json:"profile_banner" example:"base64string"`
}

// RegisterRequest represents the request body for user + tenant registration
type RegisterRequest struct {
	Account AccountRequest `json:"account" validate:"required"`
	Tenant  TenantRequest  `json:"tenant" validate:"required"`
}

// RegisterResponse represents the response for successful registration
type RegisterResponse struct {
	Message    string `json:"message" example:"Registration successful"`
	UserID     string `json:"user_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	TenantID   string `json:"tenant_id" example:"550e8400-e29b-41d4-a716-446655440001"`
	TenantCode string `json:"tenant_code" example:"ABC1234567"`
}
