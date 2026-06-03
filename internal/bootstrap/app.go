package bootstrap

import (
	"wecomerz-be/configs"
	"wecomerz-be/internal/delivery/http/handlers"
	"wecomerz-be/internal/delivery/http/routes"
	"wecomerz-be/internal/usecase"

	"github.com/labstack/echo/v4"
)

type App struct {
	Echo *echo.Echo
}

func NewApp(config *configs.Config) *App {
	// Init cores
	e := echo.New()
	publicApi := e.Group("/api")

	// DB := pgsql.Connection(*config)

	// Load repositories

	// Load usecases
	healthUC := usecase.NewHealthUsecase()

	// load handlers
	healthHandler := handlers.NewHealthHandler(healthUC)

	// load routes
	routes.NewHealthRoutes(publicApi, healthHandler)

	// return
	return &App{
		Echo: e,
	}
}
