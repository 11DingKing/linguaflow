package sqlite

import (
	"strings"

	"github.com/11DingKing/linguaflow/internal/domain"
)

// classifyConstraintError maps a raw SQLite error message to a domain sentinel
// for known constraint violations, or nil when the message is not recognized.
func classifyConstraintError(msg string) error {
	switch {
	case strings.Contains(msg, "UNIQUE constraint failed"),
		strings.Contains(msg, "constraint failed: UNIQUE"):
		return domain.ErrConflict
	case strings.Contains(msg, "database is locked"),
		strings.Contains(msg, "SQLITE_BUSY"):
		return domain.ErrConflict
	default:
		return nil
	}
}
