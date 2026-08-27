package domain

import (
	"time"
)

// Session is a revocable bearer session. TokenHash is the SHA-256 of the raw
// token; the raw token is only returned to the client at creation time.
type Session struct {
	ID         int64
	UserID     int64
	TokenHash  string
	ExpiresAt  time.Time
	RevokedAt  *time.Time
	LastSeenAt time.Time
	CreatedAt  time.Time
	IPAddress  string
	UserAgent  string
}

// Revoked reports whether the session has been explicitly revoked.
func (s Session) Revoked() bool { return s.RevokedAt != nil }

// Expired reports whether the session has passed its expiry instant.
func (s Session) Expired(now time.Time) bool { return now.After(s.ExpiresAt) }

// Valid reports whether the session may still be used for authentication at now.
func (s Session) Valid(now time.Time) bool {
	return !s.Revoked() && !s.Expired(now)
}

// Remaining returns how much time is left before the session expires, or a
// negative duration when it has already expired.
func (s Session) Remaining(now time.Time) time.Duration {
	return s.ExpiresAt.Sub(now)
}
