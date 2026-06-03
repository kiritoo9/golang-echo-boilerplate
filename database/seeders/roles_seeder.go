package seeders

import (
	"fmt"
	"time"
	"wecomerz-be/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func SeedRoles(db *gorm.DB) error {
	roles := []models.Roles{
		{
			ID:          uuid.New().String(),
			Name:        "super_admin",
			Description: "Super administrator with full access",
			CreatedAt:   time.Now(),
		},
		{
			ID:          uuid.New().String(),
			Name:        "owner",
			Description: "Tenant owner with full access to tenant resources",
			CreatedAt:   time.Now(),
		},
		{
			ID:          uuid.New().String(),
			Name:        "admin",
			Description: "Administrator with limited access",
			CreatedAt:   time.Now(),
		},
	}

	for _, role := range roles {
		// Check if role already exists
		var existingRole models.Roles
		result := db.Where("name = ?", role.Name).First(&existingRole)
		if result.Error == gorm.ErrRecordNotFound {
			// Role doesn't exist, create it
			if err := db.Create(&role).Error; err != nil {
				return fmt.Errorf("failed to seed role %s: %v", role.Name, err)
			}
			fmt.Printf("✓ Role '%s' created\n", role.Name)
		} else {
			fmt.Printf("⊘ Role '%s' already exists, skipping\n", role.Name)
		}
	}

	return nil
}
