package main

import (
	"fmt"
	"wecomerz-be/configs"
	pgsql "wecomerz-be/database"
	"wecomerz-be/database/migrations"
)

func main() {
	DB, _ := pgsql.Connection(configs.LoadConfig())

	// Run migrations
	fmt.Println("Starting database migration...")
	migrations.Migrate(DB)

	fmt.Println("Migration completed successfully!")
}
