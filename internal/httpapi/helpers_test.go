package httpapi

import "strconv"

// fmtInt renders an int64 as a decimal string for building URL paths in tests.
func fmtInt(n int64) string { return strconv.FormatInt(n, 10) }
