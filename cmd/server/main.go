package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"wekomerz-backend/cmd/server/routes"
	_ "wekomerz-backend/docs"
	"wekomerz-backend/internal/config"
	"wekomerz-backend/internal/delivery/http/handler"
	httpMiddleware "wekomerz-backend/internal/delivery/http/middleware"
	"wekomerz-backend/internal/infrastructure/database"
	"wekomerz-backend/internal/usecase"
	"wekomerz-backend/pkg/logger"

	"github.com/labstack/echo/v4"
)

// @title Wekomerz API
// @version 1.0
// @description This is the Wekomerz backend API documentation
// @termsOfService http://swagger.io/terms/

// @contact.name Wekomerz Support
// @contact.url http://www.swagger.io/support
// @contact.email support@wekomerz.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:5000
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	// Load configuration (automatically loads environment-specific .env file)
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logger
	logConfig := &logger.Config{
		Level:  cfg.LogLevel,
		Output: cfg.LogOutput,
		FileConfig: &logger.FileConfig{
			MaxSize:    cfg.LogMaxSize * 1024 * 1024, // Convert MB to bytes
			MaxBackups: cfg.LogMaxBackups,
			MaxAge:     cfg.LogMaxAge,
		},
	}

	appLogger, fileLogger, err := logger.NewLogger(logConfig)
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}

	// Initialize middleware logger
	httpMiddleware.InitLogger(appLogger)

	// Log startup information
	appLogger.Info("Starting Wekomerz API",
		logger.StringField("version", "1.0"),
		logger.StringField("environment", cfg.AppEnv),
		logger.StringField("port", cfg.AppPort),
	)

	// Initialize database
	if err := database.InitDB(cfg); err != nil {
		appLogger.Fatal("Failed to connect to database", logger.ErrField(err))
	}
	appLogger.Info("Database connected successfully")

	// Initialize repositories
	userRepo := database.NewUserRepository(database.GetDB())

	// Initialize usecases
	authUsecase := usecase.NewAuthUsecase(userRepo, cfg)
	userUsecase := usecase.NewUserUsecase(userRepo, cfg)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authUsecase, cfg)
	userHandler := handler.NewUserHandler(userUsecase, cfg)

	// Initialize Echo
	e := echo.New()

	// Setup all routes
	routes.SetupRoutes(e, authHandler, userHandler, cfg)

	// Graceful shutdown
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
		<-sig

		appLogger.Info("Shutting down server...")

		// Close file logger if exists
		if fileLogger != nil {
			fileLogger.Close()
		}

		if err := e.Close(); err != nil {
			appLogger.Error("Error closing server", logger.ErrField(err))
		}

		appLogger.Info("Server stopped")
	}()

	// Start server
	appLogger.Info("Server is ready to accept requests")
	if err := e.Start(":" + cfg.AppPort); err != nil {
		appLogger.Fatal("Failed to start server", logger.ErrField(err))
	}
}
