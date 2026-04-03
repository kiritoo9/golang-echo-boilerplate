package routes

import (
	"strings"
	"wekomerz-backend/internal/config"
	"wekomerz-backend/internal/delivery/http/handler"
	"wekomerz-backend/internal/delivery/http/middleware"
	"wekomerz-backend/pkg/response"

	"github.com/labstack/echo/v4"
	echomiddleware "github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
	_ "github.com/swaggo/files"
)

// SetupRoutes configures all application routes
func SetupRoutes(e *echo.Echo, authHandler *handler.AuthHandler, userHandler *handler.UserHandler, cfg *config.Config) {
	// Middleware
	e.Use(middleware.LoggerMiddleware)
	e.Use(echomiddleware.Recover())
	e.Use(echomiddleware.CORS())

	// Health check
	e.GET("/", func(c echo.Context) error {
		return response.Success(c, "Wekomerz API is running", map[string]interface{}{
			"version":         "1.0.0",
			"active_versions": cfg.GetActiveVersions(),
			"default_version": cfg.DefaultAPIVersion,
		})
	})

	// Swagger documentation
	conf, err := config.LoadConfig()
	if err == nil {
		println(conf.AppEnv)
		if strings.ToLower(conf.AppEnv) == "development" {
			e.GET("/swagger/*", echoSwagger.WrapHandler)
		}
	}

	// Serve static files (public access)
	e.Static("/files", cfg.UploadDir)

	// Public routes
	SetupAuthRoutes(e, authHandler)

	// Setup versioned API routes
	activeVersions := cfg.GetActiveVersions()
	for _, version := range activeVersions {
		version = strings.TrimSpace(version)
		apiGroup := e.Group("/api/" + version)
		apiGroup.Use(middleware.JWTMiddleware(cfg.JWTSecret))

		// Setup version-specific routes
		switch version {
		case "v1":
			SetupUserRoutes(apiGroup, userHandler)
			// Add file routes for v1
			SetupFileRoutes(apiGroup, handler.NewFileHandler(cfg))
			// Add future versions here
			// case "v2":
			//     SetupUserRoutesV2(apiGroup, userHandlerV2)
		}
	}
}
