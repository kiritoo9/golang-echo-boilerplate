package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"wekomerz-backend/pkg/logger"

	"github.com/labstack/echo/v4"
)

var (
	appLogger logger.Logger
)

// InitLogger initializes application logger
func InitLogger(log logger.Logger) {
	appLogger = log
}

// CustomResponseWriter wraps echo ResponseWriter to capture status code
type CustomResponseWriter struct {
	io.Writer
	http.ResponseWriter
	statusCode int
}

func (w *CustomResponseWriter) WriteHeader(code int) {
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *CustomResponseWriter) Write(b []byte) (int, error) {
	return w.ResponseWriter.Write(b)
}

// LoggerMiddleware logs all HTTP requests with detailed information
func LoggerMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		start := time.Now()

		// Generate request ID if not present
		requestID := c.Response().Header().Get(echo.HeaderXRequestID)
		if requestID == "" {
			requestID = generateRequestID()
			c.Response().Header().Set(echo.HeaderXRequestID, requestID)
		}

		// Set request ID in context
		ctx := logger.WithRequestID(c.Request().Context(), requestID)
		c.SetRequest(c.Request().Clone(ctx))

		// Read request body for error logging
		var requestBody string
		if c.Request().Body != nil && c.Request().Method != http.MethodGet {
			bodyBytes, err := io.ReadAll(c.Request().Body)
			if err == nil && len(bodyBytes) > 0 {
				requestBody = string(bodyBytes)
				// Restore body for further reading
				c.Request().Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			}
		}

		// Process request and capture response
		err := next(c)

		// Get status code from response
		statusCode := c.Response().Status
		if statusCode == 0 {
			statusCode = http.StatusOK
		}

		// Calculate duration
		duration := time.Since(start)

		// Determine log level based on status code and error
		var logLevel logger.LogLevel = logger.InfoLevel
		if err != nil || statusCode >= 500 {
			logLevel = logger.ErrorLevel
		} else if statusCode >= 400 {
			logLevel = logger.WarnLevel
		}

		// Build log fields
		fields := []logger.Field{
			logger.StringField("method", c.Request().Method),
			logger.StringField("uri", c.Request().RequestURI),
			logger.IntField("status", statusCode),
			logger.DurationField("latency", duration),
			logger.StringField("remote_ip", c.RealIP()),
			logger.StringField("user_agent", c.Request().UserAgent()),
			logger.StringField("request_id", requestID),
		}

		// Add user info from context if available (from JWT middleware)
		if userID := c.Get("user_id"); userID != nil {
			fields = append(fields, logger.F("user_id", userID))
		}
		if email := c.Get("email"); email != nil {
			fields = append(fields, logger.F("email", email))
		}

		// Log error if present
		if err != nil {
			fields = append(fields, logger.ErrField(err))
		}

		// Log request body for errors
		if err != nil && requestBody != "" {
			// Try to pretty print JSON if possible
			var prettyJSON interface{}
			if jsonErr := json.Unmarshal([]byte(requestBody), &prettyJSON); jsonErr == nil {
				fields = append(fields, logger.F("request_body", prettyJSON))
			} else {
				fields = append(fields, logger.StringField("request_body", requestBody))
			}
		}

		// Log request
		if appLogger != nil {
			message := "HTTP request"
			if err != nil {
				message = "HTTP request failed"
			}

			switch logLevel {
			case logger.DebugLevel:
				appLogger.Debug(message, fields...)
			case logger.InfoLevel:
				appLogger.Info(message, fields...)
			case logger.WarnLevel:
				appLogger.Warn(message, fields...)
			case logger.ErrorLevel:
				appLogger.Error(message, fields...)
			case logger.FatalLevel:
				appLogger.Fatal(message, fields...)
			}
		}

		return err
	}
}

// generateRequestID generates a unique request ID
func generateRequestID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

// randomString generates a random string of specified length
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[int(time.Now().UnixNano()+int64(i))%len(charset)]
	}
	return string(b)
}
