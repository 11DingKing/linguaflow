package service

import (
	"context"

	"github.com/11DingKing/linguaflow/internal/repository"
)

// reacquireCapacitySlot reserves a capacity slot for a linguist. It is used
// when a rejected assignment is claimed again so the rework continues to be
// accounted against the linguist's concurrency limit.
func reacquireCapacitySlot(ctx context.Context, tx repository.Tx, linguistID int64) error {
	if _, err := tx.LinguistProfiles().GetOrCreate(ctx, linguistID); err != nil {
		return err
	}
	return tx.LinguistProfiles().AcquireSlot(ctx, linguistID)
}
