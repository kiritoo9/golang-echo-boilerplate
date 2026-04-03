package logger

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewLogger_Default(t *testing.T) {
	// Test with environment variables not set
	config, _ := LoadConfigFromEnv()
	logger, _, err := NewLogger(config)

	assert.NoError(t, err)
	assert.NotNil(t, logger)
	assert.Equal(t, InfoLevel, logger.GetLevel()) // Default level
}

func TestNewLogger_WithEnvLevel(t *testing.T) {
	// Set environment variable
	os.Setenv("LOG_LEVEL", "DEBUG")
	defer os.Unsetenv("LOG_LEVEL")

	config, _ := LoadConfigFromEnv()
	logger, _, err := NewLogger(config)

	assert.NoError(t, err)
	assert.NotNil(t, logger)
	assert.Equal(t, DebugLevel, logger.GetLevel())
}

func TestNewLogger_WithEnvOutput_Stdout(t *testing.T) {
	os.Setenv("LOG_LEVEL", "INFO")
	os.Setenv("LOG_OUTPUT", "stdout")
	defer func() {
		os.Unsetenv("LOG_LEVEL")
		os.Unsetenv("LOG_OUTPUT")
	}()

	config, _ := LoadConfigFromEnv()
	logger, _, err := NewLogger(config)

	assert.NoError(t, err)
	assert.NotNil(t, logger)
	assert.Equal(t, InfoLevel, logger.GetLevel())
}

func TestNewLogger_WithEnvOutput_Stderr(t *testing.T) {
	os.Setenv("LOG_LEVEL", "ERROR")
	os.Setenv("LOG_OUTPUT", "stderr")
	defer func() {
		os.Unsetenv("LOG_LEVEL")
		os.Unsetenv("LOG_OUTPUT")
	}()

	config, _ := LoadConfigFromEnv()
	logger, _, err := NewLogger(config)

	assert.NoError(t, err)
	assert.NotNil(t, logger)
	assert.Equal(t, ErrorLevel, logger.GetLevel())
}

func TestNewLogger_WithInvalidLevel(t *testing.T) {
	os.Setenv("LOG_LEVEL", "INVALID")
	defer os.Unsetenv("LOG_LEVEL")

	config, _ := LoadConfigFromEnv()
	logger, _, err := NewLogger(config)

	// Should fall back to default level
	assert.NoError(t, err)
	assert.NotNil(t, logger)
	assert.Equal(t, InfoLevel, logger.GetLevel())
}

func TestNewLogger_WithInvalidOutput(t *testing.T) {
	os.Setenv("LOG_LEVEL", "INFO")
	os.Setenv("LOG_OUTPUT", "invalid://output")
	defer func() {
		os.Unsetenv("LOG_LEVEL")
		os.Unsetenv("LOG_OUTPUT")
	}()

	config, _ := LoadConfigFromEnv()
	logger, _, err := NewLogger(config)

	// Should fall back to stdout
	assert.NoError(t, err)
	assert.NotNil(t, logger)
	assert.Equal(t, InfoLevel, logger.GetLevel())
}

func TestNewLogger_AllLogLevels(t *testing.T) {
	testCases := []struct {
		envLevel      string
		expectedLevel LogLevel
	}{
		{"DEBUG", DebugLevel},
		{"debug", DebugLevel},
		{"INFO", InfoLevel},
		{"info", InfoLevel},
		{"WARN", WarnLevel},
		{"warn", WarnLevel},
		{"ERROR", ErrorLevel},
		{"error", ErrorLevel},
		{"FATAL", FatalLevel},
		{"fatal", FatalLevel},
	}

	for _, tc := range testCases {
		os.Setenv("LOG_LEVEL", tc.envLevel)
		defer os.Unsetenv("LOG_LEVEL")

		config, _ := LoadConfigFromEnv()
		logger, _, _ := NewLogger(config)
		assert.Equal(t, tc.expectedLevel, logger.GetLevel(),
			"Level mismatch for env: %s", tc.envLevel)
	}
}
func TestLogLevel_String(t *testing.T) {
	testCases := []struct {
		level       LogLevel
		expectedStr string
	}{
		{DebugLevel, "DEBUG"},
		{InfoLevel, "INFO"},
		{WarnLevel, "WARN"},
		{ErrorLevel, "ERROR"},
		{FatalLevel, "FATAL"},
	}

	for _, tc := range testCases {
		assert.Equal(t, tc.expectedStr, tc.level.String())
	}
}

func TestLogLevel_Unknown(t *testing.T) {
	unknownLevel := LogLevel(999)
	result := unknownLevel.String()

	assert.Equal(t, "UNKNOWN", result)
}
