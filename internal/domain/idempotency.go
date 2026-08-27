package domain

import "time"

// IdempotencyRecord stores the outcome of a previously processed request so that
// a retried request returns the same response instead of re-applying the side
// effect. Keys expire to bound storage growth.
type IdempotencyRecord struct {
	Key          string
	RequestHash  string
	ResponseBody string
	StatusCode   int
	CreatedAt    time.Time
	ExpiresAt    time.Time
}
