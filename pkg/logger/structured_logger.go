package logger

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/labstack/echo/v4"
)

// StructuredLogger implements structured JSON logging
type StructuredLogger struct {
	level      LogLevel
	writer     io.Writer
	timeFormat string
	hostname   string
	service    string
}

// NewStructuredLogger creates a new structured logger
func NewStructuredLogger(level LogLevel, writer io.Writer, hostname, service string) Logger {
	return &StructuredLogger{
		level:      level,
		writer:     writer,
		timeFormat: time.RFC3339Nano,
		hostname:   hostname,
		service:    service,
	}
}

// NewStructuredLoggerWithDefaults creates a structured logger with sensible defaults
func NewStructuredLoggerWithDefaults(level LogLevel) Logger {
	hostname, _ := os.Hostname()
	return NewStructuredLogger(level, os.Stdout, hostname, "wekomerz-api")
}

// log writes a log entry at the specified level
func (l *StructuredLogger) log(level LogLevel, msg string, fields []Field) {
	if level < l.level {
		return
	}

	entry := map[string]interface{}{
		"timestamp": time.Now().Format(l.timeFormat),
		"level":     level.String(),
		"message":   msg,
		"service":   l.service,
		"hostname":  l.hostname,
	}

	// Add fields
	for _, field := range fields {
		entry[field.Key] = field.Value
	}

	// Marshal to JSON
	data, err := json.Marshal(entry)
	if err != nil {
		fmt.Fprintf(l.writer, `{"timestamp":"%s","level":"ERROR","message":"failed to marshal log entry","error":"%s"}`,
			time.Now().Format(l.timeFormat), err.Error())
		return
	}

	// Write to output
	fmt.Fprintln(l.writer, string(data))
}

// Debug logs a message at DebugLevel
func (l *StructuredLogger) Debug(msg string, fields ...Field) {
	l.log(DebugLevel, msg, fields)
}

// Info logs a message at InfoLevel
func (l *StructuredLogger) Info(msg string, fields ...Field) {
	l.log(InfoLevel, msg, fields)
}

// Warn logs a message at WarnLevel
func (l *StructuredLogger) Warn(msg string, fields ...Field) {
	l.log(WarnLevel, msg, fields)
}

// Error logs a message at ErrorLevel
func (l *StructuredLogger) Error(msg string, fields ...Field) {
	l.log(ErrorLevel, msg, fields)
}

// Fatal logs a message at FatalLevel and exits the application
func (l *StructuredLogger) Fatal(msg string, fields ...Field) {
	l.log(FatalLevel, msg, fields)
	os.Exit(1)
}

// With adds fields to the logger context
// Note: This returns the same logger since fields are passed per log call
func (l *StructuredLogger) With(fields ...Field) Logger {
	return l
}

// SetLevel sets the minimum log level
func (l *StructuredLogger) SetLevel(level LogLevel) {
	l.level = level
}

// GetLevel returns the current log level
func (l *StructuredLogger) GetLevel() LogLevel {
	return l.level
}

// LogFromContext logs a message with context from Echo request
func (l *StructuredLogger) LogFromContext(c echo.Context, level LogLevel, msg string, fields ...Field) {
	// Add request context fields
	contextFields := []Field{
		StringField("request_id", GetRequestID(c.Request().Context())),
		StringField("method", c.Request().Method),
		StringField("path", c.Path()),
		StringField("remote_addr", c.RealIP()),
	}

	if userID := c.Get("user_id"); userID != nil {
		contextFields = append(contextFields, F("user_id", userID))
	}

	// Append user-provided fields
	contextFields = append(contextFields, fields...)

	l.log(level, msg, contextFields)
}
