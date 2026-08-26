package encoder

import (
	"testing"
	"time"

	"github.com/wyw14/cry-142/internal/model"
)

func fixedClock() time.Time { return time.Unix(1700000000, 0).UTC() }

// A backup acquisition must not seize an encoder that is already leased by
// another event. Both channels failing over onto the single shared backup
// encoder is the exact contention this guard prevents: only the first event
// may drive the encoder; the second must be refused so it stays in a
// controlled, degraded state.
func TestAcquireBackupRefusesAlreadyLeasedEncoder(t *testing.T) {
	state := NewState("encoder-backup-1")
	news := model.NewEventID()
	sports := model.NewEventID()

	first, err := state.Acquire(news, "backup", "1080p50-backup", fixedClock())
	if err != nil {
		t.Fatalf("first backup acquire failed: %v", err)
	}
	if first.Owner != news {
		t.Fatalf("first lease owner = %s, want %s", first.Owner, news)
	}

	if _, err := state.Acquire(sports, "backup", "720p50-backup", fixedClock()); err == nil {
		t.Fatalf("second backup acquire must refuse an already-leased encoder")
	}

	// The news event must still be the sole owner of the shared encoder; its
	// profile must not have been overwritten by the sports event's profile.
	owner := state.Owner("encoder-backup-1")
	if owner != news {
		t.Fatalf("encoder owner = %s, want %s (overwritten by competing failover)", owner, news)
	}
	resources := state.List()
	for _, r := range resources {
		if r.ID == "encoder-backup-1" && r.Profile != "1080p50-backup" {
			t.Fatalf("encoder profile = %s, want 1080p50-backup (contended profile overwritten)", r.Profile)
		}
	}
}

// Primary acquisitions must still be blocked from taking a leased encoder so
// that an on-air event's encoder cannot be silently repossessed by a second
// program on the same channel.
func TestAcquirePrimaryRefusesAlreadyLeasedEncoder(t *testing.T) {
	state := NewState("encoder-primary-1")
	news := model.NewEventID()
	sports := model.NewEventID()

	if _, err := state.Acquire(news, "primary", "1080p50", fixedClock()); err != nil {
		t.Fatalf("primary acquire failed: %v", err)
	}
	if _, err := state.Acquire(sports, "primary", "1080p50", fixedClock()); err == nil {
		t.Fatalf("second primary acquire must refuse the already-leased encoder")
	}
	if owner := state.Owner("encoder-primary-1"); owner != news {
		t.Fatalf("encoder owner = %s, want %s", owner, news)
	}
}

// With a free encoder available, a fresh acquisition still succeeds so the
// guard does not starve legitimate failover onto idle hardware.
func TestAcquireBackupSucceedsOnIdleEncoder(t *testing.T) {
	state := NewState("encoder-backup-1")
	news := model.NewEventID()

	lease, err := state.Acquire(news, "backup", "1080p50-backup", fixedClock())
	if err != nil {
		t.Fatalf("backup acquire on idle encoder failed: %v", err)
	}
	if !state.Validate(lease) {
		t.Fatalf("acquired lease failed validation")
	}
}
