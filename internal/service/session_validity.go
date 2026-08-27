package service

import (
	"time"

	"github.com/11DingKing/linguaflow/internal/domain"
)

// checkSessionValidity rejects revoked or expired sessions with the sentinel
// appropriate for each failure.
func checkSessionValidity(session *domain.Session, now time.Time) error {
	if session.Revoked() {
		return domain.ErrRevoked
	}
	if session.Expired(now) {
		return domain.ErrUnauthenticated
	}
	return nil
}
