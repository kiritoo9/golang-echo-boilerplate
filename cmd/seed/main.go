package main

import (
	"fmt"
	"log"
	"wecomerz-be/configs"
	pgsql "wecomerz-be/database"
	"wecomerz-be/database/seeders"
)

func main() {
	DB := pgsql.Connection(configs.LoadConfig())

	fmt.Println("Starting database seeding...")
	fmt.Println("==============================")

	// Seed roles first
	fmt.Println("Seeding roles...")
	if err := seeders.SeedRoles(DB); err != nil {
		log.Fatalf("Failed to seed roles: %v", err)
	}

	// Seed users
	fmt.Println("\nSeeding users...")
	if err := seeders.SeedUsers(DB); err != nil {
		log.Fatalf("Failed to seed users: %v", err)
	}

	// Seed tenant owner
	fmt.Println("\nSeeding tenant owner...")
	if err := seeders.SeedTenantOwner(DB); err != nil {
		log.Fatalf("Failed to seed tenant owner: %v", err)
	}

	fmt.Println("==============================")
	fmt.Println("✓ Seeding completed successfully!")
}
