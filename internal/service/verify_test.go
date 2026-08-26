package service_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-142/internal/journal"
	"github.com/wyw14/cry-142/internal/model"
	"github.com/wyw14/cry-142/internal/service"
)

func TestRecoveryLoadsProgramGenerationBeforePlayout(t *testing.T) {
	now := func() time.Time { return time.Unix(100, 0).UTC() }
	runtime, err := service.NewRuntime(t.TempDir(), now)
	if err != nil {
		t.Fatal(err)
	}
	eventID := model.NewEventID()
	revision := model.NewRevisionID()
	sourceID := model.NewSourceID()
	record, err := journal.NewRecord(eventID, "on-air", revision, 9, map[string]any{"segment": "current"}, now())
	if err != nil {
		t.Fatal(err)
	}
	report, err := runtime.RestoreFromRecords([]journal.Record{record}, func(model.EventID) model.SourceID { return sourceID })
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Trace) < 2 || report.Trace[0] != "loaded-program-generation" {
		t.Fatalf("recovery trace = %v", report.Trace)
	}
	output, ok := runtime.Playout.Output(eventID)
	if !ok || output.Revision != revision || output.Fence != 9 {
		t.Fatalf("restored output = %+v", output)
	}
	if output.Segment != "recovered-current-segment" {
		t.Fatalf("restored segment = %s", output.Segment)
	}
}
