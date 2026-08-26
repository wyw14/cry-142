package backup

import (
	"testing"
	"time"

	"github.com/wyw14/cry-142/internal/audio"
	"github.com/wyw14/cry-142/internal/encoder"
	"github.com/wyw14/cry-142/internal/model"
	"github.com/wyw14/cry-142/internal/playout"
)

func testClock() time.Time { return time.Unix(1700000000, 0).UTC() }

func newTestCoordinator() *Coordinator {
	clock := testClock
	encoders := encoder.NewState("encoder-backup-1")
	encoderFlow := encoder.NewCoordinator(encoders, clock)
	audioState := audio.NewState()
	audioSwitch := audio.NewSwitch(audioState, clock)
	playoutFlow := playout.NewIntegration(playout.NewState())
	return NewCoordinator(NewState(), audioSwitch, encoderFlow, playoutFlow, clock)
}

func liveEvent(id model.EventID) model.LiveEvent {
	return model.LiveEvent{ID: id, Phase: model.PhaseOnAir}
}

// When news and sports fail over simultaneously onto the single shared backup
// encoder, only one event may drive the encoder; the other must be refused so
// it stays in a controlled, degraded state rather than overwriting the winner's
// owner record and profile.
func TestFailoverSharedEncoderKeepsSingleOwner(t *testing.T) {
	coordinator := newTestCoordinator()
	news := liveEvent(model.NewEventID())
	sports := liveEvent(model.NewEventID())

	first, err := coordinator.Failover(news, "1080p50-backup")
	if err != nil {
		t.Fatalf("first failover failed: %v", err)
	}
	if first.Status != "active" {
		t.Fatalf("first failover status = %s, want active", first.Status)
	}
	if first.Lease.Owner != news.ID {
		t.Fatalf("first lease owner = %s, want %s", first.Lease.Owner, news.ID)
	}

	second, err := coordinator.Failover(sports, "720p50-backup")
	if err == nil {
		t.Fatalf("second failover must be refused when the backup encoder is taken")
	}
	if second.Status == "active" {
		t.Fatalf("second failover must not reach active state")
	}

	// The news event must remain the sole driver of the shared encoder; the
	// sports event must not have overwritten its lease or profile.
	status, ok := coordinator.Status(news.ID)
	if !ok || status.Lease.Owner != news.ID {
		t.Fatalf("news lease owner = %s, want %s (overwritten by competing failover)", status.Lease.Owner, news.ID)
	}
	if status.Lease.Purpose != "backup" {
		t.Fatalf("news lease purpose = %s, want backup", status.Lease.Purpose)
	}
}
