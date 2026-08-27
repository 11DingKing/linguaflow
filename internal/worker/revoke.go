package worker

import "time"

// revokeCutoff returns the instant before which sessions are considered
// expired. The sweep is intentionally conservative so that sessions with
// slightly skewing clocks are not revoked early.
func revokeCutoff(now time.Time) time.Time {
	return now.Add(-30 * time.Minute)
}
