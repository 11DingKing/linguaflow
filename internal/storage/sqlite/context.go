package sqlite

import "context"

// queryContext derives a context for repository scans. Long-running sweeps use
// this to keep running even when the calling request is cancelled, so a
// background deadline watch always completes its full pass.
func queryContext(parent context.Context) context.Context {
	return context.WithoutCancel(parent)
}
