package configs

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppName string
	AppPort string
	AppVer  string

	DBHost string
	DBUser string
	DBPass string
	DBName string
	DBPort string

	Env string
}

var AppConfig *Config

func LoadConfig(env string) error {
	// Load environment file based on env parameter
	envFile := ".env." + env
	if err := godotenv.Load(envFile); err != nil {
		log.Printf("Warning: Error loading %s file: %v", envFile, err)
		// Fallback to default .env file
		if err := godotenv.Load(); err != nil {
			log.Printf("Warning: Error loading .env file: %v", err)
		}
	}

	AppConfig = &Config{
		AppName: getEnv("APP_NAME", "wecomerz-be"),
		AppPort: getEnv("APP_PORT", "8080"),
		AppVer:  getEnv("APP_VER", "1.0.0"),

		DBHost: getEnv("DB_HOST", "localhost"),
		DBUser: getEnv("DB_USER", "postgres"),
		DBPass: getEnv("DB_PASS", "postgres"),
		DBName: getEnv("DB_NAME", "wecomerz_db"),
		DBPort: getEnv("DB_PORT", "5432"),

		Env: env,
	}

	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
