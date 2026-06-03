package configs

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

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

	JwtKey string

	Env string
}

func LoadConfig() Config {
	env := os.Getenv("ENV")
	AppEnv := "development"
	if env != "" {
		AppEnv = strings.ToLower(env)
	}

	// Load environment file based on env parameter
	if err := godotenv.Load(fmt.Sprintf(".env.%s", AppEnv)); err != nil {
		log.Printf("Warning: Error loading .env.%s file: %v", AppEnv, err)
		if err := godotenv.Load(); err != nil {
			log.Printf("Warning: Error loading .env file: %v", err)
		}
	}

	return Config{
		AppName: getEnv("APP_NAME", "wecomerz-be"),
		AppPort: getEnv("APP_PORT", "8080"),
		AppVer:  getEnv("APP_VER", "1.0.0"),

		DBHost: getEnv("DB_HOST", "localhost"),
		DBUser: getEnv("DB_USER", "postgres"),
		DBPass: getEnv("DB_PASS", "postgres"),
		DBName: getEnv("DB_NAME", "wecomerz_db"),
		DBPort: getEnv("DB_PORT", "5432"),

		JwtKey: getEnv("JWT_KEY", "super-secret-key"),

		Env: AppEnv,
	}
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
