package encoder_test

import (
	"sync"
	"testing"
	"time"

	"github.com/wyw14/cry-142/internal/encoder"
	"github.com/wyw14/cry-142/internal/model"
)

func TestConcurrentFailoversKeepBackupEncoderExclusive(t *testing.T) {
	state := encoder.NewState("shared-backup")
	coordinator := encoder.NewCoordinator(state, func() time.Time { return time.Unix(100, 0).UTC() })
	owners := []model.EventID{model.NewEventID(), model.NewEventID()}
	start := make(chan struct{})
	results := make(chan error, len(owners))
	var group sync.WaitGroup
	for _, owner := range owners {
		group.Add(1)
		go func(owner model.EventID) {
			defer group.Done()
			<-start
			_, err := coordinator.ReserveBackup(owner, "1080p50")
			results <- err
		}(owner)
	}
	close(start)
	group.Wait()
	close(results)
	successes := 0
	for err := range results {
		if err == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("successful backup reservations = %d", successes)
	}
}
