package repository

import (
	"wekomerz-backend/internal/domain/entity"
)

// PasswordHistoryRepository defines interface for password history operations
type PasswordHistoryRepository interface {
	// Create creates a new password history entry
	Create(history *entity.PasswordHistory) error

	// GetByUserID retrieves password history for a user
	GetByUserID(userID string, limit int) ([]*entity.PasswordHistory, error)

	// IsReused checks if a password hash has been used before
	IsReused(userID string, passwordHash string) (bool, error)

	// DeleteOld deletes password history older than specified number of entries
	DeleteOld(userID string, keep int) error
}
