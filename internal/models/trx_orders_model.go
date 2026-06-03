package models

import (
	"time"
)

type TrxOrders struct {
	ID         string     `gorm:"type:varchar(50);primaryKey" json:"id"`
	TenantID   *string    `gorm:"type:varchar(50)" json:"tenant_id"`
	CustomerID *string    `gorm:"type:varchar(50)" json:"customer_id"`
	NoOrder    string     `gorm:"type:varchar(100);not null" json:"no_order"`
	OrderDate  time.Time  `gorm:"type:timestamp" json:"order_date"`
	Status     string     `gorm:"type:varchar(20)" json:"status"`
	Remark     string     `gorm:"type:text" json:"remark"`
	TotalQty   float64    `gorm:"type:numeric;default:0" json:"total_qty"`
	TotalPrice float64    `gorm:"type:numeric;default:0" json:"total_price"`
	Tax        float64    `gorm:"type:numeric;default:0" json:"tax"`
	TaxAmount  float64    `gorm:"type:numeric;default:0" json:"tax_amount"`
	Discount   float64    `gorm:"type:numeric;default:0" json:"discount"`
	GrandTotal float64    `gorm:"type:numeric;default:0" json:"grand_total"`
	CreatedAt  time.Time  `gorm:"type:timestamp" json:"created_at"`
	UpdatedAt  *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt  *time.Time `gorm:"type:timestamp" json:"deleted_at"`
}
