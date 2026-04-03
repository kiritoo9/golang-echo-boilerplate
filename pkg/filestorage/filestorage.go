package filestorage

import (
	"context"
	"encoding/base64"
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"wekomerz-backend/internal/config"
)

// FileService handles file operations
type FileService struct {
	cfg *config.Config
}

// NewFileService creates a new file service instance
func NewFileService(cfg *config.Config) *FileService {
	return &FileService{
		cfg: cfg,
	}
}

// UploadRequest represents a file upload request
type UploadRequest struct {
	Filename   string `json:"filename" validate:"required"`
	Base64Data string `json:"base64_data" validate:"required"`
	Category   string `json:"category"` // Optional: images, documents, etc.
}

// FileResponse represents a file upload response
type FileResponse struct {
	Filename string `json:"filename"`
	FilePath string `json:"file_path"`
	URL      string `json:"url"`
	Size     int64  `json:"size"`
	MimeType string `json:"mime_type"`
}

// FileURL represents a file URL response
type FileURL struct {
	URL string `json:"url"`
}

// Upload saves a base64 encoded file to disk
func (s *FileService) Upload(ctx context.Context, req UploadRequest) (*FileResponse, error) {
	// Validate base64 data
	decoded, err := base64.StdEncoding.DecodeString(req.Base64Data)
	if err != nil {
		return nil, fmt.Errorf("invalid base64 data: %w", err)
	}

	// Check file size
	fileSize := int64(len(decoded))
	if fileSize > s.cfg.MaxFileSize {
		return nil, fmt.Errorf("file size %d exceeds maximum allowed size %d", fileSize, s.cfg.MaxFileSize)
	}

	// Detect MIME type
	mimeType := s.detectMimeType(decoded, req.Filename)
	if !s.isAllowedType(mimeType) {
		return nil, fmt.Errorf("file type %s is not allowed", mimeType)
	}

	// Sanitize filename
	sanitizedFilename := sanitizeFilename(req.Filename)

	// Generate unique filename
	uniqueFilename := generateUniqueFilename(sanitizedFilename)

	// Determine target directory
	targetDir := s.getUploadDir(req.Category)

	// Create directory if it doesn't exist
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create upload directory: %w", err)
	}

	// Create full file path
	filePath := filepath.Join(targetDir, uniqueFilename)

	// Write file to disk
	if err := os.WriteFile(filePath, decoded, 0644); err != nil {
		return nil, fmt.Errorf("failed to write file: %w", err)
	}

	// Generate URL
	url := s.generateURL(uniqueFilename, req.Category)

	// Remove upload directory prefix from file path for response
	relativePath := filepath.Join(req.Category, uniqueFilename)
	if req.Category == "" {
		relativePath = uniqueFilename
	}

	return &FileResponse{
		Filename: uniqueFilename,
		FilePath: relativePath,
		URL:      url,
		Size:     fileSize,
		MimeType: mimeType,
	}, nil
}

// Get returns the full URL for a file
func (s *FileService) Get(ctx context.Context, filePath string) (*FileURL, error) {
	// Construct full path
	fullPath := filepath.Join(s.cfg.UploadDir, filePath)

	// Check if file exists
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("file not found: %s", filePath)
	}

	// Generate URL
	url := s.generateURL(filepath.Base(filePath), filepath.Dir(filePath))

	return &FileURL{
		URL: url,
	}, nil
}

// Delete removes a file from disk
func (s *FileService) Delete(ctx context.Context, filePath string) error {
	// Construct full path
	fullPath := filepath.Join(s.cfg.UploadDir, filePath)

	// Check if file exists
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		return fmt.Errorf("file not found: %s", filePath)
	}

	// Delete file
	if err := os.Remove(fullPath); err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}

// detectMimeType detects the MIME type of the file
func (s *FileService) detectMimeType(data []byte, filename string) string {
	// First, try to detect from file extension
	mimeType := mime.TypeByExtension(filepath.Ext(filename))
	if mimeType != "" {
		return mimeType
	}

	// If extension detection fails, use http.DetectContentType
	mimeType = http.DetectContentType(data)

	// If it's an octet-stream, try to guess from magic bytes
	if mimeType == "application/octet-stream" {
		mimeType = s.detectFromMagicBytes(data)
	}

	return mimeType
}

// detectFromMagicBytes detects file type from magic bytes
func (s *FileService) detectFromMagicBytes(data []byte) string {
	if len(data) < 12 {
		return "application/octet-stream"
	}

	// JPEG: FF D8 FF
	if len(data) > 2 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		return "image/jpeg"
	}

	// PNG: 89 50 4E 47 0D 0A 1A 0A
	if len(data) > 8 && string(data[0:8]) == "\x89PNG\r\n\x1a\n" {
		return "image/png"
	}

	// GIF: 47 49 46 38
	if len(data) > 3 && string(data[0:3]) == "GIF" && data[3] == '8' {
		return "image/gif"
	}

	// PDF: 25 50 44 46
	if len(data) > 4 && string(data[0:4]) == "%PDF" {
		return "application/pdf"
	}

	return "application/octet-stream"
}

// isAllowedType checks if the MIME type is allowed
func (s *FileService) isAllowedType(mimeType string) bool {
	if len(s.cfg.AllowedTypes) == 0 {
		return true // Allow all if no restrictions
	}

	for _, allowed := range s.cfg.AllowedTypes {
		if strings.EqualFold(mimeType, allowed) {
			return true
		}
	}

	return false
}

// getUploadDir returns the target upload directory for a category
func (s *FileService) getUploadDir(category string) string {
	if category == "" {
		return s.cfg.UploadDir
	}
	return filepath.Join(s.cfg.UploadDir, category)
}

// generateURL generates a full URL for accessing a file
func (s *FileService) generateURL(filename, category string) string {
	// In production, this should use the actual host
	// For now, we'll use a relative path that works with static file serving
	host := "http://localhost:" + s.cfg.AppPort

	if category == "" {
		return fmt.Sprintf("%s/files/%s", host, filename)
	}
	return fmt.Sprintf("%s/files/%s/%s", host, category, filename)
}

// sanitizeFilename sanitizes the filename to prevent path traversal
func sanitizeFilename(filename string) string {
	// Remove directory paths
	filename = filepath.Base(filename)

	// Replace dangerous characters
	replacer := strings.NewReplacer(
		" ", "_",
		"..", "",
		"\\", "",
		"/", "",
		":", "",
		"*", "",
		"?", "",
		"\"", "",
		"<", "",
		">", "",
		"|", "",
	)

	return replacer.Replace(filename)
}

// generateUniqueFilename generates a unique filename using timestamp
func generateUniqueFilename(filename string) string {
	ext := filepath.Ext(filename)
	name := filename[:len(filename)-len(ext)]

	// Using timestamp for uniqueness
	return fmt.Sprintf("%s-%d%s", name, time.Now().UnixNano(), ext)
}
