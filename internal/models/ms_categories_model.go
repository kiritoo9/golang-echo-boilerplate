package models

import (
	"time"
)

type MsCategories struct {
	ID          string     `gorm:"type:varchar(50);primaryKey" json:"id"`
	TenantID    string     `gorm:"type:varchar(50);not null" json:"tenant_id"`
	BranchID    *string    `gorm:"type:varchar(50)" json:"branch_id"`
	Types       string     `gorm:"type:varchar(100)" json:"types"`
	Name        string     `gorm:"type:varchar(100)" json:"name"`
	Slug        string     `gorm:"type:varchar(150)" json:"slug"`
	Description string     `gorm:"type:text" json:"description"`
	CreatedAt   time.Time  `gorm:"type:timestamp" json:"created_at"`
	UpdatedAt   *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt   *time.Time `gorm:"type:timestamp" json:"deleted_at"`
}
