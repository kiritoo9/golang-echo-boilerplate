package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// TokenType represents the type of JWT token
type TokenType string

const (
	AccessToken  TokenType = "access"
	RefreshToken TokenType = "refresh"
)

// Claims represents JWT claims
type Claims struct {
	UserID    string    `json:"user_id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	TokenType TokenType `json:"token_type"`
	jwt.RegisteredClaims
}

// GenerateAccessToken generates an access token for authentication
func GenerateAccessToken(userID, email, role, secret string, expiry time.Duration) (string, error) {
	return GenerateToken(userID, email, role, secret, expiry, AccessToken)
}

// GenerateRefreshToken generates a refresh token for token renewal
func GenerateRefreshToken(userID, email, role, secret string, expiry time.Duration) (string, error) {
	return GenerateToken(userID, email, role, secret, expiry, RefreshToken)
}

// GenerateToken generates a JWT token with specified type
func GenerateToken(userID, email, role, secret string, expiry time.Duration, tokenType TokenType) (string, error) {
	claims := &Claims{
		UserID:    userID,
		Email:     email,
		Role:      role,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ValidateToken validates a JWT token and returns claims
func ValidateToken(tokenString, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Verify signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

// ValidateAccessToken validates an access token
func ValidateAccessToken(tokenString, secret string) (*Claims, error) {
	claims, err := ValidateToken(tokenString, secret)
	if err != nil {
		return nil, err
	}

	if claims.TokenType != AccessToken {
		return nil, errors.New("invalid token type: expected access token")
	}

	return claims, nil
}

// ValidateRefreshToken validates a refresh token
func ValidateRefreshToken(tokenString, secret string) (*Claims, error) {
	claims, err := ValidateToken(tokenString, secret)
	if err != nil {
		return nil, err
	}

	if claims.TokenType != RefreshToken {
		return nil, errors.New("invalid token type: expected refresh token")
	}

	return claims, nil
}

// RefreshTokens generates new access and refresh tokens from a valid refresh token
func RefreshTokens(refreshTokenString, secret string, accessExpiry, refreshExpiry time.Duration) (accessToken, newRefreshToken string, err error) {
	// Validate refresh token
	claims, err := ValidateRefreshToken(refreshTokenString, secret)
	if err != nil {
		return "", "", err
	}

	// Generate new tokens
	newAccessToken, err := GenerateAccessToken(claims.UserID, claims.Email, claims.Role, secret, accessExpiry)
	if err != nil {
		return "", "", err
	}

	newRefreshToken, err = GenerateRefreshToken(claims.UserID, claims.Email, claims.Role, secret, refreshExpiry)
	if err != nil {
		return "", "", err
	}

	return newAccessToken, newRefreshToken, nil
}
