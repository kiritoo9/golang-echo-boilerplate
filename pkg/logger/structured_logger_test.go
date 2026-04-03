package logger

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewStructuredLogger(t *testing.T) {
	var buf bytes.Buffer
	logger := NewStructuredLogger(InfoLevel, &buf, "test-host", "test-service")

	assert.NotNil(t, logger)
	assert.Equal(t, InfoLevel, logger.GetLevel())
}

func TestNewStructuredLoggerWithDefaults(t *testing.T) {
	logger := NewStructuredLoggerWithDefaults(DebugLevel)

	assert.NotNil(t, logger)
	assert.Equal(t, DebugLevel, logger.GetLevel())
}

func TestStructuredLogger_LogLevelFiltering_Debug(t *testing.T) {
	var buf bytes.Buffer
	logger := NewStructuredLogger(InfoLevel, &buf, "test-host", "test-service")

	// Log at Debug level (should be filtered out)
	logger.Debug("debug message", StringField("key", "value"))

	// Buffer should be empty
	assert.Empty(t, buf.String())
}

func TestStructuredLogger_LogLevelFiltering_Info(t *testing.T) {
	var buf bytes.Buffer
	logger := NewStructuredLogger(InfoLevel, &buf, "test-host", "test-service")

	// Log at Info level
	logger.Info("info message", StringField("key", "value"))

	// Buffer should not be empty
	assert.NotEmpty(t, buf.String())
}

func TestStructuredLogger_LogLevelFiltering_Warn(t *testing.T) {
	var buf bytes.Buffer
	logger := NewStructuredLogger(ErrorLevel, &buf, "test-host", "test-service")

	// Log at Warn level (should be filtered out)
	logger.Warn("warn message", StringField("key", "value"))

	// Buffer should be empty
	assert.Empty(t, buf.String())
}

func TestStructuredLogger_LogLevelFiltering_Error(t *testing.T) {
	var buf bytes.Buffer
	logger := NewStructuredLogger(ErrorLevel, &buf, "test-host", "test-service")

	// Log at Error level
	logger.Error("error message", StringField("key", "value"))

	// Buffer should not be empty
	assert.NotEmpty(t, buf.String())
}

func TestStructuredLogger_JSONOutput(t *testing.T) {
	var buf bytes.Buffer
	logger := NewStructuredLogger(InfoLevel, &buf, "test-host", "test-service")

	logger.Info("test message", StringField("key1", "value1"), StringField("key2", "value2"))

	// Parse JSON output
	var logEntry map[string]interface{}
	err := json.Unmarshal(buf.Bytes(), &logEntry)
	require.NoError(t, err)

	assert.Equal(t, "test message", logEntry["message"])
	assert.Equal(t, "INFO", logEntry["level"])
	assert.Equal(t, "test-host", logEntry["hostname"])
	assert.Equal(t, "test-service", logEntry["service"])
	assert.NotNil(t, logEntry["timestamp"])
	assert.Equal(t, "value1", logEntry["key1"])
	assert.Equal(t, "value2", logEntry["key2"])
}

func TestStructuredLogger_SetLevel(t *testing.T) {
	var buf bytes.Buffer
	logger := NewStructuredLogger(InfoLevel, &buf, "test-host", "test-service")

	// Change level to Debug
	logger.SetLevel(DebugLevel)
	assert.Equal(t, DebugLevel, logger.GetLevel())

	// Debug logs should now appear
	logger.Debug("debug message")
	assert.NotEmpty(t, buf.String())

	// Reset buffer
	buf.Reset()

	// Change level to Error
	logger.SetLevel(ErrorLevel)
	assert.Equal(t, ErrorLevel, logger.GetLevel())

	// Info logs should be filtered
	logger.Info("info message")
	assert.Empty(t, buf.String())
}

func TestStructuredLogger_GetLevel(t *testing.T) {
	logger := NewStructuredLoggerWithDefaults(WarnLevel)
	assert.Equal(t, WarnLevel, logger.GetLevel())
}

func TestStructuredLogger_With(t *testing.T) {
	var buf bytes.Buffer
	logger := NewStructuredLogger(InfoLevel, &buf, "test-host", "test-service")

	// With should return same logger (fields are passed per call)
	loggerWithContext := logger.With(StringField("context", "value"))
	assert.Equal(t, logger, loggerWithContext)
}

func TestStructuredLogger_MultipleFields(t *testing.T) {
	var buf bytes.Buffer
	logger := NewStructuredLogger(InfoLevel, &buf, "test-host", "test-service")

	fields := []Field{
		StringField("string_field", "value"),
		IntField("int_field", 42),
		DurationField("duration_field", 100*time.Millisecond),
		TimeField("time_field", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)),
		ErrField(assert.AnError),
	}

	logger.Info("multi-field message", fields...)

	var logEntry map[string]interface{}
	err := json.Unmarshal(buf.Bytes(), &logEntry)
	require.NoError(t, err)

	assert.Equal(t, "value", logEntry["string_field"])
	assert.Equal(t, float64(42), logEntry["int_field"])
	assert.NotNil(t, logEntry["duration_field"])
	assert.NotNil(t, logEntry["time_field"])
	assert.NotNil(t, logEntry["error"])
}

func TestStructuredLogger_NilFields(t *testing.T) {
	var buf bytes.Buffer
	logger := NewStructuredLogger(InfoLevel, &buf, "test-host", "test-service")

	logger.Info("message with nil fields")

	var logEntry map[string]interface{}
	err := json.Unmarshal(buf.Bytes(), &logEntry)
	require.NoError(t, err)

	assert.Equal(t, "message with nil fields", logEntry["message"])
}

func TestStructuredLogger_TimestampFormat(t *testing.T) {
	var buf bytes.Buffer
	logger := NewStructuredLogger(InfoLevel, &buf, "test-host", "test-service")

	logger.Info("timestamp test")

	var logEntry map[string]interface{}
	err := json.Unmarshal(buf.Bytes(), &logEntry)
	require.NoError(t, err)

	assert.NotNil(t, logEntry["timestamp"])
	timestampStr, ok := logEntry["timestamp"].(string)
	require.True(t, ok)

	// Parse timestamp to verify format
	_, err = time.Parse(time.RFC3339Nano, timestampStr)
	assert.NoError(t, err)
}

func TestStructuredLogger_FatalPanics(t *testing.T) {
	if os.Getenv("TEST_FATAL") == "1" {
		var buf bytes.Buffer
		logger := NewStructuredLogger(InfoLevel, &buf, "test-host", "test-service")

		logger.Fatal("fatal message")

		t.Fatal("should not reach here")
	}

	// Test that Fatal calls os.Exit(1)
	cmd := exec.Command(os.Args[0], "-test.run=TestStructuredLogger_FatalPanics")
	cmd.Env = append(os.Environ(), "TEST_FATAL=1")
	err := cmd.Run()

	// Exit code should be 1
	if err == nil {
		t.Fatal("expected exit code 1, got nil")
	}
	if exitErr, ok := err.(*exec.ExitError); !ok || exitErr.ExitCode() != 1 {
		t.Fatalf("expected exit code 1, got %v", err)
	}
}

func TestContext_NewContext(t *testing.T) {
	ctx := NewContext()

	assert.NotNil(t, ctx)
	assert.Empty(t, ctx.RequestID)
	assert.Empty(t, ctx.UserID)
}

func TestContext_WithRequestID(t *testing.T) {
	ctx := NewContext()
	result := ctx.WithRequestID("test-id")

	assert.Equal(t, ctx, result) // Should return same context
	assert.Equal(t, "test-id", ctx.RequestID)
}

func TestContext_WithUserID(t *testing.T) {
	ctx := NewContext()
	result := ctx.WithUserID("user-123")

	assert.Equal(t, ctx, result)
	assert.Equal(t, "user-123", ctx.UserID)
}

func TestContext_WithIPAddress(t *testing.T) {
	ctx := NewContext()
	result := ctx.WithIPAddress("192.168.1.1")

	assert.Equal(t, ctx, result)
	assert.Equal(t, "192.168.1.1", ctx.IPAddress)
}

func TestContext_WithUserAgent(t *testing.T) {
	ctx := NewContext()
	result := ctx.WithUserAgent("Mozilla/5.0")

	assert.Equal(t, ctx, result)
	assert.Equal(t, "Mozilla/5.0", ctx.UserAgent)
}

func TestContext_WithMethod(t *testing.T) {
	ctx := NewContext()
	result := ctx.WithMethod("POST")

	assert.Equal(t, ctx, result)
	assert.Equal(t, "POST", ctx.Method)
}

func TestContext_WithPath(t *testing.T) {
	ctx := NewContext()
	result := ctx.WithPath("/api/v1/users")

	assert.Equal(t, ctx, result)
	assert.Equal(t, "/api/v1/users", ctx.Path)
}

func TestContext_WithStatusCode(t *testing.T) {
	ctx := NewContext()
	result := ctx.WithStatusCode(200)

	assert.Equal(t, ctx, result)
	assert.Equal(t, 200, ctx.StatusCode)
}

func TestContext_WithLatency(t *testing.T) {
	latency := 150 * time.Millisecond
	ctx := NewContext()
	result := ctx.WithLatency(latency)

	assert.Equal(t, ctx, result)
	assert.Equal(t, latency, ctx.Latency)
}

func TestContext_ToFields(t *testing.T) {
	ctx := NewContext().
		WithRequestID("req-123").
		WithUserID("user-456").
		WithIPAddress("192.168.1.1").
		WithUserAgent("Mozilla/5.0").
		WithMethod("GET").
		WithPath("/api/users").
		WithStatusCode(200).
		WithLatency(100 * time.Millisecond)

	fields := ctx.ToFields()

	assert.Len(t, fields, 8)

	fieldMap := make(map[string]interface{})
	for _, f := range fields {
		fieldMap[f.Key] = f.Value
	}

	assert.Equal(t, "req-123", fieldMap["request_id"])
	assert.Equal(t, "user-456", fieldMap["user_id"])
	assert.Equal(t, "192.168.1.1", fieldMap["ip_address"])
	assert.Equal(t, "Mozilla/5.0", fieldMap["user_agent"])
	assert.Equal(t, "GET", fieldMap["method"])
	assert.Equal(t, "/api/users", fieldMap["path"])
	assert.Equal(t, 200, fieldMap["status_code"])
	assert.Equal(t, fieldMap["latency"], 100*time.Millisecond)
}

func TestContext_ToFields_EmptyContext(t *testing.T) {
	ctx := NewContext()
	fields := ctx.ToFields()

	assert.Empty(t, fields)
}

func TestContext_ToFields_PartialContext(t *testing.T) {
	ctx := NewContext().
		WithRequestID("req-123").
		WithUserID("user-456")

	fields := ctx.ToFields()
	assert.Len(t, fields, 2)

	fieldMap := make(map[string]interface{})
	for _, f := range fields {
		fieldMap[f.Key] = f.Value
	}

	assert.Equal(t, "req-123", fieldMap["request_id"])
	assert.Equal(t, "user-456", fieldMap["user_id"])
	_, hasIPAddress := fieldMap["ip_address"]
	assert.False(t, hasIPAddress)
}

func TestStringField(t *testing.T) {
	field := StringField("key", "value")

	assert.Equal(t, "key", field.Key)
	assert.Equal(t, "value", field.Value)
}

func TestIntField(t *testing.T) {
	field := IntField("count", 42)

	assert.Equal(t, "count", field.Key)
	assert.Equal(t, 42, field.Value)
}

func TestDurationField(t *testing.T) {
	duration := 150 * time.Millisecond
	field := DurationField("latency", duration)

	assert.Equal(t, "latency", field.Key)
	assert.Equal(t, duration, field.Value)
}

func TestTimeField(t *testing.T) {
	now := time.Now()
	field := TimeField("timestamp", now)

	assert.Equal(t, "timestamp", field.Key)
	assert.Equal(t, now, field.Value)
}

func TestErrField(t *testing.T) {
	err := errors.New("test error")
	field := ErrField(err)

	assert.Equal(t, "error", field.Key)
	assert.Equal(t, err, field.Value)
}
