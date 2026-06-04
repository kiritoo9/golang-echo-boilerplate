package models

import (
	"time"
)

type UserSessions struct {
	ID               UUID       `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	UserID           UUID       `gorm:"type:uuid;not null;index:idx_user_id" json:"user_id"`
	RefreshTokenHash string     `gorm:"type:varchar(255);not null;index:idx_refresh_token_hash" json:"refresh_token_hash"`
	ExpiresAt        time.Time  `gorm:"type:timestamp;not null" json:"expires_at"`
	CreatedAt        time.Time  `gorm:"type:timestamp;default:now()" json:"created_at"`
	UpdatedAt        *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt        *time.Time `gorm:"type:timestamp;index" json:"deleted_at"`

	// Relationships
	User Users `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
}
