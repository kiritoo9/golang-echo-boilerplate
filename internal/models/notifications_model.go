package models

import (
	"time"
)

type Notifications struct {
	ID             UUID       `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	TargetUser     *UUID      `gorm:"type:uuid" json:"target_user"`
	TargetCustomer *UUID      `gorm:"type:uuid" json:"target_customer"`
	Code           string     `gorm:"type:varchar(100)" json:"code"`
	Title          string     `gorm:"type:varchar(100)" json:"title"`
	Contents       string     `gorm:"type:text" json:"contents"`
	UrlHref        string     `gorm:"type:varchar(150)" json:"url_href"`
	Payload        JSONB      `gorm:"type:jsonb" json:"payload"`
	NotifImg       string     `gorm:"type:varchar(100)" json:"notif_img"`
	IsRead         bool       `gorm:"type:boolean;default:false" json:"is_read"`
	CreatedAt      time.Time  `gorm:"type:timestamp;default:now()" json:"created_at"`
	UpdatedAt      *time.Time `gorm:"type:timestamp" json:"updated_at"`

	// Relationships
	User     *Users       `gorm:"foreignKey:TargetUser;references:ID" json:"user,omitempty"`
	Customer *MsCustomers `gorm:"foreignKey:TargetCustomer;references:ID" json:"customer,omitempty"`
}
