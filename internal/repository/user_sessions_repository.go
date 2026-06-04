package repository

import (
	"time"
	"wecomerz-be/internal/models"

	"gorm.io/gorm"
)

type UserSessionsRepository struct {
	DB *gorm.DB
}

func NewUserSessionsRepository(db *gorm.DB) *UserSessionsRepository {
	return &UserSessionsRepository{DB: db}
}

// CreateSession creates a new user session
func (r *UserSessionsRepository) CreateSession(userID models.UUID, refreshTokenHash string, expiresAt time.Time) error {
	session := models.UserSessions{
		ID:               models.NewUUID(),
		UserID:           userID,
		RefreshTokenHash: refreshTokenHash,
		ExpiresAt:        expiresAt,
		CreatedAt:        time.Now(),
	}
	return r.DB.Create(&session).Error
}

// GetSessionByUserIDAndHash retrieves a session by user ID and refresh token hash
func (r *UserSessionsRepository) GetSessionByUserIDAndHash(userID models.UUID, hash string) (*models.UserSessions, error) {
	var session models.UserSessions
	err := r.DB.Where("user_id = ? AND refresh_token_hash = ? AND deleted_at IS NULL", userID, hash).First(&session).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

// UpdateSession updates a session with new refresh token hash and expiration
func (r *UserSessionsRepository) UpdateSession(id models.UUID, newHash string, newExpiresAt time.Time) error {
	now := time.Now()
	return r.DB.Model(&models.UserSessions{}).Where("id = ?", id).Updates(map[string]interface{}{
		"refresh_token_hash": newHash,
		"expires_at":         newExpiresAt,
		"updated_at":         now,
	}).Error
}

// DeleteSession soft deletes a session by ID
func (r *UserSessionsRepository) DeleteSession(id models.UUID) error {
	return r.DB.Delete(&models.UserSessions{}, "id = ?", id).Error
}

// DeleteSessionsByUserID soft deletes all sessions for a user
func (r *UserSessionsRepository) DeleteSessionsByUserID(userID models.UUID) error {
	return r.DB.Where("user_id = ?", userID).Delete(&models.UserSessions{}).Error
}

// DeleteExpiredSessions deletes all expired sessions
func (r *UserSessionsRepository) DeleteExpiredSessions() error {
	return r.DB.Where("expires_at < ?", time.Now()).Delete(&models.UserSessions{}).Error
}
