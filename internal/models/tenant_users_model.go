package models

import (
	"time"
)

type TenantUsers struct {
	ID        UUID       `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	TenantID  UUID       `gorm:"type:uuid;not null" json:"tenant_id"`
	UserID    UUID       `gorm:"type:uuid;not null" json:"user_id"`
	RoleID    UUID       `gorm:"type:uuid;not null" json:"role_id"`
	CreatedAt time.Time  `gorm:"type:timestamp;default:now()" json:"created_at"`
	UpdatedAt time.Time  `gorm:"type:timestamp;default:now()" json:"updated_at"`
	DeletedAt *time.Time `gorm:"type:timestamp" json:"deleted_at"`

	// Relationships
	Tenant Tenants `gorm:"foreignKey:TenantID;references:ID" json:"tenant,omitempty"`
	User   Users   `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
	Role   Roles   `gorm:"foreignKey:RoleID;references:ID" json:"role,omitempty"`
}
