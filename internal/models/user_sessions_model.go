package models

import (
	"time"
)

type UserSessions struct {
	ID               string     `gorm:"type:varchar(50);primaryKey" json:"id"`
	UserID           string     `gorm:"type:varchar(50);not null;index:idx_user_id" json:"user_id"`
	RefreshTokenHash string     `gorm:"type:varchar(255);not null;index:idx_refresh_token_hash" json:"refresh_token_hash"`
	ExpiresAt        time.Time  `gorm:"type:timestamp;not null" json:"expires_at"`
	CreatedAt        time.Time  `gorm:"type:timestamp" json:"created_at"`
	UpdatedAt        *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt        *time.Time `gorm:"type:timestamp;index" json:"deleted_at"`
}
