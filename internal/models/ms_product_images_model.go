package models

import (
	"time"
)

type MsProductImages struct {
	ID        UUID       `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	ProductID UUID       `gorm:"type:uuid;not null" json:"product_id"`
	ImgTitle  string     `gorm:"type:text" json:"img_title"`
	ImgName   string     `gorm:"type:varchar(150)" json:"img_name"`
	ImgExt    string     `gorm:"type:varchar(50)" json:"img_ext"`
	ImgSize   float64    `gorm:"type:numeric;default:0" json:"img_size"`
	ImgPath   string     `gorm:"type:varchar(150)" json:"img_path"`
	CreatedAt time.Time  `gorm:"type:timestamp;default:now()" json:"created_at"`
	UpdatedAt *time.Time `gorm:"type:timestamp" json:"updated_at"`
	DeletedAt *time.Time `gorm:"type:timestamp" json:"deleted_at"`

	// Relationships
	Product MsProducts `gorm:"foreignKey:ProductID;references:ID" json:"product,omitempty"`
}
