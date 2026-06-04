package models

import (
	"time"
)

type Roles struct {
	ID          UUID       `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	Name        string     `gorm:"type:varchar(50);not null" json:"name"`
	Description string     `gorm:"type:text" json:"description"`
	CreatedAt   time.Time  `gorm:"type:timestamp;default:now()" json:"created_at"`
	UpdatedAt   *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt   *time.Time `gorm:"type:timestamp" json:"deleted_at"`

	// Relationships
	Users       []Users       `gorm:"foreignKey:RoleID;references:ID" json:"users,omitempty"`
	TenantUsers []TenantUsers `gorm:"foreignKey:RoleID;references:ID" json:"tenant_users,omitempty"`
}
