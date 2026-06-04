package repository

import (
	"wecomerz-be/internal/models"

	"gorm.io/gorm"
)

type RolesRepository struct {
	DB *gorm.DB
}

func NewRolesRepository(db *gorm.DB) *RolesRepository {
	return &RolesRepository{
		DB: db,
	}
}

func (r *RolesRepository) GetAll(page, limit int, search, orderBy, orderDir string) ([]models.Roles, int64, error) {
	var roles []models.Roles
	var total int64

	query := r.DB.Model(&models.Roles{})

	// Apply search filter
	if search != "" {
		searchPattern := "%" + search + "%"
		query = query.Where("name ILIKE ? OR description ILIKE ?", searchPattern, searchPattern)
	}

	// Count total records before pagination
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply ordering
	if orderBy != "" {
		orderDirection := "asc"
		if orderDir == "desc" {
			orderDirection = "desc"
		}
		query = query.Order(orderBy + " " + orderDirection)
	} else {
		// Default ordering by created_at desc
		query = query.Order("created_at desc")
	}

	// Apply pagination
	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Find(&roles).Error; err != nil {
		return nil, 0, err
	}

	return roles, total, nil
}
