package migrations

import (
	"fmt"
	"log"
	"wecomerz-be/internal/models"

	"gorm.io/gorm"
)

func Migrate(DB *gorm.DB) {
	err := DB.AutoMigrate(
		&models.Roles{},
		&models.Users{},
		&models.UserSessions{},
		&models.Tenants{},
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
