package models

import (
	"time"
)

type Users struct {
	ID             string     `gorm:"type:varchar(50);primaryKey" json:"id"`
	RoleID         *string    `gorm:"type:varchar(50)" json:"role_id"`
	Email          string     `gorm:"type:varchar(50);not null" json:"email"`
	Password       string     `gorm:"type:varchar(100);not null" json:"password"`
	FullName       string     `gorm:"type:text" json:"full_name"`
	Phone          string     `gorm:"type:varchar(20)" json:"phone"`
	ProfilePicture string     `gorm:"type:varchar(100)" json:"profile_picture"`
	IsActive       bool       `gorm:"type:bool;default:false" json:"is_active"`
	CreatedAt      time.Time  `gorm:"type:timestamp" json:"created_at"`
	UpdatedAt      *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt      *time.Time `gorm:"type:timestamp" json:"deleted_at"`
}
