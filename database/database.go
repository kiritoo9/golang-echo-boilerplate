package pgsql

import (
	"fmt"
	"log"
	"strings"
	"wecomerz-be/configs"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connection(config configs.Config) (*gorm.DB, *string) {
	dsn := fmt.Sprintf(
		`host=%s port=%s user=%s password=%s dbname=%s sslmode=disable`,
		config.DBHost, config.DBPort, config.DBUser, config.DBPass, config.DBName,
	)

	gormConfig := &gorm.Config{}
	if config.Env != "" && strings.ToLower(config.Env) == "development" {
		// only show query log on dev mode
		gormConfig = &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		}
	}

	DB, err := gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		log.Fatal("Failed to connect to database", err)
	}

	// send db to global connection
	return DB, nil
}
