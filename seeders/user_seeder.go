package main

import (
	"fmt"
	"log"
	"wekomerz-backend/internal/config"
	"wekomerz-backend/internal/domain/entity"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Load config with environment-specific .env file
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	log.Printf("Running in %s environment", cfg.AppEnv)

	// Database connection using config
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBSSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	log.Println("Database connected successfully")

	// Hash password for all users
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("password123!"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("Failed to hash password: %v", err)
	}

	// Seed data
	users := []entity.User{
		{
			ID:           uuid.New(),
			Email:        "admin@wekomerz.com",
			PasswordHash: string(hashedPassword),
			FullName:     "Administrator",
			Role:         "admin",
			IsActive:     true,
		},
		{
			ID:           uuid.New(),
			Email:        "staff@wekomerz.com",
			PasswordHash: string(hashedPassword),
			FullName:     "Staff User 1",
			Role:         "staff",
			IsActive:     true,
		},
	}

	// Insert users
	for _, user := range users {
		// Check if user already exists
		var existingUser entity.User
		result := db.Where("email = ?", user.Email).First(&existingUser)
		if result.Error == nil {
			log.Printf("User %s already exists, skipping...\n", user.Email)
			continue
		}

		// Create new user
		if err := db.Create(&user).Error; err != nil {
			log.Printf("Failed to create user %s: %v\n", user.Email, err)
		} else {
			log.Printf("Created user: %s (%s)\n", user.Email, user.FullName)
		}
	}

	log.Println("User seeding completed successfully!")
}
