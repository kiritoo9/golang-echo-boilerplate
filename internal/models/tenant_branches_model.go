package models

import (
	"time"
)

type TenantBranches struct {
	ID          UUID       `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	TenantID    UUID       `gorm:"type:uuid;not null" json:"tenant_id"`
	Code        string     `gorm:"type:varchar(200);not null" json:"code"`
	Name        string     `gorm:"type:varchar(200);not null" json:"name"`
	Description string     `gorm:"type:text" json:"description"`
	Address     string     `gorm:"type:text" json:"address"`
	Phone       string     `gorm:"type:varchar(20)" json:"phone"`
	CreatedAt   time.Time  `gorm:"type:timestamp;default:now()" json:"created_at"`
	UpdatedAt   *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt   *time.Time `gorm:"type:timestamp" json:"deleted_at"`

	// Relationships
	Tenant       Tenants        `gorm:"foreignKey:TenantID;references:ID" json:"tenant,omitempty"`
	MsCategories []MsCategories `gorm:"foreignKey:BranchID;references:ID" json:"ms_categories,omitempty"`
	MsProducts   []MsProducts   `gorm:"foreignKey:BranchID;references:ID" json:"ms_products,omitempty"`
}
