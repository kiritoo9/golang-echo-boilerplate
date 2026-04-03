package repository

import (
	"wekomerz-backend/internal/domain/entity"
)

// RefreshTokenRepository defines the interface for refresh token operations
type RefreshTokenRepository interface {
	// Create creates a new refresh token
	Create(token *entity.RefreshToken) error

	// GetByToken retrieves a refresh token by its token string
	GetByToken(token string) (*entity.RefreshToken, error)

	// GetByUserID retrieves all refresh tokens for a user
	GetByUserID(userID string) ([]*entity.RefreshToken, error)

	// Revoke revokes a refresh token
	Revoke(token *entity.RefreshToken) error

	// RevokeAllForUser revokes all refresh tokens for a user
	RevokeAllForUser(userID string) error

	// DeleteExpired deletes expired refresh tokens
	DeleteExpired() error
}
