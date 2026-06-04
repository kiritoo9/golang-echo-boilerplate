package models

import (
	"time"
)

type TrxOrders struct {
	ID         UUID       `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	TenantID   *UUID      `gorm:"type:uuid" json:"tenant_id"`
	CustomerID *UUID      `gorm:"type:uuid" json:"customer_id"`
	NoOrder    string     `gorm:"type:varchar(100);not null" json:"no_order"`
	OrderDate  time.Time  `gorm:"type:timestamp" json:"order_date"`
	Status     string     `gorm:"type:varchar(20);check:status in ('draft','pending','paid','expired','canceled')" json:"status"`
	Remark     string     `gorm:"type:text" json:"remark"`
	TotalQty   float64    `gorm:"type:numeric;default:0" json:"total_qty"`
	TotalPrice float64    `gorm:"type:numeric;default:0" json:"total_price"`
	Tax        float64    `gorm:"type:numeric;default:0" json:"tax"`
	TaxAmount  float64    `gorm:"type:numeric;default:0" json:"tax_amount"`
	Discount   float64    `gorm:"type:numeric;default:0" json:"discount"`
	GrandTotal float64    `gorm:"type:numeric;default:0" json:"grand_total"`
	CreatedAt  time.Time  `gorm:"type:timestamp;default:now()" json:"created_at"`
	UpdatedAt  *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt  *time.Time `gorm:"type:timestamp" json:"deleted_at"`

	// Relationships
	Tenant        *Tenants        `gorm:"foreignKey:TenantID;references:ID" json:"tenant,omitempty"`
	Customer      *MsCustomers    `gorm:"foreignKey:CustomerID;references:ID" json:"customer,omitempty"`
	TrxOrderItems []TrxOrderItems `gorm:"foreignKey:OrderID;references:ID" json:"trx_order_items,omitempty"`
}
