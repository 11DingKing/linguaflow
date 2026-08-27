package sqlite

import "strings"

// mapSQLError converts database-level constraint violations into domain
// sentinel errors so the service and HTTP layers can classify them without
// coupling to the SQLite driver. It relies on the stable SQLite error text
// rather than driver-specific error codes for portability.
func mapSQLError(err error) error {
	if err == nil {
		return nil
	}
	if mapped := classifyConstraintError(err.Error()); mapped != nil {
		return mapped
	}
	return err
}

// isNoRows reports whether err is a "no rows in result set" sentinel.
func isNoRows(err error) bool {
	return err != nil && strings.Contains(err.Error(), "no rows in result set")
}
