package routes

import (
	"wecomerz-be/internal/delivery/http/handlers"

	"github.com/labstack/echo/v4"
)

func NewHealthRoutes(
	g *echo.Group,
	healthHandler *handlers.HealthHandler,
) {
	w := g.Group("/healthcheck")
	w.GET("", healthHandler.Check)
}
