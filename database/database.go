package database

import (
	"fmt"
	"log"
	"strings"
	"time"
	"wecomerz-be/configs"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connection(config configs.Config) *gorm.DB {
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

	sqlDB, _ := DB.DB()
	sqlDB.SetMaxIdleConns(25)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)
	sqlDB.SetConnMaxLifetime(2 * time.Hour)
	return DB
}
