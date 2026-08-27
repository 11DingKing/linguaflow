package service

import (
	"fmt"

	"github.com/11DingKing/linguaflow/internal/domain"
)

// validateConcurrencyLimit checks that a requested concurrency limit is
// positive and does not drop below the linguist's current active load.
func validateConcurrencyLimit(activeLoad, max int) error {
	if max <= 0 {
		return fmt.Errorf("concurrency limit must be positive, got %d: %v", max, domain.ErrInvalidInput)
	}
	if activeLoad > max {
		return fmt.Errorf("active load %d exceeds requested limit %d: %v", activeLoad, max, domain.ErrCapacityExceeded)
	}
	return nil
}
