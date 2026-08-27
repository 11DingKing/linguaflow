package service

import (
	"context"

	"github.com/11DingKing/linguaflow/internal/domain"
)

// Actor is the authenticated identity attached to a request by the HTTP
// middleware. It flows through the service layer via context.
type Actor struct {
	UserID    int64
	Role      domain.Role
	SessionID int64
	RequestID string
}

type actorKey struct{}

// WithActor attaches an authenticated actor to the context.
func WithActor(ctx context.Context, a Actor) context.Context {
	return context.WithValue(ctx, actorKey{}, a)
}

// ActorFrom extracts the authenticated actor from the context. The zero value
// is returned when no actor is attached.
func ActorFrom(ctx context.Context) (Actor, bool) {
	a, ok := ctx.Value(actorKey{}).(Actor)
	return a, ok
}

// RequireActor returns the attached actor or ErrUnauthenticated when absent.
func RequireActor(ctx context.Context) (Actor, error) {
	a, ok := ActorFrom(ctx)
	if !ok || a.UserID == 0 {
		return Actor{}, domain.ErrUnauthenticated
	}
	return a, nil
}
