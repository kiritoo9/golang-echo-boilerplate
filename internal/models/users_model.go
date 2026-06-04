package models

import (
	"time"
)

type Users struct {
	ID             UUID       `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	RoleID         *UUID      `gorm:"type:uuid" json:"role_id"`
	Email          string     `gorm:"type:varchar(50);not null" json:"email"`
	Password       string     `gorm:"type:varchar(100);not null" json:"password"`
	FullName       string     `gorm:"type:text" json:"full_name"`
	Phone          string     `gorm:"type:varchar(20)" json:"phone"`
	ProfilePicture string     `gorm:"type:varchar(100)" json:"profile_picture"`
	IsActive       bool       `gorm:"type:boolean;default:false" json:"is_active"`
	CreatedAt      time.Time  `gorm:"type:timestamp;default:now()" json:"created_at"`
	UpdatedAt      *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt      *time.Time `gorm:"type:timestamp" json:"deleted_at"`

	// Relationships
	Role          *Roles          `gorm:"foreignKey:RoleID;references:ID" json:"role,omitempty"`
	UserSessions  []UserSessions  `gorm:"foreignKey:UserID;references:ID" json:"user_sessions,omitempty"`
	TenantUsers   []TenantUsers   `gorm:"foreignKey:UserID;references:ID" json:"tenant_users,omitempty"`
	Notifications []Notifications `gorm:"foreignKey:TargetUser;references:ID" json:"notifications,omitempty"`
}
