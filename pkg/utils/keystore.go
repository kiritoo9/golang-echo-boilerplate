package utils

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
	"sync"
	"time"
)

const (
	minSecretLength = 32
)

// KeyStore manages JWT secrets with rotation support
type KeyStore struct {
	mu               sync.RWMutex
	currentKey       string
	previousKeys     []string
	keyRotationTime  time.Time
	rotationInterval time.Duration
}

// NewKeyStore creates a new key store
func NewKeyStore(initialKey string, rotationInterval time.Duration) *KeyStore {
	return &KeyStore{
		currentKey:       initialKey,
		previousKeys:     make([]string, 0),
		keyRotationTime:  time.Now(),
		rotationInterval: rotationInterval,
	}
}

// GetCurrentKey returns the current signing key
func (k *KeyStore) GetCurrentKey() string {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.currentKey
}

// GetAllKeys returns all keys (current + previous)
func (k *KeyStore) GetAllKeys() []string {
	k.mu.RLock()
	defer k.mu.RUnlock()

	keys := make([]string, 0, len(k.previousKeys)+1)
	keys = append(keys, k.currentKey)
	keys = append(keys, k.previousKeys...)

	return keys
}

// RotateKey generates a new key and moves the current one to previous keys
func (k *KeyStore) RotateKey() error {
	k.mu.Lock()
	defer k.mu.Unlock()

	// Generate new key
	newKey, err := GenerateSecureSecret(minSecretLength)
	if err != nil {
		return err
	}

	// Move current key to previous keys
	k.previousKeys = append([]string{k.currentKey}, k.previousKeys...)

	// Keep only last 3 previous keys
	if len(k.previousKeys) > 3 {
		k.previousKeys = k.previousKeys[:3]
	}

	// Set new key
	k.currentKey = newKey
	k.keyRotationTime = time.Now()

	return nil
}

// ValidateToken validates a JWT token against all keys
func (k *KeyStore) ValidateToken(tokenString string) (*Claims, error) {
	// Try current key first
	if claims, err := ValidateToken(tokenString, k.currentKey); err == nil {
		return claims, nil
	}

	// Try previous keys for graceful rotation
	k.mu.RLock()
	defer k.mu.RUnlock()

	for _, key := range k.previousKeys {
		if claims, err := ValidateToken(tokenString, key); err == nil {
			return claims, nil
		}
	}

	return nil, errors.New("invalid token")
}

// ShouldRotateKey checks if it's time to rotate the key
func (k *KeyStore) ShouldRotateKey() bool {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return time.Since(k.keyRotationTime) >= k.rotationInterval
}

// ValidateSecret validates that a secret meets minimum requirements
func ValidateSecret(secret string) error {
	if len(secret) < minSecretLength {
		return errors.New("JWT secret must be at least 32 characters")
	}

	// Check for common weak secrets
	weakSecrets := []string{
		"secret", "password", "your-secret-key",
		"change-in-production", "default", "admin",
		"123456", "qwerty", "letmein",
	}

	lowerSecret := strings.ToLower(secret)
	for _, weak := range weakSecrets {
		if strings.Contains(lowerSecret, weak) {
			return errors.New("JWT secret is too weak or common")
		}
	}

	return nil
}

// GenerateSecureSecret generates a cryptographically secure random secret
func GenerateSecureSecret(length int) (string, error) {
	if length < 16 {
		length = 32
	}

	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	return base64.URLEncoding.EncodeToString(bytes), nil
}
