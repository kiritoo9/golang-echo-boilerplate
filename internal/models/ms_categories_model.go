package models

import (
	"time"
)

type MsCategories struct {
	ID          UUID       `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	TenantID    UUID       `gorm:"type:uuid;not null" json:"tenant_id"`
	BranchID    *UUID      `gorm:"type:uuid" json:"branch_id"`
	Types       string     `gorm:"type:varchar(100);not null;check:types in ('goods','services')" json:"types"`
	Name        string     `gorm:"type:varchar(100);not null" json:"name"`
	Slug        string     `gorm:"type:varchar(150)" json:"slug"`
	Description string     `gorm:"type:text" json:"description"`
	CreatedAt   time.Time  `gorm:"type:timestamp;default:now()" json:"created_at"`
	UpdatedAt   *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt   *time.Time `gorm:"type:timestamp" json:"deleted_at"`

	// Relationships
	Tenant     Tenants         `gorm:"foreignKey:TenantID;references:ID" json:"tenant,omitempty"`
	Branch     *TenantBranches `gorm:"foreignKey:BranchID;references:ID" json:"branch,omitempty"`
	MsProducts []MsProducts    `gorm:"foreignKey:CategoryID;references:ID" json:"ms_products,omitempty"`
}
