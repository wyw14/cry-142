package syncer_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-142/internal/model"
	"github.com/wyw14/cry-142/internal/syncer"
)

func TestSignalStabilityBreaksOnFrameGap(t *testing.T) {
	eventID := model.NewEventID()
	sourceID := model.NewSourceID()
	window, err := syncer.NewWindow(eventID, 3)
	if err != nil {
		t.Fatal(err)
	}
	base := time.Unix(100, 0).UTC()
	frames := []model.Frame{
		{Source: sourceID, SourceGeneration: 4, Sequence: 1, Timecode: 100, CapturedAt: base, VideoLocked: true, AudioLocked: true},
		{Source: sourceID, SourceGeneration: 4, Sequence: 102, Timecode: 201, CapturedAt: base.Add(time.Second), VideoLocked: true, AudioLocked: true},
		{Source: sourceID, SourceGeneration: 4, Sequence: 103, Timecode: 202, CapturedAt: base.Add(2 * time.Second), VideoLocked: true, AudioLocked: true},
	}
	var status syncer.Status
	for _, frame := range frames {
		status = window.Observe(frame)
	}
	if status.Stable {
		t.Fatalf("gap was counted as stable evidence: %+v", status)
	}
	if status.StableFrames != 2 {
		t.Fatalf("stable frames = %d", status.StableFrames)
	}
}
