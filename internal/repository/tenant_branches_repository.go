package repository

import (
	"wecomerz-be/internal/models"

	"gorm.io/gorm"
)

type TenantBranchesRepository struct {
	DB *gorm.DB
}

func NewTenantBranchesRepository(db *gorm.DB) *TenantBranchesRepository {
	return &TenantBranchesRepository{
		DB: db,
	}
}

// CreateBranch creates a new branch
func (r *TenantBranchesRepository) CreateBranch(branch *models.TenantBranches) error {
	return r.DB.Create(branch).Error
}

// GetBranchByCode retrieves a branch by code
func (r *TenantBranchesRepository) GetBranchByCode(code string) (*models.TenantBranches, error) {
	var branch models.TenantBranches
	err := r.DB.Where("code = ?", code).First(&branch).Error
	if err != nil {
		return nil, err
	}
	return &branch, nil
}

// GetBranchByID retrieves a branch by ID
func (r *TenantBranchesRepository) GetBranchByID(id models.UUID) (*models.TenantBranches, error) {
	var branch models.TenantBranches
	err := r.DB.Where("id = ?", id).First(&branch).Error
	if err != nil {
		return nil, err
	}
	return &branch, nil
}
