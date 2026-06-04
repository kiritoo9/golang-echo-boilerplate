package models

import (
	"time"
)

type Tenants struct {
	ID             UUID       `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	Code           string     `gorm:"type:varchar(100);not null" json:"code"`
	Name           string     `gorm:"type:varchar(200);not null" json:"name"`
	Description    string     `gorm:"type:text" json:"description"`
	Address        string     `gorm:"type:text" json:"address"`
	Phone          string     `gorm:"type:varchar(20)" json:"phone"`
	Email          string     `gorm:"type:varchar(50)" json:"email"`
	Website        string     `gorm:"type:varchar(100)" json:"website"`
	ProfilePicture string     `gorm:"type:varchar(100)" json:"profile_picture"`
	ProfileBanner  string     `gorm:"type:varchar(100)" json:"profile_banner"`
	IsActive       bool       `gorm:"type:boolean;default:false" json:"is_active"`
	CreatedAt      time.Time  `gorm:"type:timestamp;default:now()" json:"created_at"`
	UpdatedAt      *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt      *time.Time `gorm:"type:timestamp" json:"deleted_at"`

	// Relationships
	TenantUsers    []TenantUsers    `gorm:"foreignKey:TenantID;references:ID" json:"tenant_users,omitempty"`
	TenantAgents   []TenantAgents   `gorm:"foreignKey:TenantID;references:ID" json:"tenant_agents,omitempty"`
	TenantBranches []TenantBranches `gorm:"foreignKey:TenantID;references:ID" json:"tenant_branches,omitempty"`
	TenantSettings []TenantSettings `gorm:"foreignKey:TenantID;references:ID" json:"tenant_settings,omitempty"`
	MsCategories   []MsCategories   `gorm:"foreignKey:TenantID;references:ID" json:"ms_categories,omitempty"`
	MsProducts     []MsProducts     `gorm:"foreignKey:TenantID;references:ID" json:"ms_products,omitempty"`
	MsCustomers    []MsCustomers    `gorm:"foreignKey:TenantID;references:ID" json:"ms_customers,omitempty"`
	TrxOrders      []TrxOrders      `gorm:"foreignKey:TenantID;references:ID" json:"trx_orders,omitempty"`
}
