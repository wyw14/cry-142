package syncer_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-142/internal/model"
	"github.com/wyw14/cry-142/internal/syncer"
)

func TestSourceGenerationSeparatesTimecodeRollbackFrames(t *testing.T) {
	window, err := syncer.NewWindow(model.NewEventID(), 3)
	if err != nil {
		t.Fatal(err)
	}
	sourceID := model.NewSourceID()
	base := time.Unix(100, 0).UTC()
	frames := []model.Frame{
		{Source: sourceID, SourceGeneration: 7, Sequence: 1, Timecode: 500, CapturedAt: base, VideoLocked: true, AudioLocked: true},
		{Source: sourceID, SourceGeneration: 8, Sequence: 2, Timecode: 501, CapturedAt: base.Add(time.Millisecond), VideoLocked: true, AudioLocked: true},
		{Source: sourceID, SourceGeneration: 8, Sequence: 3, Timecode: 502, CapturedAt: base.Add(2 * time.Millisecond), VideoLocked: true, AudioLocked: true},
	}
	var status syncer.Status
	for _, frame := range frames {
		status = window.Observe(frame)
	}
	if status.Stable {
		t.Fatalf("retired source frames were joined to the current generation: %+v", status)
	}
	if status.SourceGeneration != 8 || status.StableFrames != 2 {
		t.Fatalf("generation status = %+v", status)
	}
}
