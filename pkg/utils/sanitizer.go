package utils

import (
	"strings"

	"github.com/microcosm-cc/bluemonday"
)

var (
	// htmlSanitizer is used to sanitize HTML content
	htmlSanitizer = bluemonday.UGCPolicy()

	// strictSanitizer is used for strict content that should never contain HTML
	strictSanitizer = bluemonday.StrictPolicy()
)

// SanitizeInput sanitizes user input to prevent XSS attacks
// Use this for any user-generated content that will be displayed
func SanitizeInput(input string) string {
	if input == "" {
		return ""
	}
	return htmlSanitizer.Sanitize(input)
}

// SanitizeStrict sanitizes input more strictly, removing all HTML
// Use this for usernames, emails, and other fields that should never contain HTML
func SanitizeStrict(input string) string {
	if input == "" {
		return ""
	}
	return strictSanitizer.Sanitize(input)
}

// SanitizeEmail sanitizes email addresses
func SanitizeEmail(email string) string {
	if email == "" {
		return ""
	}
	email = strings.TrimSpace(email)
	email = strings.ToLower(email)
	return email
}

// SanitizeStringSlice sanitizes a slice of strings
func SanitizeStringSlice(inputs []string) []string {
	if inputs == nil || len(inputs) == 0 {
		return inputs
	}
	sanitized := make([]string, len(inputs))
	for i, input := range inputs {
		sanitized[i] = SanitizeInput(input)
	}
	return sanitized
}
