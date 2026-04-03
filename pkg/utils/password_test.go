package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHashPassword_Success(t *testing.T) {
	password := "MySecurePassword123!"

	hashedPassword, err := HashPassword(password)

	require.NoError(t, err)
	assert.NotEmpty(t, hashedPassword)
	assert.NotEqual(t, password, hashedPassword)
	assert.NotContains(t, hashedPassword, password) // Password should not be in plain text
}

func TestHashPassword_Consistency(t *testing.T) {
	password := "MySecurePassword123!"

	// Hash the same password twice
	hash1, err1 := HashPassword(password)
	hash2, err2 := HashPassword(password)

	require.NoError(t, err1)
	require.NoError(t, err2)

	// Hashes should be different (due to salt)
	assert.NotEqual(t, hash1, hash2)
}

func TestHashPassword_DifferentPasswords(t *testing.T) {
	password1 := "Password123!"
	password2 := "DifferentPassword456!"

	hash1, err1 := HashPassword(password1)
	hash2, err2 := HashPassword(password2)

	require.NoError(t, err1)
	require.NoError(t, err2)

	assert.NotEqual(t, hash1, hash2)
}

func TestHashPassword_Empty(t *testing.T) {
	password := ""

	hashedPassword, err := HashPassword(password)

	// bcrypt should still hash empty string
	require.NoError(t, err)
	assert.NotEmpty(t, hashedPassword)
}

func TestHashPassword_Long(t *testing.T) {
	// Test with a long password (bcrypt max is 72 bytes)
	longPassword := string(make([]byte, 72)) // 72 character password (bcrypt limit)

	hashedPassword, err := HashPassword(longPassword)

	require.NoError(t, err)
	assert.NotEmpty(t, hashedPassword)
}

func TestCheckPassword_CorrectPassword(t *testing.T) {
	password := "MySecurePassword123!"

	hashedPassword, err := HashPassword(password)
	require.NoError(t, err)

	// Check password
	isValid := CheckPassword(hashedPassword, password)

	assert.True(t, isValid)
}

func TestCheckPassword_WrongPassword(t *testing.T) {
	password := "MySecurePassword123!"
	wrongPassword := "WrongPassword456!"

	hashedPassword, err := HashPassword(password)
	require.NoError(t, err)

	// Check with wrong password
	isValid := CheckPassword(hashedPassword, wrongPassword)

	assert.False(t, isValid)
}

func TestCheckPassword_EmptyPassword(t *testing.T) {
	password := "MySecurePassword123!"

	hashedPassword, err := HashPassword(password)
	require.NoError(t, err)

	// Check with empty password
	isValid := CheckPassword(hashedPassword, "")

	assert.False(t, isValid)
}

func TestCheckPassword_EmptyHash(t *testing.T) {
	password := "MySecurePassword123!"

	// Check against empty hash
	isValid := CheckPassword("", password)

	assert.False(t, isValid)
}

func TestCheckPassword_CaseSensitive(t *testing.T) {
	password := "MySecurePassword123!"
	uppercasePassword := "MYSECUREPASSWORD123!"

	hashedPassword, err := HashPassword(password)
	require.NoError(t, err)

	// Original password should work
	assert.True(t, CheckPassword(hashedPassword, password))

	// Uppercase version should not work
	assert.False(t, CheckPassword(hashedPassword, uppercasePassword))
}

func TestCheckPassword_WithSpaces(t *testing.T) {
	password := " MySecurePassword123! " // With leading/trailing spaces
	passwordWithoutSpaces := "MySecurePassword123!"

	hashedPassword, err := HashPassword(password)
	require.NoError(t, err)

	// Password with spaces should match
	assert.True(t, CheckPassword(hashedPassword, password))

	// Password without spaces should not match
	assert.False(t, CheckPassword(hashedPassword, passwordWithoutSpaces))
}

func TestHashAndCheckPassword_Integration(t *testing.T) {
	testCases := []string{
		"simple",
		"ComplexPassword123!",
		"!@#$%^&*()",
		"Password with spaces",
		"Passw0rd123",
		"verylongpasswordwithmixedcharacters123456789",
	}

	for _, password := range testCases {
		t.Run(password, func(t *testing.T) {
			hashedPassword, err := HashPassword(password)
			require.NoError(t, err)

			// Should verify correctly
			assert.True(t, CheckPassword(hashedPassword, password))

			// Should reject wrong password
			assert.False(t, CheckPassword(hashedPassword, password+"wrong"))
		})
	}
}
