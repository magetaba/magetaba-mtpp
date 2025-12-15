package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// GenerateSecret generates a random secret of the specified length in bytes
func GenerateSecret(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate random secret: %w", err)
	}
	return hex.EncodeToString(bytes), nil
}

// GenerateFakeTLSSecret generates a FakeTLS-compatible secret with "dd" prefix
func GenerateFakeTLSSecret(length int) (string, error) {
	secret, err := GenerateSecret(length)
	if err != nil {
		return "", err
	}
	return "dd" + secret, nil
}

// ValidateSecret validates that a secret is a valid hex string of expected length
func ValidateSecret(secret string, expectedLength int) bool {
	// Remove FakeTLS prefix if present
	if len(secret) > 2 && secret[:2] == "dd" {
		secret = secret[2:]
	}

	// Check if it's valid hex
	_, err := hex.DecodeString(secret)
	if err != nil {
		return false
	}

	// Check length (hex string is 2x the byte length)
	return len(secret) == expectedLength*2
}

