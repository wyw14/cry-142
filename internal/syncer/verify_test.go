package syncer_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-142/internal/model"
	"github.com/wyw14/cry-142/internal/syncer"
)

func TestTimecodeRolloverBreaksSyncWindow(t *testing.T) {
	window, err := syncer.NewWindow(model.NewEventID(), 4)
	if err != nil {
		t.Fatal(err)
	}
	sourceID := model.NewSourceID()
	base := time.Unix(100, 0).UTC()
	timecodes := []int64{2_591_998, 2_591_999, 0, 1}
	var status syncer.Status
	for index, timecode := range timecodes {
		status = window.Observe(model.Frame{Source: sourceID, SourceGeneration: 3, Sequence: int64(index + 1), Timecode: timecode, CapturedAt: base.Add(time.Duration(index) * time.Millisecond), VideoLocked: true, AudioLocked: true})
	}
	if status.Stable {
		t.Fatalf("rollover frames were joined into one stable window: %+v", status)
	}
	if status.StableFrames != 2 {
		t.Fatalf("post-rollover stable frames = %d", status.StableFrames)
	}
}
