// Package auth implements password hashing and revocable session tokens. It
// keeps cryptographic details isolated from the service and HTTP layers.
package auth

import (
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// ErrPasswordMismatch is returned when a supplied password does not match the
// stored hash.
var ErrPasswordMismatch = errors.New("password mismatch")

// MinPasswordLength is the minimum accepted password length.
const MinPasswordLength = 8

// HashPassword derives a bcrypt hash from a plaintext password. The cost is
// fixed so hashing behavior is deterministic across environments.
func HashPassword(password string) (string, error) {
	if len(password) < MinPasswordLength {
		return "", fmt.Errorf("password must be at least %d characters", MinPasswordLength)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

// VerifyPassword compares a plaintext password against a bcrypt hash. It maps
// the bcrypt mismatch sentinel to ErrPasswordMismatch and rejects empty hashes
// (which would otherwise be treated as a match by bcrypt).
func VerifyPassword(hash, password string) error {
	if hash == "" {
		return ErrPasswordMismatch
	}
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return ErrPasswordMismatch
	}
	if err != nil {
		return fmt.Errorf("verify password: %w", err)
	}
	return nil
}
