package models

import (
	"time"
)

type Notifications struct {
	ID             string     `gorm:"type:varchar(50);primaryKey" json:"id"`
	TargetUser     *string    `gorm:"type:varchar(50)" json:"target_user"`
	TargetCustomer *string    `gorm:"type:varchar(50)" json:"target_customer"`
	Code           string     `gorm:"type:varchar(100)" json:"code"`
	Title          string     `gorm:"type:varchar(100)" json:"title"`
	Contents       string     `gorm:"type:text" json:"contents"`
	UrlHref        string     `gorm:"type:varchar(150)" json:"url_href"`
	Payload        JSONB      `gorm:"type:jsonb" json:"payload"`
	NotifImg       string     `gorm:"type:varchar(100)" json:"notif_img"`
	IsRead         bool       `gorm:"type:bool;default:false" json:"is_read"`
	CreatedAt      time.Time  `gorm:"type:timestamp" json:"created_at"`
	UpdatedAt      *time.Time `gorm:"type:timestamp" json:"updated_at"`
}
