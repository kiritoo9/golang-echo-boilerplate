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
func (r *TenantUsersRepository) GetTenantUserByUserID(userID string) (*models.TenantUsers, error) {
	var tenantUser models.TenantUsers
	err := r.DB.Where("user_id = ?", userID).First(&tenantUser).Error
	if err != nil {
		return nil, err
	}
	return &tenantUser, nil
}

// GetTenantUserByUserAndTenant retrieves tenant user by user ID and tenant ID
func (r *TenantUsersRepository) GetTenantUserByUserAndTenant(userID, tenantID string) (*models.TenantUsers, error) {
	var tenantUser models.TenantUsers
	err := r.DB.Where("user_id = ? AND tenant_id = ?", userID, tenantID).First(&tenantUser).Error
	if err != nil {
		return nil, err
	}
	return &tenantUser, nil
}

// GetTenantUserWithRole retrieves tenant user with role information
func (r *TenantUsersRepository) GetTenantUserWithRole(userID string) (*models.TenantUsers, *models.Roles, error) {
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
