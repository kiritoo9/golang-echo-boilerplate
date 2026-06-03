package models

import (
	"time"
)

type MsProducts struct {
	ID          string     `gorm:"type:varchar(50);primaryKey" json:"id"`
	TenantID    string     `gorm:"type:varchar(50);not null" json:"tenant_id"`
	BranchID    *string    `gorm:"type:varchar(50)" json:"branch_id"`
	CategoryID  string     `gorm:"type:varchar(50);not null" json:"category_id"`
	Types       string     `gorm:"type:varchar(100)" json:"types"`
	Code        string     `gorm:"type:varchar(150)" json:"code"`
	Name        string     `gorm:"type:varchar(100)" json:"name"`
	Description string     `gorm:"type:text" json:"description"`
	BuyPrice    float64    `gorm:"type:numeric;default:0" json:"buy_price"`
	SellPrice   float64    `gorm:"type:numeric;default:0" json:"sell_price"`
	Stock       float64    `gorm:"type:numeric;default:0" json:"stock"`
	CreatedAt   time.Time  `gorm:"type:timestamp" json:"created_at"`
	UpdatedAt   *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt   *time.Time `gorm:"type:timestamp" json:"deleted_at"`
}
