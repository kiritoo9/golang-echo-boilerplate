package repository

import (
	"wecomerz-be/internal/models"

	"gorm.io/gorm"
)

type TenantUsersRepository struct {
	DB *gorm.DB
}

func NewTenantUsersRepository(db *gorm.DB) *TenantUsersRepository {
	return &TenantUsersRepository{
		DB: db,
	}
}

// GetTenantUserByUserID retrieves tenant user by user ID
func (r *TenantUsersRepository) GetTenantUserByUserID(userID models.UUID) (*models.TenantUsers, error) {
	var tenantUser models.TenantUsers
	err := r.DB.Where("user_id = ?", userID).First(&tenantUser).Error
	if err != nil {
		return nil, err
	}
	return &tenantUser, nil
}

// GetTenantUserByUserAndTenant retrieves tenant user by user ID and tenant ID
func (r *TenantUsersRepository) GetTenantUserByUserAndTenant(userID, tenantID models.UUID) (*models.TenantUsers, error) {
	var tenantUser models.TenantUsers
	err := r.DB.Where("user_id = ? AND tenant_id = ?", userID, tenantID).First(&tenantUser).Error
	if err != nil {
		return nil, err
	}
	return &tenantUser, nil
}

// GetTenantUserWithRole retrieves tenant user with role information
func (r *TenantUsersRepository) GetTenantUserWithRole(userID models.UUID) (*models.TenantUsers, *models.Roles, error) {
	var tenantUser models.TenantUsers
	err := r.DB.Where("user_id = ?", userID).First(&tenantUser).Error
	if err != nil {
		return nil, nil, err
	}

	var role models.Roles
	err = r.DB.Where("id = ?", tenantUser.RoleID).First(&role).Error
	if err != nil {
		return &tenantUser, nil, err
	}

	return &tenantUser, &role, nil
}

// CreateTenantUser creates a new tenant user
func (r *TenantUsersRepository) CreateTenantUser(tenantUser *models.TenantUsers) error {
	return r.DB.Create(tenantUser).Error
}
