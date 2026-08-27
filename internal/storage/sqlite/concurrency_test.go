package sqlite

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/11DingKing/linguaflow/internal/domain"
)

// TestAcquireSlotPreventsOversell verifies that concurrent capacity acquisition
// cannot oversell a linguist's concurrency limit. The conditional UPDATE is the
// concurrency control; the test uses a barrier so all goroutines race for the
// same slots.
func TestAcquireSlotPreventsOversell(t *testing.T) {
	s := openTestDB(t)
	linguist := seedUser(t, s, "race@example.com", "linguist")
	linguistID := linguist.ID
	const slots = 3

	// Force a small profile so the race is meaningful.
	profile, err := s.LinguistProfiles().GetOrCreate(context.Background(), linguistID)
	if err != nil {
		t.Fatalf("get or create: %v", err)
	}
	profile.MaxConcurrent = slots
	if err := s.LinguistProfiles().Update(context.Background(), profile); err != nil {
		t.Fatalf("update profile: %v", err)
	}

	const workers = 20
	var wg sync.WaitGroup
	start := make(chan struct{})
	var acquired int32
	var mu sync.Mutex
	var errs []error

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			err := s.LinguistProfiles().AcquireSlot(context.Background(), linguistID)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				acquired++
			} else {
				errs = append(errs, err)
			}
		}()
	}
	close(start)
	wg.Wait()

	if acquired != slots {
		t.Fatalf("acquired=%d want exactly %d (oversell!)", acquired, slots)
	}
	for _, err := range errs {
		if !errors.Is(err, domain.ErrCapacityExceeded) {
			t.Fatalf("unexpected acquire error: %v", err)
		}
	}
}
