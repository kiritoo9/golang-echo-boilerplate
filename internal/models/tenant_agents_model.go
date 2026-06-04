package models

import (
	"time"
)

type TenantAgents struct {
	ID             UUID       `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	TenantID       UUID       `gorm:"type:uuid;not null" json:"tenant_id"`
	Code           string     `gorm:"type:varchar(100);not null" json:"code"`
	Name           string     `gorm:"type:varchar(100);not null" json:"name"`
	Description    string     `gorm:"type:text" json:"description"`
	ProfilePicture string     `gorm:"type:varchar(100)" json:"profile_picture"`
	BaseKnowledges string     `gorm:"type:text" json:"base_knowledges"`
	FAQs           JSONB      `gorm:"type:jsonb" json:"faqs"`
	CreatedAt      time.Time  `gorm:"type:timestamp;default:now()" json:"created_at"`
	UpdatedAt      *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt      *time.Time `gorm:"type:timestamp" json:"deleted_at"`

	// Relationships
	Tenant Tenants `gorm:"foreignKey:TenantID;references:ID" json:"tenant,omitempty"`
}
