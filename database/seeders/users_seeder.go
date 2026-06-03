package seeders

import (
	"fmt"
	"time"
	"wecomerz-be/internal/models"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SeedUsers(db *gorm.DB) error {
	// Get super_admin role
	var role models.Roles
	result := db.Where("name = ?", "super_admin").First(&role)
	if result.Error != nil {
		return fmt.Errorf("super_admin role not found: %v", result.Error)
	}

	// Hash the default password
	password := "superadmin123"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %v", err)
	}

	// Create super_admin user
	user := models.Users{
		ID:             uuid.New().String(),
		RoleID:         &role.ID,
		Email:          "superadmin@wecomerz.com",
		Password:       string(hashedPassword),
		FullName:       "Super Admin",
		Phone:          "",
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
		fmt.Printf("⊘ User '%s' already exists, skipping\n", user.Email)
	}

	return nil
}
