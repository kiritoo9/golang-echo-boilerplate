package routes

import (
	"wekomerz-backend/internal/delivery/http/handler"

	"github.com/labstack/echo/v4"
)

// SetupUserRoutes configures user-related routes
func SetupUserRoutes(apiGroup *echo.Group, userHandler *handler.UserHandler) {
	apiGroup.GET("/users", userHandler.GetAll)
	apiGroup.GET("/users/:id", userHandler.GetByID)
	apiGroup.POST("/users", userHandler.Create)
	apiGroup.PUT("/users/:id", userHandler.Update)
	apiGroup.DELETE("/users/:id", userHandler.Delete)
}
