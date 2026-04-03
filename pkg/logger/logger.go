package logger

import (
	"context"
	"time"
)

// LogLevel represents the severity level of a log entry
type LogLevel int

const (
	// DebugLevel logs are typically voluminous, and are usually disabled in production
	DebugLevel LogLevel = iota
	// InfoLevel is the default logging priority
	InfoLevel
	// WarnLevel logs are more important than Info, but don't need individual human review
	WarnLevel
	// ErrorLevel logs are high-priority. If an application is running smoothly,
	// it shouldn't generate any error-level logs
	ErrorLevel
	// FatalLevel logs a message and then calls os.Exit(1)
	FatalLevel
)

// String returns the string representation of the log level
func (l LogLevel) String() string {
	switch l {
	case DebugLevel:
		return "DEBUG"
	case InfoLevel:
		return "INFO"
	case WarnLevel:
		return "WARN"
	case ErrorLevel:
		return "ERROR"
	case FatalLevel:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// Logger is the interface for logging operations
type Logger interface {
	// Debug logs a message at DebugLevel
	Debug(msg string, fields ...Field)

	// Info logs a message at InfoLevel
	Info(msg string, fields ...Field)

	// Warn logs a message at WarnLevel
	Warn(msg string, fields ...Field)

	// Error logs a message at ErrorLevel
	Error(msg string, fields ...Field)

	// Fatal logs a message at FatalLevel and exits the application
	Fatal(msg string, fields ...Field)

	// With adds a field to the logger context
	With(fields ...Field) Logger

	// SetLevel sets the minimum log level
	SetLevel(level LogLevel)

	// GetLevel returns the current log level
	GetLevel() LogLevel
}

// Field is a key-value pair for structured logging
type Field struct {
	Key   string
	Value interface{}
}

// F creates a Field with the given key and value
func F(key string, value interface{}) Field {
	return Field{Key: key, Value: value}
}

// StringField creates a string field
func StringField(key, value string) Field {
	return Field{Key: key, Value: value}
}

// IntField creates an int field
func IntField(key string, value int) Field {
	return Field{Key: key, Value: value}
}

// DurationField creates a duration field
func DurationField(key string, value time.Duration) Field {
	return Field{Key: key, Value: value}
}

// TimeField creates a time field
func TimeField(key string, value time.Time) Field {
	return Field{Key: key, Value: value}
}

// ErrField creates an error field
func ErrField(err error) Field {
	return Field{Key: "error", Value: err}
}

// Context provides context for logging
type Context struct {
	RequestID  string
	UserID     string
	IPAddress  string
	UserAgent  string
	Method     string
	Path       string
	StatusCode int
	Latency    time.Duration
	RemoteAddr string
}

// NewContext creates a new logging context
func NewContext() *Context {
	return &Context{}
}

// WithRequestID sets the request ID
func (c *Context) WithRequestID(requestID string) *Context {
	c.RequestID = requestID
	return c
}

// WithUserID sets the user ID
func (c *Context) WithUserID(userID string) *Context {
	c.UserID = userID
	return c
}

// WithIPAddress sets the IP address
func (c *Context) WithIPAddress(ip string) *Context {
	c.IPAddress = ip
	return c
}

// WithUserAgent sets the user agent
func (c *Context) WithUserAgent(ua string) *Context {
	c.UserAgent = ua
	return c
}

// WithMethod sets the HTTP method
func (c *Context) WithMethod(method string) *Context {
	c.Method = method
	return c
}

// WithPath sets the request path
func (c *Context) WithPath(path string) *Context {
	c.Path = path
	return c
}

// WithStatusCode sets the status code
func (c *Context) WithStatusCode(code int) *Context {
	c.StatusCode = code
	return c
}

// WithLatency sets the latency
func (c *Context) WithLatency(latency time.Duration) *Context {
	c.Latency = latency
	return c
}

// ToFields converts context to log fields
func (c *Context) ToFields() []Field {
	fields := []Field{}
	if c.RequestID != "" {
		fields = append(fields, StringField("request_id", c.RequestID))
	}
	if c.UserID != "" {
		fields = append(fields, StringField("user_id", c.UserID))
	}
	if c.IPAddress != "" {
		fields = append(fields, StringField("ip_address", c.IPAddress))
	}
	if c.UserAgent != "" {
		fields = append(fields, StringField("user_agent", c.UserAgent))
	}
	if c.Method != "" {
		fields = append(fields, StringField("method", c.Method))
	}
	if c.Path != "" {
		fields = append(fields, StringField("path", c.Path))
	}
	if c.StatusCode != 0 {
		fields = append(fields, IntField("status_code", c.StatusCode))
	}
	if c.Latency > 0 {
		fields = append(fields, DurationField("latency", c.Latency))
	}
	if c.RemoteAddr != "" {
		fields = append(fields, StringField("remote_addr", c.RemoteAddr))
	}
	return fields
}

// ctxKey is the key type for storing context in request context
type ctxKey string

const (
	// RequestIDKey is the context key for request ID
	RequestIDKey ctxKey = "request_id"
	// UserIDKey is the context key for user ID
	UserIDKey ctxKey = "user_id"
	// LogContextKey is the context key for log context
	LogContextKey ctxKey = "log_context"
)

// WithRequestID adds request ID to context
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, RequestIDKey, requestID)
}

// GetRequestID gets request ID from context
func GetRequestID(ctx context.Context) string {
	if v := ctx.Value(RequestIDKey); v != nil {
		return v.(string)
	}
	return ""
}

// WithUserID adds user ID to context
func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, UserIDKey, userID)
}

// GetUserID gets user ID from context
func GetUserID(ctx context.Context) string {
	if v := ctx.Value(UserIDKey); v != nil {
		return v.(string)
	}
	return ""
}
