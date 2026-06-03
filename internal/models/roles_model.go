package models

import (
	"time"
)

type Roles struct {
	ID          string     `gorm:"type:varchar(50);primaryKey" json:"id"`
	Name        string     `gorm:"type:varchar(50)" json:"name"`
	Description string     `gorm:"type:text" json:"description"`
	CreatedAt   time.Time  `gorm:"type:timestamp" json:"created_at"`
	UpdatedAt   *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt   *time.Time `gorm:"type:timestamp" json:"deleted_at"`
}
