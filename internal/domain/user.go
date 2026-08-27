package domain

import (
	"strings"
	"time"
)

// User is an authenticated account. PasswordHash is never serialized to API
// responses; the HTTP layer strips it before marshalling.
type User struct {
	ID           int64
	Email        string
	PasswordHash string
	DisplayName  string
	Role         Role
	Status       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Version      int64
}

// UserStatusActive is the only status that permits authentication.
const UserStatusActive = "active"

// UserStatusSuspended blocks login without deleting the account.
const UserStatusSuspended = "suspended"

// Active reports whether the user may authenticate.
func (u User) Active() bool { return u.Status == UserStatusActive }

// EmailNormalize lowercases and trims an email address for storage and lookup.
func EmailNormalize(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

// ValidEmail performs a minimal structural check on an email address. It is not
// a full RFC 5322 validator; it rejects obviously malformed values at the
// domain boundary.
func ValidEmail(email string) bool {
	email = EmailNormalize(email)
	at := strings.LastIndex(email, "@")
	if at <= 0 || at == len(email)-1 {
		return false
	}
	local := email[:at]
	host := email[at+1:]
	if strings.ContainsAny(local, " \t\r\n") {
		return false
	}
	dot := strings.LastIndex(host, ".")
	return len(host) > 1 && dot > 0 && dot < len(host)-1
}
