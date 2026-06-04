package routes

import (
	"wecomerz-be/internal/delivery/http/handlers"
	"wecomerz-be/pkg/middleware"

	"github.com/labstack/echo/v4"
)

func NewAuthRoutes(
	g *echo.Group,
	authHandler *handlers.AuthHandler,
) {
	g.POST("/regist", authHandler.Register)
	g.POST("/login", authHandler.Login)
	g.POST("/refresh_token", authHandler.RefreshToken)
	g.GET("/logout", middleware.AuthMiddleware(authHandler.Logout))
}
