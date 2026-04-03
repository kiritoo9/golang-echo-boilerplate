package filestorage

import (
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"wekomerz-backend/internal/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewFileService(t *testing.T) {
	cfg := &config.Config{
		UploadDir:    "./test-uploads",
		MaxFileSize:  1024 * 1024, // 1MB
		AllowedTypes: []string{"image/jpeg", "image/png", "application/pdf"},
	}

	service := NewFileService(cfg)

	assert.NotNil(t, service)
	assert.Equal(t, cfg, service.cfg)
}

func TestFileService_Upload_Success(t *testing.T) {
	cfg := &config.Config{
		UploadDir:    "./test-uploads",
		MaxFileSize:  1024 * 1024, // 1MB
		AllowedTypes: []string{"image/jpeg", "image/png", "application/pdf"},
	}
	service := NewFileService(cfg)

	ctx := context.Background()

	// Create a simple base64 encoded image (1x1 red pixel PNG)
	pngData := "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="

	req := UploadRequest{
		Filename:   "test-image.png",
		Base64Data: pngData,
		Category:   "images",
	}

	result, err := service.Upload(ctx, req)

	// Cleanup
	defer func() {
		if result != nil {
			os.RemoveAll(cfg.UploadDir)
		}
	}()

	require.NoError(t, err)
	require.NotNil(t, result)

	assert.NotEmpty(t, result.Filename)
	assert.Contains(t, result.FilePath, "images")
	assert.Contains(t, result.URL, "http://localhost:")
	assert.Greater(t, result.Size, int64(0))
	assert.Equal(t, "image/png", result.MimeType)

	// Verify file exists
	fullPath := filepath.Join(cfg.UploadDir, result.FilePath)
	_, err = os.Stat(fullPath)
	assert.NoError(t, err)
}

func TestFileService_Upload_InvalidBase64(t *testing.T) {
	cfg := &config.Config{
		UploadDir:    "./test-uploads",
		MaxFileSize:  1024 * 1024,
		AllowedTypes: []string{"image/jpeg"},
	}
	service := NewFileService(cfg)

	ctx := context.Background()

	req := UploadRequest{
		Filename:   "test.jpg",
		Base64Data: "not-valid-base64!!!",
	}

	result, err := service.Upload(ctx, req)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "invalid base64")
}

func TestFileService_Upload_FileTooLarge(t *testing.T) {
	cfg := &config.Config{
		UploadDir:    "./test-uploads",
		MaxFileSize:  10, // Very small limit
		AllowedTypes: []string{"image/jpeg"},
	}
	service := NewFileService(cfg)

	ctx := context.Background()

	// Create a base64 string larger than 10 bytes
	largeData := base64.StdEncoding.EncodeToString([]byte("This is a large file content that exceeds the limit"))

	req := UploadRequest{
		Filename:   "test.jpg",
		Base64Data: largeData,
	}

	result, err := service.Upload(ctx, req)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "exceeds maximum allowed size")
}

func TestFileService_Upload_InvalidFileType(t *testing.T) {
	cfg := &config.Config{
		UploadDir:    "./test-uploads",
		MaxFileSize:  1024 * 1024,
		AllowedTypes: []string{"image/jpeg"}, // Only JPEG allowed
	}
	service := NewFileService(cfg)

	ctx := context.Background()

	// PNG data
	pngData := "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="

	req := UploadRequest{
		Filename:   "test.png",
		Base64Data: pngData,
	}

	result, err := service.Upload(ctx, req)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "not allowed")
}

func TestFileService_Upload_NoCategory(t *testing.T) {
	cfg := &config.Config{
		UploadDir:    "./test-uploads",
		MaxFileSize:  1024 * 1024,
		AllowedTypes: []string{"image/jpeg", "image/png"},
	}
	service := NewFileService(cfg)

	ctx := context.Background()

	pngData := "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="

	req := UploadRequest{
		Filename:   "test.png",
		Base64Data: pngData,
		// Category is empty
	}

	result, err := service.Upload(ctx, req)

	// Cleanup
	defer func() {
		if result != nil {
			os.RemoveAll(cfg.UploadDir)
		}
	}()

	require.NoError(t, err)
	require.NotNil(t, result)

	// File should be directly in upload dir, not in a subdirectory
	assert.NotContains(t, result.FilePath, "/")
}

func TestFileService_Get_Success(t *testing.T) {
	cfg := &config.Config{
		UploadDir:    "./test-uploads",
		MaxFileSize:  1024 * 1024,
		AllowedTypes: []string{"image/png"},
	}
	service := NewFileService(cfg)

	ctx := context.Background()

	// First, upload a file
	pngData := "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="
	uploadReq := UploadRequest{
		Filename:   "test.png",
		Base64Data: pngData,
		Category:   "images",
	}

	uploadResult, err := service.Upload(ctx, uploadReq)
	require.NoError(t, err)

	// Cleanup
	defer os.RemoveAll(cfg.UploadDir)

	// Now get the file URL
	fileURL, err := service.Get(ctx, uploadResult.FilePath)

	require.NoError(t, err)
	require.NotNil(t, fileURL)

	assert.NotEmpty(t, fileURL.URL)
	assert.Contains(t, fileURL.URL, "http://localhost:")
	assert.Contains(t, fileURL.URL, "files/images")
}

func TestFileService_Get_NotFound(t *testing.T) {
	cfg := &config.Config{
		UploadDir: "./test-uploads",
	}
	service := NewFileService(cfg)

	ctx := context.Background()

	fileURL, err := service.Get(ctx, "nonexistent/file.jpg")

	assert.Error(t, err)
	assert.Nil(t, fileURL)
	assert.Contains(t, err.Error(), "file not found")
}

func TestFileService_Delete_Success(t *testing.T) {
	cfg := &config.Config{
		UploadDir:    "./test-uploads",
		MaxFileSize:  1024 * 1024,
		AllowedTypes: []string{"image/png"},
	}
	service := NewFileService(cfg)

	ctx := context.Background()

	// First, upload a file
	pngData := "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="
	uploadReq := UploadRequest{
		Filename:   "test.png",
		Base64Data: pngData,
		Category:   "images",
	}

	uploadResult, err := service.Upload(ctx, uploadReq)
	require.NoError(t, err)

	// Verify file exists before delete
	fullPath := filepath.Join(cfg.UploadDir, uploadResult.FilePath)
	_, err = os.Stat(fullPath)
	assert.NoError(t, err)

	// Delete the file
	err = service.Delete(ctx, uploadResult.FilePath)
	assert.NoError(t, err)

	// Verify file is deleted
	_, err = os.Stat(fullPath)
	assert.True(t, os.IsNotExist(err))
}

func TestFileService_Delete_NotFound(t *testing.T) {
	cfg := &config.Config{
		UploadDir: "./test-uploads",
	}
	service := NewFileService(cfg)

	ctx := context.Background()

	err := service.Delete(ctx, "nonexistent/file.jpg")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "file not found")
}

func TestSanitizeFilename(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Normal filename",
			input:    "test-image.jpg",
			expected: "test-image.jpg",
		},
		{
			name:     "With spaces",
			input:    "test image.jpg",
			expected: "test_image.jpg",
		},
		{
			name:     "With dots",
			input:    "test..image.jpg",
			expected: "testimage.jpg",
		},
		{
			name:     "With path traversal",
			input:    "../../../etc/passwd",
			expected: "passwd",
		},
		{
			name:     "With special characters",
			input:    "test:image*name?.jpg",
			expected: "testimagename.jpg",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sanitizeFilename(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGenerateUniqueFilename(t *testing.T) {
	filename := "test-image.jpg"

	result := generateUniqueFilename(filename)

	// Should have the original name
	assert.Contains(t, result, "test-image")
	// Should have the extension
	assert.Contains(t, result, ".jpg")
	// Should have a timestamp (numeric part)
	assert.Regexp(t, `test-image-\d+\.jpg`, result)
}

func TestDetectMimeType(t *testing.T) {
	cfg := &config.Config{
		UploadDir: "./test-uploads",
	}
	service := NewFileService(cfg)

	tests := []struct {
		name     string
		data     []byte
		filename string
		expected string
	}{
		{
			name:     "JPEG from magic bytes",
			data:     []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 0x4A, 0x46, 0x49, 0x46, 0x00, 0x01},
			filename: "test.jpg",
			expected: "image/jpeg",
		},
		{
			name:     "PNG from magic bytes",
			data:     []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A},
			filename: "test.png",
			expected: "image/png",
		},
		{
			name:     "PDF from magic bytes",
			data:     []byte{0x25, 0x50, 0x44, 0x46},
			filename: "test.pdf",
			expected: "application/pdf",
		},
		{
			name:     "From extension",
			data:     []byte{0x00, 0x01, 0x02},
			filename: "test.jpg",
			expected: "image/jpeg",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.detectMimeType(tt.data, tt.filename)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsAllowedType(t *testing.T) {
	cfg := &config.Config{
		AllowedTypes: []string{"image/jpeg", "image/png"},
	}
	service := NewFileService(cfg)

	tests := []struct {
		name     string
		mimeType string
		expected bool
	}{
		{
			name:     "Allowed type JPEG",
			mimeType: "image/jpeg",
			expected: true,
		},
		{
			name:     "Allowed type PNG",
			mimeType: "image/png",
			expected: true,
		},
		{
			name:     "Not allowed type",
			mimeType: "application/pdf",
			expected: false,
		},
		{
			name:     "Case insensitive",
			mimeType: "IMAGE/JPEG",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.isAllowedType(tt.mimeType)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsAllowedType_NoRestrictions(t *testing.T) {
	cfg := &config.Config{
		AllowedTypes: []string{}, // Empty means no restrictions
	}
	service := NewFileService(cfg)

	// Should allow all types when no restrictions
	assert.True(t, service.isAllowedType("image/jpeg"))
	assert.True(t, service.isAllowedType("application/pdf"))
	assert.True(t, service.isAllowedType("text/plain"))
}
