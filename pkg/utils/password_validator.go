package utils

import (
	"errors"
	"regexp"
)

var (
	// Password validation patterns
	hasUpper   = regexp.MustCompile(`[A-Z]`)
	hasLower   = regexp.MustCompile(`[a-z]`)
	hasDigit   = regexp.MustCompile(`[0-9]`)
	hasSpecial = regexp.MustCompile(`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]`)
)

const (
	MinPasswordLength = 8
	MaxPasswordLength = 128
)

// ValidatePassword validates password complexity requirements
// Returns nil if password meets all requirements
func ValidatePassword(password string) error {
	if len(password) < MinPasswordLength {
		return errors.New("password must be at least 8 characters")
	}

	if len(password) > MaxPasswordLength {
		return errors.New("password must not exceed 128 characters")
	}

	if !hasUpper.MatchString(password) {
		return errors.New("password must contain at least one uppercase letter")
	}

	if !hasLower.MatchString(password) {
		return errors.New("password must contain at least one lowercase letter")
	}

	if !hasDigit.MatchString(password) {
		return errors.New("password must contain at least one digit")
	}

	if !hasSpecial.MatchString(password) {
		return errors.New("password must contain at least one special character")
	}

	// Check for common weak passwords
	if isCommonPassword(password) {
		return errors.New("password is too common, please choose a stronger one")
	}

	return nil
}

// isCommonPassword checks against a list of common passwords
func isCommonPassword(password string) bool {
	commonPasswords := []string{
		"password", "12345678", "123456789", "qwerty", "abc123",
		"Password1", "admin", "welcome", "monkey", "dragon",
		"letmein", "trustno1", "master", "hello", "football",
		"123123", "12345", "password123", "1q2w3e4r", "qwertyuiop",
	}

	for _, common := range commonPasswords {
		if password == common {
			return true
		}
	}

	return false
}

// GetPasswordStrength returns a strength score from 0 to 4
// 0 = Very Weak, 1 = Weak, 2 = Fair, 3 = Strong, 4 = Very Strong
func GetPasswordStrength(password string) int {
	score := 0

	// Length score
	if len(password) >= 8 {
		score++
	}
	if len(password) >= 12 {
		score++
	}
	if len(password) >= 16 {
		score++
	}

	// Complexity score
	if hasUpper.MatchString(password) {
		score++
	}
	if hasLower.MatchString(password) {
		score++
	}
	if hasDigit.MatchString(password) {
		score++
	}
	if hasSpecial.MatchString(password) {
		score++
	}

	// Cap at 4
	if score > 4 {
		score = 4
	}

	return score
}

// GetPasswordStrengthLabel returns a human-readable strength label
func GetPasswordStrengthLabel(score int) string {
	switch score {
	case 0:
		return "Very Weak"
	case 1:
		return "Weak"
	case 2:
		return "Fair"
	case 3:
		return "Strong"
	case 4:
		return "Very Strong"
	default:
		return "Unknown"
	}
}
