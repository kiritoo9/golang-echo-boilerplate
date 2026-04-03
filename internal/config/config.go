package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"wekomerz-backend/pkg/logger"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort string
	AppName string
	AppEnv  string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	JWTSecret        string
	JWTAccessExpiry  time.Duration
	JWTRefreshExpiry time.Duration

	// API Versioning
	APIVersions       string // Active API versions (comma-separated, e.g., "v1,v2")
	DefaultAPIVersion string // Default API version for clients

	// File Upload Configuration
	UploadDir    string   // Directory for uploaded files
	MaxFileSize  int64    // Maximum file size in bytes
	AllowedTypes []string // Allowed MIME types

	// Logging configuration
	LogLevel      logger.LogLevel
	LogOutput     string
	LogMaxSize    int64 // in MB
	LogMaxBackups int
	LogMaxAge     string
}

func LoadConfig() (*Config, error) {
	// Get APP_ENV from environment or use default
	appEnv := os.Getenv("APP_ENV")
	if appEnv == "" {
		appEnv = "development"
	}

	// Load environment-specific .env file
	envFile := ".env." + appEnv
	err := godotenv.Load(envFile)
	if err != nil {
		// Return config without error, .env file might not exist
	}

	cfg := &Config{
		AppPort: getEnv("APP_PORT", "8080"),
		AppName: getEnv("APP_NAME", "Wekomerz API"),
		AppEnv:  appEnv,

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "password"),
		DBName:     getEnv("DB_NAME", "wekomerz"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

		JWTSecret:        getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
		JWTAccessExpiry:  parseDuration(getEnv("JWT_ACCESS_EXPIRY", "15m")),
		JWTRefreshExpiry: parseDuration(getEnv("JWT_REFRESH_EXPIRY", "168h")),

		// API Versioning
		APIVersions:       getEnv("API_VERSIONS", "v1"),
		DefaultAPIVersion: getEnv("DEFAULT_API_VERSION", "v1"),

		// File Upload Configuration
		UploadDir:    getEnv("UPLOAD_DIR", "./uploads"),
		MaxFileSize:  parseInt64(getEnv("MAX_FILE_SIZE", "10485760")), // 10MB
		AllowedTypes: parseStringSlice(getEnv("ALLOWED_FILE_TYPES", "image/jpeg,image/png,image/gif,application/pdf")),

		// Logging configuration
		LogLevel:      logger.ParseLogLevel(getEnv("LOG_LEVEL", "INFO")),
		LogOutput:     getEnv("LOG_OUTPUT", "stdout"),
		LogMaxSize:    parseInt64(getEnv("LOG_MAX_SIZE", "100")),
		LogMaxBackups: parseInt(getEnv("LOG_MAX_BACKUPS", "10")),
		LogMaxAge:     getEnv("LOG_MAX_AGE", "30d"),
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func parseDuration(value string) time.Duration {
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 15 * time.Minute // Default 15 minutes
	}
	return duration
}

func parseInt(value string) int {
	var i int
	_, err := fmt.Sscanf(value, "%d", &i)
	if err != nil {
		return 0
	}
	return i
}

func parseInt64(value string) int64 {
	var i int64
	_, err := fmt.Sscanf(value, "%d", &i)
	if err != nil {
		return 0
	}
	return i
}

func parseStringSlice(value string) []string {
	if value == "" {
		return []string{}
	}

	// Split by comma and trim spaces
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))

	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}

	return result
}

// GetActiveVersions returns a list of active API versions
func (c *Config) GetActiveVersions() []string {
	if c.APIVersions == "" {
		return []string{"v1"}
	}
	return parseStringSlice(c.APIVersions)
}
