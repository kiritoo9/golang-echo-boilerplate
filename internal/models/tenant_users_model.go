package models

import (
	"time"
)

type TenantUsers struct {
	ID        string     `gorm:"type:varchar(50);primaryKey" json:"id"`
	TenantID  string     `gorm:"type:varchar(50);not null" json:"tenant_id"`
	UserID    string     `gorm:"type:varchar(50);not null" json:"user_id"`
	RoleID    string     `gorm:"type:varchar(50);not null" json:"role_id"`
	CreatedAt time.Time  `gorm:"type:timestamp" json:"created_at"`
	UpdatedAt *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt *time.Time `gorm:"type:timestamp" json:"deleted_at"`
}
