package routes

import (
	"wekomerz-backend/internal/delivery/http/handler"

	"github.com/labstack/echo/v4"
)

// SetupFileRoutes configures file upload and retrieval routes
func SetupFileRoutes(apiGroup *echo.Group, fileHandler *handler.FileHandler) {
	// Upload file
	apiGroup.POST("/files/upload", fileHandler.Upload)

	// Get file info
	apiGroup.GET("/files/:file_path", fileHandler.GetFile)
}
