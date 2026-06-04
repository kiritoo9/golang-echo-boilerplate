package jwt

import (
	"errors"
	"fmt"
	"time"
	"wecomerz-be/configs"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte(getJwtSecret())

// CustomClaims represents JWT claims structure
type CustomClaims struct {
	UserID    string  `json:"user_id"`
	TenantID  *string `json:"tenant_id"`
	Role      string  `json:"role"`
	Email     string  `json:"email"`
	TokenType string  `json:"token_type"` // "access" or "refresh"
	jwt.RegisteredClaims
}

// GenerateToken generates a JWT token with custom claims
func GenerateToken(userID string, tenantID *string, role string, email string, tokenType string, expiration time.Duration) (string, error) {
	claims := CustomClaims{
		UserID:    userID,
		TenantID:  tenantID,
		Role:      role,
		Email:     email,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "wecomerz-be",
			Subject:   userID,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}

	return tokenString, nil
}

// ValidateToken validates a JWT token and returns the claims
func ValidateToken(tokenString string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return jwtSecret, nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	claims, ok := token.Claims.(*CustomClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}

// GenerateAccessToken generates an access token (24 hours)
func GenerateAccessToken(userID string, tenantID *string, role string, email string) (string, error) {
	return GenerateToken(userID, tenantID, role, email, "access", 24*time.Hour)
}

// GenerateRefreshToken generates a refresh token (14 days)
func GenerateRefreshToken(userID string, tenantID *string, role string, email string) (string, error) {
	return GenerateToken(userID, tenantID, role, email, "refresh", 14*24*time.Hour)
}

func getJwtSecret() string {
	config := configs.LoadConfig()
	return config.JwtKey
}
