package auth

import (
	"crypto/sha256"
	"encoding/hex"
)

// HashRefreshToken hashes a refresh token for storage using SHA256
func HashRefreshToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
