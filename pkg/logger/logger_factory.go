package logger

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds logger configuration
type Config struct {
	Level      LogLevel
	Output     string // stdout, stderr, or file path
	FileConfig *FileConfig
}

// FileConfig holds file logger configuration
type FileConfig struct {
	MaxSize    int64 // in bytes
	MaxBackups int
	MaxAge     string // duration string (e.g., "30d", "24h")
}

// ParseLogLevel parses log level from string
func ParseLogLevel(levelStr string) LogLevel {
	switch strings.ToUpper(levelStr) {
	case "DEBUG":
		return DebugLevel
	case "INFO":
		return InfoLevel
	case "WARN", "WARNING":
		return WarnLevel
	case "ERROR":
		return ErrorLevel
	case "FATAL":
		return FatalLevel
	default:
		return InfoLevel // Default to INFO
	}
}

// ParseDuration parses duration string (e.g., "30d", "24h", "60m")
func ParseDuration(durationStr string) (int, error) {
	if durationStr == "" {
		return 0, nil
	}

	durationStr = strings.ToLower(durationStr)
	unit := durationStr[len(durationStr)-1:]
	valueStr := durationStr[:len(durationStr)-1]

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return 0, fmt.Errorf("invalid duration value: %s", valueStr)
	}

	var multiplier int
	switch unit {
	case "s":
		multiplier = 1
	case "m":
		multiplier = 60
	case "h":
		multiplier = 60 * 60
	case "d":
		multiplier = 60 * 60 * 24
	default:
		return 0, fmt.Errorf("invalid duration unit: %s", unit)
	}

	return value * multiplier, nil
}

// LoadConfigFromEnv loads logger configuration from environment variables
func LoadConfigFromEnv() (*Config, error) {
	// Load .env file if it exists
	_ = godotenv.Load()

	config := &Config{
		Level:  InfoLevel,
		Output: "stdout",
	}

	// Parse log level
	if levelStr := os.Getenv("LOG_LEVEL"); levelStr != "" {
		config.Level = ParseLogLevel(levelStr)
	}

	// Parse output
	if output := os.Getenv("LOG_OUTPUT"); output != "" {
		config.Output = strings.ToLower(output)
	}

	// Parse file config if output is file
	if strings.HasPrefix(config.Output, "file:") {
		filePath := strings.TrimPrefix(config.Output, "file:")
		config.Output = filePath

		// Parse max size
		if maxSizeStr := os.Getenv("LOG_MAX_SIZE"); maxSizeStr != "" {
			maxSize, err := strconv.ParseInt(maxSizeStr, 10, 64)
			if err == nil {
				config.FileConfig = &FileConfig{MaxSize: maxSize * 1024 * 1024} // Convert MB to bytes
			}
		} else {
			// Default: 100MB
			config.FileConfig = &FileConfig{MaxSize: 100 * 1024 * 1024}
		}

		// Parse max backups
		if maxBackupsStr := os.Getenv("LOG_MAX_BACKUPS"); maxBackupsStr != "" {
			maxBackups, err := strconv.Atoi(maxBackupsStr)
			if err == nil {
				config.FileConfig.MaxBackups = maxBackups
			}
		} else {
			// Default: 10 backups
			config.FileConfig.MaxBackups = 10
		}

		// Parse max age
		if maxAgeStr := os.Getenv("LOG_MAX_AGE"); maxAgeStr != "" {
			config.FileConfig.MaxAge = maxAgeStr
		} else {
			// Default: 30 days
			config.FileConfig.MaxAge = "30d"
		}
	}

	return config, nil
}

// NewLogger creates a logger based on configuration
func NewLogger(config *Config) (Logger, *FileLogger, error) {
	// Create base logger
	baseLogger := NewStructuredLoggerWithDefaults(config.Level)

	// If output is stdout or stderr, return base logger
	if config.Output == "stdout" || config.Output == "stderr" {
		return baseLogger, nil, nil
	}

	// If output is file, create file logger
	if config.FileConfig != nil {
		maxAgeSeconds, err := ParseDuration(config.FileConfig.MaxAge)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid max age: %w", err)
		}

		fileLogger := NewFileLogger(
			baseLogger,
			config.Output,
			config.FileConfig.MaxSize,
			config.FileConfig.MaxBackups,
			time.Duration(maxAgeSeconds)*time.Second,
		)

		return baseLogger, fileLogger, nil
	}

	return baseLogger, nil, nil
}

// NewLoggerWithDefaults creates a logger with default configuration
func NewLoggerWithDefaults() (Logger, *FileLogger, error) {
	config, err := LoadConfigFromEnv()
	if err != nil {
		// Fall back to defaults
		config = &Config{
			Level:  InfoLevel,
			Output: "stdout",
		}
	}

	return NewLogger(config)
}
