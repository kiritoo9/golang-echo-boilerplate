package handler

import (
	"context"
	"wekomerz-backend/internal/config"
	"wekomerz-backend/pkg/filestorage"
	"wekomerz-backend/pkg/response"

	"github.com/labstack/echo/v4"
)

// FileHandler handles file upload and retrieval operations
type FileHandler struct {
	fileService *filestorage.FileService
}

// NewFileHandler creates a new file handler
func NewFileHandler(cfg *config.Config) *FileHandler {
	return &FileHandler{
		fileService: filestorage.NewFileService(cfg),
	}
}

// UploadRequest represents the file upload request body
type UploadRequest struct {
	Filename   string `json:"filename" validate:"required"`
	Base64Data string `json:"base64_data" validate:"required"`
	Category   string `json:"category"`
}

// Upload handles file upload from base64 string
// @Summary Upload file
// @Description Upload a file from base64 string
// @Tags Files
// @Accept json
// @Produce json
// @Param request body UploadRequest true "File upload request"
// @Success 200 {object} response.Response{data=filestorage.FileResponse}
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/files/upload [post]
// @Security BearerAuth
func (h *FileHandler) Upload(c echo.Context) error {
	ctx := context.Background()

	// Bind and validate request
	var req UploadRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	// Convert to filestorage request
	uploadReq := filestorage.UploadRequest{
		Filename:   req.Filename,
		Base64Data: req.Base64Data,
		Category:   req.Category,
	}

	// Upload file
	result, err := h.fileService.Upload(ctx, uploadReq)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Success(c, "File uploaded successfully", result)
}

// GetFile handles getting file information
// @Summary Get file URL
// @Description Get URL for an uploaded file
// @Tags Files
// @Produce json
// @Param file_path path string true "File path (relative to upload directory)"
// @Success 200 {object} response.Response{data=filestorage.FileURL}
// @Failure 404 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/files/{file_path} [get]
// @Security BearerAuth
func (h *FileHandler) GetFile(c echo.Context) error {
	ctx := context.Background()

	// Get file path from URL parameter
	filePath := c.Param("file_path")

	// Get file URL
	fileURL, err := h.fileService.Get(ctx, filePath)
	if err != nil {
		return response.NotFound(c, err.Error())
	}

	return response.Success(c, "File URL retrieved successfully", fileURL)
}
