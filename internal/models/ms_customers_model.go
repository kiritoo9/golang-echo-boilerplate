package models

import (
	"time"
)

type MsCustomers struct {
	ID          UUID       `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	TenantID    UUID       `gorm:"type:uuid;not null" json:"tenant_id"`
	Name        string     `gorm:"type:varchar(200);not null" json:"name"`
	Description string     `gorm:"type:text" json:"description"`
	Address     string     `gorm:"type:text" json:"address"`
	Phone       string     `gorm:"type:varchar(20);not null" json:"phone"`
	Email       string     `gorm:"type:varchar(50)" json:"email"`
	CreatedAt   time.Time  `gorm:"type:timestamp;default:now()" json:"created_at"`
	UpdatedAt   *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt   *time.Time `gorm:"type:timestamp" json:"deleted_at"`

	// Relationships
	Tenant        Tenants         `gorm:"foreignKey:TenantID;references:ID" json:"tenant,omitempty"`
	TrxOrders     []TrxOrders     `gorm:"foreignKey:CustomerID;references:ID" json:"trx_orders,omitempty"`
	Notifications []Notifications `gorm:"foreignKey:TargetCustomer;references:ID" json:"notifications,omitempty"`
}
