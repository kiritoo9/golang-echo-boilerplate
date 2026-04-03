package errors

import (
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

// Predefined application errors

// Authentication errors
var (
	ErrUserNotFound = NewAppError(
		"USER_NOT_FOUND",
		"User not found",
		http.StatusNotFound,
	)

	ErrInvalidCredentials = NewAppError(
		"INVALID_CREDENTIALS",
		"Invalid email or password",
		http.StatusUnauthorized,
	)

	ErrEmailAlreadyExists = NewAppError(
		"EMAIL_ALREADY_EXISTS",
		"Email already registered",
		http.StatusConflict,
	)

	ErrTokenExpired = NewAppError(
		"TOKEN_EXPIRED",
		"Token has expired",
		http.StatusUnauthorized,
	)

	ErrInvalidToken = NewAppError(
		"INVALID_TOKEN",
		"Invalid or malformed token",
		http.StatusUnauthorized,
	)

	ErrTokenRevoked = NewAppError(
		"TOKEN_REVOKED",
		"Token has been revoked",
		http.StatusUnauthorized,
	)

	ErrRefreshTokenNotFound = NewAppError(
		"REFRESH_TOKEN_NOT_FOUND",
		"Refresh token not found",
		http.StatusNotFound,
	)

	ErrRefreshTokenExpired = NewAppError(
		"REFRESH_TOKEN_EXPIRED",
		"Refresh token has expired",
		http.StatusUnauthorized,
	)

	ErrAccountInactive = NewAppError(
		"ACCOUNT_INACTIVE",
		"Account is inactive",
		http.StatusForbidden,
	)

	ErrAccountLocked = NewAppError(
		"ACCOUNT_LOCKED",
		"Account has been locked due to too many failed attempts",
		http.StatusLocked,
	)
)

// Validation errors
var (
	ErrValidation = NewAppError(
		"VALIDATION_ERROR",
		"Validation failed",
		http.StatusBadRequest,
	)

	ErrInvalidEmail = NewAppError(
		"INVALID_EMAIL",
		"Invalid email format",
		http.StatusBadRequest,
	)

	ErrWeakPassword = NewAppError(
		"WEAK_PASSWORD",
		"Password does not meet complexity requirements",
		http.StatusBadRequest,
	)

	ErrPasswordTooShort = NewAppError(
		"PASSWORD_TOO_SHORT",
		"Password must be at least 8 characters",
		http.StatusBadRequest,
	)

	ErrPasswordReused = NewAppError(
		"PASSWORD_REUSED",
		"Cannot reuse previous passwords",
		http.StatusBadRequest,
	)

	ErrInvalidOldPassword = NewAppError(
		"INVALID_OLD_PASSWORD",
		"Old password is incorrect",
		http.StatusBadRequest,
	)
)

// Permission errors
var (
	ErrUnauthorized = NewAppError(
		"UNAUTHORIZED",
		"Authentication required",
		http.StatusUnauthorized,
	)

	ErrForbidden = NewAppError(
		"FORBIDDEN",
		"You don't have permission to perform this action",
		http.StatusForbidden,
	)
)

// Rate limiting errors
var (
	ErrRateLimitExceeded = NewAppError(
		"RATE_LIMIT_EXCEEDED",
		"Too many requests. Please try again later",
		http.StatusTooManyRequests,
	)
)

// Database errors
var (
	ErrDatabaseError = NewAppError(
		"DATABASE_ERROR",
		"Database operation failed",
		http.StatusInternalServerError,
	)

	ErrDuplicateEntry = NewAppError(
		"DUPLICATE_ENTRY",
		"Record already exists",
		http.StatusConflict,
	)
)

// Server errors
var (
	ErrInternalServerError = NewAppError(
		"INTERNAL_ERROR",
		"An unexpected error occurred",
		http.StatusInternalServerError,
	)

	ErrServiceUnavailable = NewAppError(
		"SERVICE_UNAVAILABLE",
		"Service temporarily unavailable",
		http.StatusServiceUnavailable,
	)
)

// GetValidationErrors converts validator.ValidationErrors to a readable format
func GetValidationErrors(errs validator.ValidationErrors) string {
	var messages []string = []string{}
	for _, err := range errs {
		switch err.Tag() {
		case "required":
			messages = append(messages, err.Field()+" is required")
		case "email":
			messages = append(messages, err.Field()+" must be a valid email")
		case "min":
			messages = append(messages, err.Field()+" must be at least "+err.Param()+" characters")
		case "max":
			messages = append(messages, err.Field()+" must be at most "+err.Param()+" characters")
		default:
			messages = append(messages, err.Field()+" failed validation: "+err.Tag())
		}
	}
	return strings.Join(messages, ", ")
}
