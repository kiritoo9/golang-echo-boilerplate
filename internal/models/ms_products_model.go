package models

import (
	"time"
)

type MsProducts struct {
	ID          UUID       `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	TenantID    UUID       `gorm:"type:uuid;not null" json:"tenant_id"`
	BranchID    *UUID      `gorm:"type:uuid" json:"branch_id"`
	CategoryID  UUID       `gorm:"type:uuid;not null" json:"category_id"`
	Types       string     `gorm:"type:varchar(100);check:types in ('goods','services')" json:"types"`
	Code        string     `gorm:"type:varchar(150)" json:"code"`
	Name        string     `gorm:"type:varchar(100);not null" json:"name"`
	Description string     `gorm:"type:text" json:"description"`
	BuyPrice    float64    `gorm:"type:numeric;default:0" json:"buy_price"`
	SellPrice   float64    `gorm:"type:numeric;default:0" json:"sell_price"`
	Stock       float64    `gorm:"type:numeric;default:0" json:"stock"`
	CreatedAt   time.Time  `gorm:"type:timestamp;default:now()" json:"created_at"`
	UpdatedAt   *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt   *time.Time `gorm:"type:timestamp" json:"deleted_at"`

	// Relationships
	Tenant          Tenants           `gorm:"foreignKey:TenantID;references:ID" json:"tenant,omitempty"`
	Branch          *TenantBranches   `gorm:"foreignKey:BranchID;references:ID" json:"branch,omitempty"`
	Category        MsCategories      `gorm:"foreignKey:CategoryID;references:ID" json:"category,omitempty"`
	MsProductImages []MsProductImages `gorm:"foreignKey:ProductID;references:ID" json:"ms_product_images,omitempty"`
	TrxOrderItems   []TrxOrderItems   `gorm:"foreignKey:ProductID;references:ID" json:"trx_order_items,omitempty"`
}
