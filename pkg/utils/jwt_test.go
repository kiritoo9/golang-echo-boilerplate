package utils

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testSecret = "test-secret-key-for-testing-purposes-32chars"
)

func TestGenerateAccessToken(t *testing.T) {
	userID := "123e4567-e89b-12d3-a456-426614174000"
	email := "test@example.com"
	role := "admin"
	expiry := 15 * time.Minute

	token, err := GenerateAccessToken(userID, email, role, testSecret, expiry)

	require.NoError(t, err)
	assert.NotEmpty(t, token)

	// Verify token can be parsed
	claims, err := ValidateAccessToken(token, testSecret)
	require.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, email, claims.Email)
	assert.Equal(t, role, claims.Role)
	assert.Equal(t, AccessToken, claims.TokenType)
}

func TestGenerateRefreshToken(t *testing.T) {
	userID := "123e4567-e89b-12d3-a456-426614174000"
	email := "test@example.com"
	role := "user"
	expiry := 7 * 24 * time.Hour

	token, err := GenerateRefreshToken(userID, email, role, testSecret, expiry)

	require.NoError(t, err)
	assert.NotEmpty(t, token)

	// Verify token can be parsed
	claims, err := ValidateRefreshToken(token, testSecret)
	require.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, email, claims.Email)
	assert.Equal(t, role, claims.Role)
	assert.Equal(t, RefreshToken, claims.TokenType)
}

func TestValidateToken_Success(t *testing.T) {
	userID := "123e4567-e89b-12d3-a456-426614174000"
	email := "test@example.com"
	role := "admin"

	token, err := GenerateToken(userID, email, role, testSecret, 24*time.Hour, AccessToken)
	require.NoError(t, err)

	claims, err := ValidateToken(token, testSecret)

	require.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, email, claims.Email)
	assert.Equal(t, role, claims.Role)
	assert.Equal(t, AccessToken, claims.TokenType)
}

func TestValidateToken_InvalidToken(t *testing.T) {
	invalidToken := "invalid.token.here"

	claims, err := ValidateToken(invalidToken, testSecret)

	assert.Error(t, err)
	assert.Nil(t, claims)
}

func TestValidateToken_WrongSecret(t *testing.T) {
	userID := "123e4567-e89b-12d3-a456-426614174000"
	email := "test@example.com"
	role := "admin"

	token, err := GenerateToken(userID, email, role, testSecret, 24*time.Hour, AccessToken)
	require.NoError(t, err)

	// Try to validate with wrong secret
	claims, err := ValidateToken(token, "wrong-secret")

	assert.Error(t, err)
	assert.Nil(t, claims)
}

func TestValidateToken_Malformed(t *testing.T) {
	malformedTokens := []string{
		"",
		"justastring",
		"header.payload",
		"header.payload.invalidsignature",
	}

	for _, token := range malformedTokens {
		claims, err := ValidateToken(token, testSecret)
		assert.Error(t, err, "Token should be invalid: %s", token)
		assert.Nil(t, claims)
	}
}

func TestValidateAccessToken_Success(t *testing.T) {
	userID := "123e4567-e89b-12d3-a456-426614174000"
	email := "test@example.com"
	role := "admin"

	token, err := GenerateAccessToken(userID, email, role, testSecret, 15*time.Minute)
	require.NoError(t, err)

	claims, err := ValidateAccessToken(token, testSecret)

	require.NoError(t, err)
	assert.Equal(t, AccessToken, claims.TokenType)
}

func TestValidateAccessToken_WithRefreshToken(t *testing.T) {
	userID := "123e4567-e89b-12d3-a456-426614174000"
	email := "test@example.com"
	role := "admin"

	// Generate refresh token
	token, err := GenerateRefreshToken(userID, email, role, testSecret, 7*24*time.Hour)
	require.NoError(t, err)

	// Try to validate as access token
	claims, err := ValidateAccessToken(token, testSecret)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "expected access token")
	assert.Nil(t, claims)
}

func TestValidateRefreshToken_Success(t *testing.T) {
	userID := "123e4567-e89b-12d3-a456-426614174000"
	email := "test@example.com"
	role := "admin"

	token, err := GenerateRefreshToken(userID, email, role, testSecret, 7*24*time.Hour)
	require.NoError(t, err)

	claims, err := ValidateRefreshToken(token, testSecret)

	require.NoError(t, err)
	assert.Equal(t, RefreshToken, claims.TokenType)
}

func TestValidateRefreshToken_WithAccessToken(t *testing.T) {
	userID := "123e4567-e89b-12d3-a456-426614174000"
	email := "test@example.com"
	role := "admin"

	// Generate access token
	token, err := GenerateAccessToken(userID, email, role, testSecret, 15*time.Minute)
	require.NoError(t, err)

	// Try to validate as refresh token
	claims, err := ValidateRefreshToken(token, testSecret)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "expected refresh token")
	assert.Nil(t, claims)
}

func TestValidateToken_Expired(t *testing.T) {
	userID := "123e4567-e89b-12d3-a456-426614174000"
	email := "test@example.com"
	role := "admin"

	// Generate token with past expiry
	expiryTime := -1 * time.Hour
	token, err := GenerateToken(userID, email, role, testSecret, expiryTime, AccessToken)
	require.NoError(t, err)

	claims, err := ValidateToken(token, testSecret)

	assert.Error(t, err)
	assert.Nil(t, claims)
}

func TestValidateToken_WrongSigningMethod(t *testing.T) {
	userID := "123e4567-e89b-12d3-a456-426614174000"
	email := "test@example.com"
	role := "admin"

	// Create token with different signing method
	claims := &Claims{
		UserID:    userID,
		Email:     email,
		Role:      role,
		TokenType: AccessToken,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	// Sign with wrong method (none instead of HS256)
	token := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
	tokenString, err := token.SignedString(jwt.UnsafeAllowNoneSignatureType)
	require.NoError(t, err)

	// Try to validate
	parsedClaims, err := ValidateToken(tokenString, testSecret)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unexpected signing method")
	assert.Nil(t, parsedClaims)
}

func TestRefreshTokens_Success(t *testing.T) {
	userID := "123e4567-e89b-12d3-a456-426614174000"
	email := "test@example.com"
	role := "admin"

	// Generate initial refresh token
	refreshToken, err := GenerateRefreshToken(userID, email, role, testSecret, 7*24*time.Hour)
	require.NoError(t, err)

	// Refresh tokens
	newAccessToken, newRefreshToken, err := RefreshTokens(refreshToken, testSecret, 15*time.Minute, 7*24*time.Hour)

	require.NoError(t, err)
	assert.NotEmpty(t, newAccessToken)
	assert.NotEmpty(t, newRefreshToken)

	// Verify new access token
	accessClaims, err := ValidateAccessToken(newAccessToken, testSecret)
	require.NoError(t, err)
	assert.Equal(t, userID, accessClaims.UserID)
	assert.Equal(t, email, accessClaims.Email)
	assert.Equal(t, role, accessClaims.Role)

	// Verify new refresh token
	refreshClaims, err := ValidateRefreshToken(newRefreshToken, testSecret)
	require.NoError(t, err)
	assert.Equal(t, userID, refreshClaims.UserID)
	assert.Equal(t, email, refreshClaims.Email)
	assert.Equal(t, role, refreshClaims.Role)
}

func TestRefreshTokens_InvalidToken(t *testing.T) {
	invalidToken := "invalid.token.here"

	newAccessToken, newRefreshToken, err := RefreshTokens(invalidToken, testSecret, 15*time.Minute, 7*24*time.Hour)

	assert.Error(t, err)
	assert.Empty(t, newAccessToken)
	assert.Empty(t, newRefreshToken)
}

func TestRefreshTokens_ExpiredToken(t *testing.T) {
	userID := "123e4567-e89b-12d3-a456-426614174000"
	email := "test@example.com"
	role := "admin"

	// Generate expired refresh token
	expiryTime := -1 * time.Hour
	refreshToken, err := GenerateRefreshToken(userID, email, role, testSecret, expiryTime)
	require.NoError(t, err)

	// Try to refresh
	newAccessToken, newRefreshToken, err := RefreshTokens(refreshToken, testSecret, 15*time.Minute, 7*24*time.Hour)

	assert.Error(t, err)
	assert.Empty(t, newAccessToken)
	assert.Empty(t, newRefreshToken)
}

func TestRefreshTokens_WrongTokenType(t *testing.T) {
	userID := "123e4567-e89b-12d3-a456-426614174000"
	email := "test@example.com"
	role := "admin"

	// Generate access token instead of refresh
	accessToken, err := GenerateAccessToken(userID, email, role, testSecret, 15*time.Minute)
	require.NoError(t, err)

	// Try to refresh with access token
	newAccessToken, newRefreshToken, err := RefreshTokens(accessToken, testSecret, 15*time.Minute, 7*24*time.Hour)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "expected refresh token")
	assert.Empty(t, newAccessToken)
	assert.Empty(t, newRefreshToken)
}

func TestClaims_StandardFields(t *testing.T) {
	userID := "123e4567-e89b-12d3-a456-426614174000"
	email := "test@example.com"
	role := "admin"

	token, err := GenerateToken(userID, email, role, testSecret, 24*time.Hour, AccessToken)
	require.NoError(t, err)

	claims, err := ValidateToken(token, testSecret)
	require.NoError(t, err)

	// Verify standard JWT fields
	assert.NotNil(t, claims.ExpiresAt)
	assert.NotNil(t, claims.IssuedAt)
	assert.NotNil(t, claims.NotBefore)
	assert.True(t, claims.ExpiresAt.After(time.Now()))
}
