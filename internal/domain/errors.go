package domain

import (
	"errors"
	"fmt"
)

// errInvalid wraps ErrInvalidInput with a message for domain-level validation.
func errInvalid(msg string) error {
	return fmt.Errorf("%w: %s", ErrInvalidInput, msg)
}

// Domain-level sentinel errors. Services wrap these with additional context
// using %w so that callers can match them with errors.Is / errors.As.
var (
	// ErrNotFound indicates a referenced entity does not exist.
	ErrNotFound = errors.New("entity not found")
	// ErrConflict indicates a uniqueness or optimistic-lock conflict.
	ErrConflict = errors.New("resource conflict")
	// ErrVersionConflict indicates an optimistic-lock version mismatch.
	ErrVersionConflict = errors.New("version conflict: entity was modified concurrently")
	// ErrInvalidState indicates an illegal state-machine transition.
	ErrInvalidState = errors.New("invalid state transition")
	// ErrUnauthenticated indicates a missing or invalid session.
	ErrUnauthenticated = errors.New("unauthenticated")
	// ErrPermission indicates the actor's role lacks the required capability.
	ErrPermission = errors.New("insufficient permission")
	// ErrInvalidInput indicates malformed or out-of-range input.
	ErrInvalidInput = errors.New("invalid input")
	// ErrInvalidRole indicates an unrecognized role value.
	ErrInvalidRole = errors.New("invalid role")
	// ErrCapacityExceeded indicates a capacity/quota invariant would be violated.
	ErrCapacityExceeded = errors.New("capacity exceeded")
	// ErrAlreadyProcessed indicates an idempotent operation was already completed.
	ErrAlreadyProcessed = errors.New("already processed")
	// ErrExpired indicates a session or time-window resource has expired.
	ErrExpired = errors.New("expired")
	// ErrRevoked indicates a session was explicitly revoked.
	ErrRevoked = errors.New("session revoked")
	// ErrNotReady indicates a dependency required by the operation is not ready.
	ErrNotReady = errors.New("dependency not ready")
	// ErrDeadlinePassed indicates a deadline/expiry invariant was violated.
	ErrDeadlinePassed = errors.New("deadline has passed")
	// ErrInternal marks unexpected failures that should not be retried by the caller.
	ErrInternal = errors.New("internal error")
)
