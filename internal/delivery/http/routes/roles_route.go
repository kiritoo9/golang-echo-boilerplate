package routes

import (
	"wecomerz-be/internal/delivery/http/handlers"
	"wecomerz-be/pkg/middleware"

	"github.com/labstack/echo/v4"
)

func NewRolesRoutes(
	g *echo.Group,
	rolesHandler *handlers.RolesHandler,
) {
	g.GET("/roles", middleware.AuthMiddleware(rolesHandler.GetRoles))
}
