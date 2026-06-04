package images

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"math/big"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	_ "image/gif"
	_ "image/jpeg"
)

const (
	maxImageSize = 1 * 1024 * 1024 // 1MB
)

// ProcessBase64Image processes a base64 encoded image, validates it, converts to PNG, and saves it
func ProcessBase64Image(base64Data, tenantCode, imageType string) (string, error) {
	if base64Data == "" {
		return "", nil
	}

	// Decode base64
	imageBytes, err := base64.StdEncoding.DecodeString(base64Data)
	if err != nil {
		return "", fmt.Errorf("invalid base64 data: %w", err)
	}

	// Check file size
	if len(imageBytes) > maxImageSize {
		return "", errors.New("image size exceeds maximum limit of 1MB")
	}

	// Detect image format
	img, format, err := image.Decode(bytes.NewReader(imageBytes))
	if err != nil {
		return "", fmt.Errorf("failed to decode image: %w", err)
	}

	// Validate it's an image
	if format != "jpeg" && format != "png" && format != "webp" && format != "gif" {
		return "", errors.New("invalid image format, only JPEG, PNG, WebP, and GIF are supported")
	}

	// Generate random filename
	randomStr, err := generateRandomString(10)
	if err != nil {
		return "", fmt.Errorf("failed to generate random string: %w", err)
	}

	filename := fmt.Sprintf("%s-%s.png", randomStr, imageType)
	relativePath := filepath.Join("cdn", tenantCode, filename)
	fullPath := relativePath

	// Create directory if it doesn't exist
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	// Create file
	file, err := os.Create(fullPath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	// Encode as PNG
	if err := png.Encode(file, img); err != nil {
		return "", fmt.Errorf("failed to encode image as PNG: %w", err)
	}

	return relativePath, nil
}

// ProcessBase64ImageFromDataURI processes a data URI (e.g., "data:image/png;base64,...")
func ProcessBase64ImageFromDataURI(dataURI, tenantCode, imageType string) (string, error) {
	if dataURI == "" {
		return "", nil
	}

	// Parse data URI
	parts := strings.SplitN(dataURI, ",", 2)
	if len(parts) != 2 {
		return "", errors.New("invalid data URI format")
	}

	// Extract base64 data
	base64Data := parts[1]
	return ProcessBase64Image(base64Data, tenantCode, imageType)
}

// ValidateImageFromDataURI validates an image from data URI without saving it
func ValidateImageFromDataURI(dataURI string) error {
	if dataURI == "" {
		return nil
	}

	// Parse data URI
	parts := strings.SplitN(dataURI, ",", 2)
	if len(parts) != 2 {
		return errors.New("invalid data URI format")
	}

	// Extract base64 data
	base64Data := parts[1]

	// Decode base64
	imageBytes, err := base64.StdEncoding.DecodeString(base64Data)
	if err != nil {
		return fmt.Errorf("invalid base64 data: %w", err)
	}

	// Check file size
	if len(imageBytes) > maxImageSize {
		return errors.New("image size exceeds maximum limit of 1MB")
	}

	// Validate it's an image
	_, format, err := image.Decode(bytes.NewReader(imageBytes))
	if err != nil {
		return fmt.Errorf("failed to decode image: %w", err)
	}

	// Validate format
	if format != "jpeg" && format != "png" && format != "webp" && format != "gif" {
		return errors.New("invalid image format, only JPEG, PNG, WebP, and GIF are supported")
	}

	return nil
}

// GenerateRandomString generates a random alphanumeric string
func generateRandomString(length int) (string, error) {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}
		b[i] = charset[n.Int64()]
	}
	return string(b), nil
}

// ProcessMultipartFile processes a multipart file upload
func ProcessMultipartFile(fileHeader *multipart.FileHeader, tenantCode, imageType string) (string, error) {
	file, err := fileHeader.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Check file size
	if fileHeader.Size > maxImageSize {
		return "", errors.New("image size exceeds maximum limit of 1MB")
	}

	// Read file content
	imageBytes, err := io.ReadAll(file)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	// Decode image
	img, format, err := image.Decode(bytes.NewReader(imageBytes))
	if err != nil {
		return "", fmt.Errorf("failed to decode image: %w", err)
	}

	// Validate format
	if format != "jpeg" && format != "png" && format != "webp" && format != "gif" {
		return "", errors.New("invalid image format, only JPEG, PNG, WebP, and GIF are supported")
	}

	// Generate random filename
	randomStr, err := generateRandomString(10)
	if err != nil {
		return "", fmt.Errorf("failed to generate random string: %w", err)
	}

	filename := fmt.Sprintf("%s-%s.png", randomStr, imageType)
	relativePath := filepath.Join("cdn", tenantCode, filename)
	fullPath := relativePath

	// Create directory if it doesn't exist
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	// Create file
	outFile, err := os.Create(fullPath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer outFile.Close()

	// Encode as PNG
	if err := png.Encode(outFile, img); err != nil {
		return "", fmt.Errorf("failed to encode image as PNG: %w", err)
	}

	return relativePath, nil
}
