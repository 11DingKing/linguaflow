package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// HashToken returns the SHA-256 hex digest of a raw bearer token. Sessions
// store only this digest so that a leaked database does not reveal usable
// tokens.
func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// ConstantTimeTokenEqual compares two token digests in constant time to avoid
// timing side channels. It returns an error rather than a bool so callers can
// propagate a uniform "invalid credentials" result.
func ConstantTimeTokenEqual(a, b string) error {
	if len(a) != len(b) {
		return fmt.Errorf("token digest mismatch")
	}
	var diff byte
	for i := range a {
		diff |= a[i] ^ b[i]
	}
	if diff != 0 {
		return fmt.Errorf("token digest mismatch")
	}
	return nil
}

// ParseBearer extracts the token from an Authorization header value. It accepts
// the "Bearer" scheme case-insensitively and rejects malformed headers.
func ParseBearer(header string) (string, error) {
	if header == "" {
		return "", fmt.Errorf("missing authorization header")
	}
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", fmt.Errorf("invalid authorization scheme")
	}
	if parts[1] == "" {
		return "", fmt.Errorf("empty bearer token")
	}
	return parts[1], nil
}
