package seeders

import (
	"fmt"
	"time"
	"wecomerz-be/internal/models"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SeedTenantOwner(db *gorm.DB) error {
	// Get owner role
	var ownerRole models.Roles
	result := db.Where("name = ?", "owner").First(&ownerRole)
	if result.Error != nil {
		return fmt.Errorf("owner role not found: %v", result.Error)
	}

	// Create tenant
	tenant := models.Tenants{
		ID:             uuid.New().String(),
		Code:           "TEN-001",
		Name:           "Demo Tenant",
		Description:    "Demo tenant for testing purposes",
		Address:        "123 Main St, Jakarta, Indonesia",
		Phone:          "+6281234567890",
		Email:          "demo@tenant.com",
		Website:        "https://demo.wecomerz.com",
		ProfilePicture: "",
		ProfileBanner:  "",
		IsActive:       true,
		CreatedAt:      time.Now(),
	}

	// Check if tenant already exists
	var existingTenant models.Tenants
	result = db.Where("code = ?", tenant.Code).First(&existingTenant)
	if result.Error == gorm.ErrRecordNotFound {
		// Tenant doesn't exist, create it
		if err := db.Create(&tenant).Error; err != nil {
			return fmt.Errorf("failed to seed tenant: %v", err)
		}
		fmt.Printf("✓ Tenant '%s' created\n", tenant.Name)
	} else {
		// Tenant exists, use existing tenant
		tenant = existingTenant
		fmt.Printf("⊘ Tenant '%s' already exists, using existing\n", tenant.Name)
	}

	// Create tenant branch
	tenantBranch := models.TenantBranches{
		ID:          uuid.New().String(),
		TenantID:    tenant.ID,
		Code:        "BR-001",
		Name:        "Main Branch",
		Description: "Main branch of demo tenant",
		Address:     "123 Main St, Jakarta, Indonesia",
		Phone:       "+6281234567890",
		CreatedAt:   time.Now(),
	}

	// Check if tenant branch already exists
	var existingBranch models.TenantBranches
	result = db.Where("tenant_id = ? AND code = ?", tenantBranch.TenantID, tenantBranch.Code).First(&existingBranch)
	if result.Error == gorm.ErrRecordNotFound {
		// Branch doesn't exist, create it
		if err := db.Create(&tenantBranch).Error; err != nil {
			return fmt.Errorf("failed to seed tenant branch: %v", err)
		}
		fmt.Printf("✓ Tenant branch '%s' created\n", tenantBranch.Name)
	} else {
		fmt.Printf("⊘ Tenant branch '%s' already exists, skipping\n", tenantBranch.Name)
	}

	// Hash the default password
	password := "owner123"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %v", err)
	}

	// Create user (owner)
	user := models.Users{
		ID:             uuid.New().String(),
		RoleID:         nil, // Role will be determined from tenant_users
		Email:          "owner@demo.com",
		Password:       string(hashedPassword),
		FullName:       "Tenant Owner",
		Phone:          "+6281234567891",
		ProfilePicture: "",
		IsActive:       true,
		CreatedAt:      time.Now(),
	}

	// Check if user already exists
	var existingUser models.Users
	result = db.Where("email = ?", user.Email).First(&existingUser)
	if result.Error == gorm.ErrRecordNotFound {
		// User doesn't exist, create it
		if err := db.Create(&user).Error; err != nil {
			return fmt.Errorf("failed to seed user: %v", err)
		}
		fmt.Printf("✓ User '%s' created with password: %s\n", user.Email, password)
	} else {
		// User exists, use existing user
		user = existingUser
		fmt.Printf("⊘ User '%s' already exists, using existing\n", user.Email)
	}

	// Create tenant_user
	tenantUser := models.TenantUsers{
		ID:        uuid.New().String(),
		TenantID:  tenant.ID,
		UserID:    user.ID,
		RoleID:    ownerRole.ID,
		CreatedAt: time.Now(),
	}

	// Check if tenant_user already exists
	var existingTenantUser models.TenantUsers
	result = db.Where("tenant_id = ? AND user_id = ?", tenantUser.TenantID, tenantUser.UserID).First(&existingTenantUser)
	if result.Error == gorm.ErrRecordNotFound {
		// Tenant_user doesn't exist, create it
		if err := db.Create(&tenantUser).Error; err != nil {
			return fmt.Errorf("failed to seed tenant_user: %v", err)
		}
		fmt.Printf("✓ Tenant user created (User: %s, Tenant: %s, Role: %s)\n", user.Email, tenant.Code, ownerRole.Name)
	} else {
		fmt.Printf("⊘ Tenant user already exists for user '%s' in tenant '%s', skipping\n", user.Email, tenant.Code)
	}

	return nil
}
