package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"wekomerz-backend/internal/config"

	"database/sql"

	_ "github.com/lib/pq"
)

func main() {
	// Parse command line arguments
	action := flag.String("action", "up", "Migration action: up or down")
	env := flag.String("env", "", "Environment (development, staging, production)")
	flag.Parse()

	// Set APP_ENV if provided
	if *env != "" {
		os.Setenv("APP_ENV", *env)
	}

	// Load config
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	log.Printf("Running migration: %s in %s environment", *action, cfg.AppEnv)

	// Database connection string
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode)

	// Connect to database
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Create migrations table if not exists
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		log.Fatalf("Failed to create migrations table: %v", err)
	}

	// Get migration files
	migrationsDir := "migrations"
	files, err := ioutil.ReadDir(migrationsDir)
	if err != nil {
		log.Fatalf("Failed to read migrations directory: %v", err)
	}

	// Filter and sort migration files
	var migrationFiles []string
	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".sql") {
			continue
		}
		// Skip down migration files
		if strings.HasSuffix(file.Name(), "_down.sql") {
			continue
		}
		migrationFiles = append(migrationFiles, file.Name())
	}
	sort.Strings(migrationFiles)

	// Execute migration
	switch *action {
	case "up":
		if err := migrateUp(db, migrationFiles, migrationsDir); err != nil {
			log.Fatalf("Migration failed: %v", err)
		}
		log.Println("Migration completed successfully!")
	case "down":
		if err := migrateDown(db, migrationFiles, migrationsDir); err != nil {
			log.Fatalf("Migration failed: %v", err)
		}
		log.Println("Rollback completed successfully!")
	default:
		log.Fatalf("Unknown action: %s. Use 'up' or 'down'", *action)
	}
}

func migrateUp(db *sql.DB, files []string, dir string) error {
	// Get applied migrations
	rows, err := db.Query("SELECT version FROM schema_migrations ORDER BY version")
	if err != nil {
		return fmt.Errorf("failed to get applied migrations: %w", err)
	}
	defer rows.Close()

	applied := make(map[string]bool)
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return fmt.Errorf("failed to scan migration version: %w", err)
		}
		applied[version] = true
	}

	// Run pending migrations
	for _, file := range files {
		version := strings.TrimSuffix(file, ".sql")
		if applied[version] {
			log.Printf("Skipping migration: %s (already applied)", file)
			continue
		}

		log.Printf("Applying migration: %s", file)
		content, err := ioutil.ReadFile(filepath.Join(dir, file))
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", file, err)
		}

		// Execute migration
		if _, err := db.Exec(string(content)); err != nil {
			return fmt.Errorf("failed to execute migration %s: %w", file, err)
		}

		// Record migration
		if _, err := db.Exec("INSERT INTO schema_migrations (version) VALUES ($1)", version); err != nil {
			return fmt.Errorf("failed to record migration %s: %w", file, err)
		}

		log.Printf("Applied migration: %s", file)
	}

	return nil
}

func migrateDown(db *sql.DB, files []string, dir string) error {
	// Get applied migrations in reverse order
	rows, err := db.Query("SELECT version FROM schema_migrations ORDER BY version DESC")
	if err != nil {
		return fmt.Errorf("failed to get applied migrations: %w", err)
	}
	defer rows.Close()

	applied := []string{}
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return fmt.Errorf("failed to scan migration version: %w", err)
		}
		applied = append(applied, version)
	}

	if len(applied) == 0 {
		log.Println("No migrations to rollback")
		return nil
	}

	// Rollback last migration
	version := applied[0]
	downFile := filepath.Join(dir, version+"_down.sql")

	// Check if down migration file exists
	if _, err := os.Stat(downFile); os.IsNotExist(err) {
		log.Printf("Warning: No down migration file found for %s. Skipping.", version)
		return nil
	}

	log.Printf("Rolling back migration: %s", version)
	content, err := ioutil.ReadFile(downFile)
	if err != nil {
		return fmt.Errorf("failed to read down migration file %s: %w", downFile, err)
	}

	// Execute rollback
	if _, err := db.Exec(string(content)); err != nil {
		return fmt.Errorf("failed to execute rollback for %s: %w", version, err)
	}

	// Remove migration record
	if _, err := db.Exec("DELETE FROM schema_migrations WHERE version = $1", version); err != nil {
		return fmt.Errorf("failed to remove migration record %s: %w", version, err)
	}

	log.Printf("Rolled back migration: %s", version)
	return nil
}
