package database

import (
	"time"

	"wekomerz-backend/internal/domain/entity"
	"wekomerz-backend/internal/domain/repository"

	"gorm.io/gorm"
)

type RefreshTokenRepositoryImpl struct {
	db *gorm.DB
}

// NewRefreshTokenRepository creates a new refresh token repository
func NewRefreshTokenRepository(db *gorm.DB) repository.RefreshTokenRepository {
	return &RefreshTokenRepositoryImpl{db: db}
}

func (r *RefreshTokenRepositoryImpl) Create(token *entity.RefreshToken) error {
	return r.db.Create(token).Error
}

func (r *RefreshTokenRepositoryImpl) GetByToken(token string) (*entity.RefreshToken, error) {
	var refreshToken entity.RefreshToken
	err := r.db.Where("token = ?", token).First(&refreshToken).Error
	if err != nil {
		return nil, err
	}
	return &refreshToken, nil
}

func (r *RefreshTokenRepositoryImpl) GetByUserID(userID string) ([]*entity.RefreshToken, error) {
	var tokens []*entity.RefreshToken
	err := r.db.Where("user_id = ?", userID).Find(&tokens).Error
	return tokens, err
}

func (r *RefreshTokenRepositoryImpl) Revoke(token *entity.RefreshToken) error {
	now := time.Now()
	token.Revoked = true
	token.RevokedAt = &now
	return r.db.Save(token).Error
}

func (r *RefreshTokenRepositoryImpl) RevokeAllForUser(userID string) error {
	now := time.Now()
	return r.db.Model(&entity.RefreshToken{}).
		Where("user_id = ? AND revoked = ?", userID, false).
		Updates(map[string]interface{}{
			"revoked":    true,
			"revoked_at": now,
		}).Error
}

func (r *RefreshTokenRepositoryImpl) DeleteExpired() error {
	return r.db.Where("expires_at < ?", time.Now()).Delete(&entity.RefreshToken{}).Error
}
