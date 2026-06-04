package models

import (
	"time"
)

type TenantSettings struct {
	ID          UUID       `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	TenantID    UUID       `gorm:"type:uuid;not null" json:"tenant_id"`
	Name        string     `gorm:"type:varchar(100);not null" json:"name"`
	Value       string     `gorm:"type:text;not null" json:"value"`
	Description string     `gorm:"type:text" json:"description"`
	CreatedAt   time.Time  `gorm:"type:timestamp;default:now()" json:"created_at"`
	UpdatedAt   *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt   *time.Time `gorm:"type:timestamp" json:"deleted_at"`

	// Relationships
	Tenant Tenants `gorm:"foreignKey:TenantID;references:ID" json:"tenant,omitempty"`
}
