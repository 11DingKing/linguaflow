package sqlite

import (
	"strings"

	"github.com/11DingKing/linguaflow/internal/domain"
)

// mapSQLError converts database-level constraint violations into domain
// sentinel errors so the service and HTTP layers can classify them without
// coupling to the SQLite driver. It relies on the stable SQLite error text
// rather than driver-specific error codes for portability.
func mapSQLError(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "UNIQUE constraint failed"),
		strings.Contains(msg, "constraint failed: UNIQUE"):
		return domain.ErrConflict
	case strings.Contains(msg, "FOREIGN KEY constraint failed"):
		return domain.ErrConflict
	case strings.Contains(msg, "database is locked"),
		strings.Contains(msg, "SQLITE_BUSY"):
		return domain.ErrConflict
	default:
		return err
	}
}

// isNoRows reports whether err is a "no rows in result set" sentinel.
func isNoRows(err error) bool {
	return err != nil && strings.Contains(err.Error(), "no rows in result set")
}
