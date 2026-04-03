package database

import (
	"wekomerz-backend/internal/domain/entity"
	"wekomerz-backend/internal/domain/repository"

	"gorm.io/gorm"
)

type PasswordHistoryRepositoryImpl struct {
	db *gorm.DB
}

// NewPasswordHistoryRepository creates a new password history repository
func NewPasswordHistoryRepository(db *gorm.DB) repository.PasswordHistoryRepository {
	return &PasswordHistoryRepositoryImpl{db: db}
}

func (r *PasswordHistoryRepositoryImpl) Create(history *entity.PasswordHistory) error {
	return r.db.Create(history).Error
}

func (r *PasswordHistoryRepositoryImpl) GetByUserID(userID string, limit int) ([]*entity.PasswordHistory, error) {
	var history []*entity.PasswordHistory
	query := r.db.Where("user_id = ?", userID).Order("created_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&history).Error
	return history, err
}

func (r *PasswordHistoryRepositoryImpl) IsReused(userID string, passwordHash string) (bool, error) {
	var count int64
	err := r.db.Model(&entity.PasswordHistory{}).
		Where("user_id = ? AND password_hash = ?", userID, passwordHash).
		Count(&count).Error

	return count > 0, err
}

func (r *PasswordHistoryRepositoryImpl) DeleteOld(userID string, keep int) error {
	// Get all history entries for user sorted by date (newest first)
	var history []*entity.PasswordHistory
	err := r.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&history).Error

	if err != nil {
		return err
	}

	// If we have more entries than we want to keep, delete the older ones
	if len(history) > keep {
		toDelete := history[keep:]
		var ids []string
		for _, h := range toDelete {
			ids = append(ids, h.ID.String())
		}

		return r.db.Delete(&entity.PasswordHistory{}, ids).Error
	}

	return nil
}
