package caption_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-142/internal/model"
	"github.com/wyw14/cry-142/internal/service"
)

func TestReadinessPreservesCaptionEncoderError(t *testing.T) {
	now := func() time.Time { return time.Unix(100, 0).UTC() }
	runtime, err := service.NewRuntime(t.TempDir(), now)
	if err != nil {
		t.Fatal(err)
	}
	event, err := model.NewLiveEvent("debate", now())
	if err != nil {
		t.Fatal(err)
	}
	runtime.CaptionFlow.ReportError(event.ID, event.Revision, "encoder error")
	if err := runtime.Sync.Open(event.ID, 2); err != nil {
		t.Fatal(err)
	}
	sourceID := model.NewSourceID()
	for sequence := int64(1); sequence <= 2; sequence++ {
		frame := model.Frame{Source: sourceID, SourceGeneration: 2, Sequence: sequence, Timecode: 100 + sequence, CapturedAt: now().Add(time.Duration(sequence) * time.Millisecond), VideoLocked: true, AudioLocked: true}
		if _, err := runtime.Sync.Observe(event.ID, frame); err != nil {
			t.Fatal(err)
		}
	}
	if !runtime.Sync.Ready(event.ID) {
		t.Fatal("video lock did not become ready")
	}
	if err := runtime.CaptionFlow.Ready(event.ID, event.Revision); err == nil {
		t.Fatal("video success hid caption encoder error")
	}
}
