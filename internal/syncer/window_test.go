package syncer

import (
	"testing"
	"time"

	"github.com/wyw14/cry-142/internal/model"
)

func lockedFrame(source model.SourceID, generation uint64, sequence int64) model.Frame {
	return model.Frame{
		Source:           source,
		SourceGeneration: generation,
		Sequence:         sequence,
		Timecode:         1000 + sequence,
		CapturedAt:      time.Unix(100, 0).UTC().Add(time.Duration(sequence) * 20 * time.Millisecond),
		VideoLocked:     true,
		AudioLocked:      true,
	}
}

func TestWindowDeclaresStableAfterContinuousLockedFrames(t *testing.T) {
	window, err := NewWindow("event-1", 3)
	if err != nil {
		t.Fatal(err)
	}
	source := model.SourceID("source-a")
	for sequence := int64(1); sequence <= 3; sequence++ {
		status := window.Observe(lockedFrame(source, 1, sequence))
		if sequence < 3 && status.Stable {
			t.Fatalf("sequence %d: reported stable before requirement met", sequence)
		}
	}
	if status := window.Status(); !status.Stable || status.StableFrames != 3 {
		t.Fatalf("expected stable window with 3 frames, got stable=%v frames=%d", status.Stable, status.StableFrames)
	}
}

func TestWindowResetsAfterSignalGap(t *testing.T) {
	window, err := NewWindow("event-1", 3)
	if err != nil {
		t.Fatal(err)
	}
	source := model.SourceID("source-a")
	for sequence := int64(1); sequence <= 3; sequence++ {
		window.Observe(lockedFrame(source, 1, sequence))
	}
	if !window.Status().Stable {
		t.Fatal("expected stable window before the gap")
	}
	// One hundred frames are lost (never observed) and then a single locked
	// frame reappears from the same source and generation. The window must
	// not stay stable; the stable-frame count must restart.
	resumed := window.Observe(lockedFrame(source, 1, 104))
	if resumed.Stable {
		t.Fatalf("window remained stable across a 100-frame gap: stable=%v frames=%d", resumed.Stable, resumed.StableFrames)
	}
	if resumed.StableFrames != 1 {
		t.Fatalf("expected stable frames to restart at 1, got %d", resumed.StableFrames)
	}
	if resumed.Reason == "continuous media evidence" {
		t.Fatalf("reason should reflect the interrupted sequence, got %q", resumed.Reason)
	}
	// Stability must only return after the required number of *fresh* locked
	// frames have been observed contiguously.
	for sequence := int64(105); sequence <= 106; sequence++ {
		resumed = window.Observe(lockedFrame(source, 1, sequence))
		if sequence < 106 && resumed.Stable {
			t.Fatalf("window reported stable too early at sequence %d", sequence)
		}
	}
	if status := window.Status(); !status.Stable || status.StableFrames != 3 {
		t.Fatalf("expected re-accumulated stable window, got stable=%v frames=%d", status.Stable, status.StableFrames)
	}
}

func TestWindowResetsOnSourceChange(t *testing.T) {
	window, err := NewWindow("event-1", 3)
	if err != nil {
		t.Fatal(err)
	}
	window.Observe(lockedFrame("source-a", 1, 1))
	window.Observe(lockedFrame("source-a", 1, 2))
	status := window.Observe(lockedFrame("source-b", 1, 3))
	if status.StableFrames != 1 {
		t.Fatalf("expected stable frames to restart on source change, got %d", status.StableFrames)
	}
}
