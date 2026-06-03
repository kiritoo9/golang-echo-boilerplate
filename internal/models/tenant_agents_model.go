package models

import (
	"time"
)

type TenantAgents struct {
	ID             string     `gorm:"type:varchar(50);primaryKey" json:"id"`
	TenantID       string     `gorm:"type:varchar(50);not null" json:"tenant_id"`
	Code           string     `gorm:"type:varchar(100);not null" json:"code"`
	Name           string     `gorm:"type:varchar(100);not null" json:"name"`
	Description    string     `gorm:"type:text" json:"description"`
	ProfilePicture string     `gorm:"type:varchar(100)" json:"profile_picture"`
	BaseKnowledges string     `gorm:"type:text" json:"base_knowledges"`
	FAQs           JSONB      `gorm:"type:jsonb" json:"faqs"`
	CreatedAt      time.Time  `gorm:"type:timestamp" json:"created_at"`
	UpdatedAt      *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt      *time.Time `gorm:"type:timestamp" json:"deleted_at"`
}
