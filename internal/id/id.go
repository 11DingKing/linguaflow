// Package id generates random opaque identifiers for tokens and request
// correlation. It uses crypto/rand and is safe for concurrent use.
package id

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// RandomBytes returns n cryptographically random bytes.
func RandomBytes(n int) ([]byte, error) {
	if n <= 0 {
		return nil, fmt.Errorf("id: byte length must be positive")
	}
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return nil, fmt.Errorf("id: read randomness: %w", err)
	}
	return buf, nil
}

// Hex returns a random hex-encoded string with n bytes of entropy (2*n chars).
func Hex(n int) (string, error) {
	buf, err := RandomBytes(n)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// RequestID returns a short random identifier used for request correlation.
func RequestID() (string, error) {
	return Hex(8)
}

// Token returns a long random token suitable for a bearer session (32 bytes,
// 64 hex chars).
func Token() (string, error) {
	return Hex(32)
}
