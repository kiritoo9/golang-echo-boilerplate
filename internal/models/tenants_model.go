package models

import (
	"time"
)

type Tenants struct {
	ID             string     `gorm:"type:varchar(50);primaryKey" json:"id"`
	Code           string     `gorm:"type:varchar(100);not null" json:"code"`
	Name           string     `gorm:"type:varchar(200);not null" json:"name"`
	Description    string     `gorm:"type:text" json:"description"`
	Address        string     `gorm:"type:text" json:"address"`
	Phone          string     `gorm:"type:varchar(20)" json:"phone"`
	Email          string     `gorm:"type:varchar(50)" json:"email"`
	Website        string     `gorm:"type:varchar(100)" json:"website"`
	ProfilePicture string     `gorm:"type:varchar(100)" json:"profile_picture"`
	ProfileBanner  string     `gorm:"type:varchar(100)" json:"profile_banner"`
	IsActive       bool       `gorm:"type:bool;default:false" json:"is_active"`
	CreatedAt      time.Time  `gorm:"type:timestamp" json:"created_at"`
	UpdatedAt      *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt      *time.Time `gorm:"type:timestamp" json:"deleted_at"`
}
