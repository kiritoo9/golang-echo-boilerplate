package repository

import (
	"wecomerz-be/internal/models"

	"gorm.io/gorm"
)

type TenantsRepository struct {
	DB *gorm.DB
}

func NewTenantsRepository(db *gorm.DB) *TenantsRepository {
	return &TenantsRepository{
		DB: db,
	}
}

// CreateTenant creates a new tenant
func (r *TenantsRepository) CreateTenant(tenant *models.Tenants) error {
	return r.DB.Create(tenant).Error
}

// GetTenantByCode retrieves a tenant by code
func (r *TenantsRepository) GetTenantByCode(code string) (*models.Tenants, error) {
	var tenant models.Tenants
	err := r.DB.Where("code = ?", code).First(&tenant).Error
	if err != nil {
		return nil, err
	}
	return &tenant, nil
}

// GetTenantByID retrieves a tenant by ID
func (r *TenantsRepository) GetTenantByID(id models.UUID) (*models.Tenants, error) {
	var tenant models.Tenants
	err := r.DB.Where("id = ?", id).First(&tenant).Error
	if err != nil {
		return nil, err
	}
	return &tenant, nil
}
