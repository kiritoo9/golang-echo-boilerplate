package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"wecomerz-be/configs"
	"wecomerz-be/database"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

var defaultEnv string

func init() {
	// Default to development, can be overridden by build tag
	defaultEnv = "development"
}

func main() {
	// Get environment from argument or use default
	env := defaultEnv
	if len(os.Args) > 1 {
		env = os.Args[1]
	}

	// Load configuration
	if err := configs.LoadConfig(env); err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize database
	db, err := database.InitDB(
		configs.AppConfig.DBHost,
		configs.AppConfig.DBUser,
		configs.AppConfig.DBPass,
		configs.AppConfig.DBName,
		configs.AppConfig.DBPort,
	)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.CloseDB(db)

	// Get underlying sql.DB for closing
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get sql.DB: %v", err)
	}

	// Initialize Echo
	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())
	e.Use(middleware.Gzip())

	// Health check endpoint
	e.GET("/health", func(c echo.Context) error {
		// Check database connection
		if err := sqlDB.Ping(); err != nil {
			return c.JSON(http.StatusServiceUnavailable, map[string]interface{}{
				"status":   "error",
				"database": "disconnected",
				"message":  err.Error(),
			})
		}

		return c.JSON(http.StatusOK, map[string]interface{}{
			"status":   "ok",
			"database": "connected",
			"app":      configs.AppConfig.AppName,
			"version":  configs.AppConfig.AppVer,
			"env":      configs.AppConfig.Env,
		})
	})

	// API routes
	api := e.Group("/api/v1")
	{
		api.GET("/", func(c echo.Context) error {
			return c.JSON(http.StatusOK, map[string]interface{}{
				"message": "Welcome to WeComerz API",
				"version": configs.AppConfig.AppVer,
			})
		})
	}

	// Start server in a goroutine
	go func() {
		addr := ":" + configs.AppConfig.AppPort
		if env == "production" {
			log.Printf("Starting %s server in production mode on %s", configs.AppConfig.AppName, addr)
		} else {
			log.Printf("Starting %s server in development mode on %s", configs.AppConfig.AppName, addr)
		}

		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited gracefully")
}
