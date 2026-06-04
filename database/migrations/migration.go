package migrations

import (
	"fmt"
	"log"
	"wecomerz-be/internal/models"

	"gorm.io/gorm"
)

func Migrate(DB *gorm.DB) {
	// Create UUID extension if not exists (required for uuid_generate_v4())
	if err := DB.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\"").Error; err != nil {
		log.Fatal(fmt.Printf("Error while creating uuid-ossp extension: %v", err))
	}
	fmt.Println("UUID extension created/verified!")

	// AutoMigrate models
	err := DB.AutoMigrate(
		&models.Roles{},
		&models.Users{},
		&models.UserSessions{},
		&models.Tenants{},
		&models.TenantSettings{},
		&models.TenantAgents{},
		&models.TenantBranches{},
		&models.TenantUsers{},
		&models.MsCategories{},
		&models.MsProducts{},
		&models.MsProductImages{},
		&models.MsCustomers{},
		&models.TrxOrders{},
		&models.TrxOrderItems{},
		&models.Notifications{},
	)

	if err != nil {
		log.Fatal(fmt.Printf("Error while migrating database: %v", err))
	}
	fmt.Println("Database successfully migrated!")
}
