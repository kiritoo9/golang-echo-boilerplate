package models

import (
	"time"
)

type TrxOrderItems struct {
	ID        UUID       `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	OrderID   UUID       `gorm:"type:uuid;not null" json:"order_id"`
	ProductID UUID       `gorm:"type:uuid;not null" json:"product_id"`
	Qty       float64    `gorm:"type:numeric;default:0" json:"qty"`
	Price     float64    `gorm:"type:numeric;default:0" json:"price"`
	Remark    string     `gorm:"type:text" json:"remark"`
	CreatedAt time.Time  `gorm:"type:timestamp;default:now()" json:"created_at"`
	UpdatedAt *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt *time.Time `gorm:"type:timestamp" json:"deleted_at"`

	// Relationships
	Order   TrxOrders  `gorm:"foreignKey:OrderID;references:ID" json:"order,omitempty"`
	Product MsProducts `gorm:"foreignKey:ProductID;references:ID" json:"product,omitempty"`
}
