package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Logger *zap.Logger

// InitLogger initializes the global logger with JSON output to stdout
func InitLogger(level string) {
	// Parse log level
	var zapLevel zapcore.Level
	switch level {
	case "DEBUG":
		zapLevel = zapcore.DebugLevel
	case "INFO":
		zapLevel = zapcore.InfoLevel
	case "WARN":
		zapLevel = zapcore.WarnLevel
	case "ERROR":
		zapLevel = zapcore.ErrorLevel
	default:
		zapLevel = zapcore.InfoLevel
	}

	// Create encoder config
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "timestamp",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "message",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// Create core
	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		zapcore.AddSync(os.Stdout),
		zapLevel,
	)

	// Create logger
	Logger = zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
}

// Debug logs a debug message with key-value pairs
// Example: logger.Debug("debug message", "key1", value1, "key2", value2)
func Debug(msg string, keyvals ...interface{}) {
	fields := keyvalsToFields(keyvals...)
	Logger.Debug(msg, fields...)
}

// Info logs an info message with key-value pairs
// Example: logger.Info("user logged in", "user_id", "123", "ip", "192.168.1.1")
func Info(msg string, keyvals ...interface{}) {
	fields := keyvalsToFields(keyvals...)
	Logger.Info(msg, fields...)
}

// Warn logs a warning message with key-value pairs
// Example: logger.Warn("rate limit exceeded", "ip", "192.168.1.1", "attempts", 5)
func Warn(msg string, keyvals ...interface{}) {
	fields := keyvalsToFields(keyvals...)
	Logger.Warn(msg, fields...)
}

// Error logs an error message with key-value pairs
// Example: logger.Error("failed to login", "email", "user@example.com", "err", err)
func Error(msg string, keyvals ...interface{}) {
	fields := keyvalsToFields(keyvals...)
	Logger.Error(msg, fields...)
}

// keyvalsToFields converts alternating key-value pairs to zap.Field
func keyvalsToFields(keyvals ...interface{}) []zap.Field {
	if len(keyvals)%2 != 0 {
		keyvals = append(keyvals, "<missing>")
	}

	fields := make([]zap.Field, 0, len(keyvals)/2)
	for i := 0; i < len(keyvals); i += 2 {
		key, ok := keyvals[i].(string)
		if !ok {
			key = "unknown_key"
		}
		value := keyvals[i+1]

		switch v := value.(type) {
		case string:
			fields = append(fields, zap.String(key, v))
		case int:
			fields = append(fields, zap.Int(key, v))
		case int64:
			fields = append(fields, zap.Int64(key, v))
		case float64:
			fields = append(fields, zap.Float64(key, v))
		case bool:
			fields = append(fields, zap.Bool(key, v))
		case error:
			fields = append(fields, zap.Error(v))
		default:
			fields = append(fields, zap.Any(key, v))
		}
	}

	return fields
}

// Sync flushes any buffered log entries
func Sync() {
	if Logger != nil {
		_ = Logger.Sync()
	}
}
