package source

import (
	"testing"
	"time"

	"github.com/wyw14/cry-142/internal/model"
)

func fixedClock() time.Time { return time.Unix(1700_000_000, 0).UTC() }

// TestAcceptLockRejectsStaleCommand reproduces the backup-switchover retry
// regression: the first switch times out, a retry begins a new generation
// with a fresh command, but the new source is still a black field. A lock
// confirmation carried over from the first (timed-out) switch must NOT be
// accepted, otherwise the still-black source reports locked and the
// confirmation record is misattributed to the old switchover.
func TestAcceptLockRejectsStaleCommand(t *testing.T) {
	state := NewState()
	clock := fixedClock
	source := model.NewSourceID()

	// First switch (later assumed to have timed out).
	first := state.BeginSwitch(source, clock())
	if first.CurrentCommand == "" {
		t.Fatal("first switch did not issue a command")
	}

	// Retry: a new generation supersedes the first switch and resets the locks.
	second := state.BeginSwitch(source, clock())
	if second.CurrentCommand == first.CurrentCommand {
		t.Fatal("retry must issue a distinct command")
	}
	if second.Generation != first.Generation+1 {
		t.Fatalf("generation = %d, want %d", second.Generation, first.Generation)
	}

	// The new source is still a black field: no current-generation lock has
	// arrived. A late confirmation from the FIRST switch must be refused.
	if accepted := state.AcceptLock(source, first.CurrentCommand, true, true, clock()); accepted {
		t.Fatal("stale command confirmation must not be accepted")
	}
	status, _ := state.Status(source)
	if status.VideoLocked || status.AudioLocked {
		t.Fatalf("still-black source reported locked after stale confirmation: %+v", status)
	}
	if status.CurrentCommand != second.CurrentCommand {
		t.Fatalf("current command = %v, want %v", status.CurrentCommand, second.CurrentCommand)
	}

	// Only the current switch's own audio/video confirmation may raise the lock.
	if accepted := state.AcceptLock(source, second.CurrentCommand, true, true, clock()); !accepted {
		t.Fatal("current command confirmation must be accepted")
	}
	status, _ = state.Status(source)
	if !status.VideoLocked || !status.AudioLocked {
		t.Fatalf("current source did not retain its lock: %+v", status)
	}
}

// TestAcceptLockRejectsEmptyCommand ensures an empty command never confirms a
// lock, mirroring the generation guard on frame observation.
func TestAcceptLockRejectsEmptyCommand(t *testing.T) {
	state := NewState()
	clock := fixedClock
	source := model.NewSourceID()
	state.BeginSwitch(source, clock())

	if accepted := state.AcceptLock(source, "", true, true, clock()); accepted {
		t.Fatal("empty command confirmation must not be accepted")
	}
	status, _ := state.Status(source)
	if status.VideoLocked || status.AudioLocked {
		t.Fatalf("empty command raised the lock: %+v", status)
	}
}
