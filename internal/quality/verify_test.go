package quality_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-142/internal/model"
	"github.com/wyw14/cry-142/internal/quality"
)

func TestOnAirPermitRequiresIndependentAudioEvidence(t *testing.T) {
	now := func() time.Time { return time.Unix(100, 0).UTC() }
	coordinator := quality.NewCoordinator(quality.NewEvidenceSet(), now)
	eventID := model.NewEventID()
	wave := model.AudioEvidence{ProbeID: "probe-a", Kind: "waveform", Value: -18, MeasuredAt: now()}
	loudness := model.AudioEvidence{ProbeID: "probe-a", Kind: "integrated-loudness", Value: -21, MeasuredAt: now(), DerivedFrom: "probe-a"}
	if err := coordinator.Record(eventID, wave); err != nil {
		t.Fatal(err)
	}
	if err := coordinator.Record(eventID, loudness); err != nil {
		t.Fatal(err)
	}
	if count := coordinator.IndependentAudioSources(eventID); count != 1 {
		t.Fatalf("independent source count = %d", count)
	}
	if permit, err := coordinator.Permit(eventID, true, true); err == nil || permit.Ready {
		t.Fatalf("permit accepted dependent evidence: %+v", permit)
	}
}
