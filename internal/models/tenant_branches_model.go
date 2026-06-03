package models

import (
	"time"
)

type TenantBranches struct {
	ID          string     `gorm:"type:varchar(50);primaryKey" json:"id"`
	TenantID    string     `gorm:"type:varchar(50);not null" json:"tenant_id"`
	Code        string     `gorm:"type:varchar(200);not null" json:"code"`
	Name        string     `gorm:"type:varchar(200);not null" json:"name"`
	Description string     `gorm:"type:text" json:"description"`
	Address     string     `gorm:"type:text" json:"address"`
	Phone       string     `gorm:"type:varchar(20)" json:"phone"`
	CreatedAt   time.Time  `gorm:"type:timestamp" json:"created_at"`
	UpdatedAt   *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt   *time.Time `gorm:"type:timestamp" json:"deleted_at"`
}
