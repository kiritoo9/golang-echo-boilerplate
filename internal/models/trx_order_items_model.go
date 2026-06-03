package models

import (
	"time"
)

type TrxOrderItems struct {
	ID        string     `gorm:"type:varchar(50);primaryKey" json:"id"`
	OrderID   string     `gorm:"type:varchar(50);not null" json:"order_id"`
	ProductID string     `gorm:"type:varchar(50);not null" json:"product_id"`
	Qty       float64    `gorm:"type:numeric;default:0" json:"qty"`
	Price     float64    `gorm:"type:numeric;default:0" json:"price"`
	Remark    string     `gorm:"type:text" json:"remark"`
	CreatedAt time.Time  `gorm:"type:timestamp" json:"created_at"`
	UpdatedAt *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt *time.Time `gorm:"type:timestamp" json:"deleted_at"`
}
