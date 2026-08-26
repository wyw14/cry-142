package backup

import (
	"testing"
	"time"

	"github.com/wyw14/cry-142/internal/audio"
	"github.com/wyw14/cry-142/internal/encoder"
	"github.com/wyw14/cry-142/internal/model"
	"github.com/wyw14/cry-142/internal/playout"
)

func fixedClock() func() time.Time {
	moment := time.Unix(1000, 0).UTC()
	return func() time.Time { return moment }
}

func newEvent(t *testing.T) model.LiveEvent {
	t.Helper()
	event, err := model.NewLiveEvent("Evening News", time.Unix(1000, 0).UTC())
	if err != nil {
		t.Fatal(err)
	}
	return event
}

// TestFailoverRetiresPrimaryBeforeConnectingBackup guards against the
// double-audio overlay: the legacy primary audio/video path must be retired
// before the full backup source is energized, so the two never carry live
// audio at the same time.
func TestFailoverRetiresPrimaryBeforeConnectingBackup(t *testing.T) {
	clock := fixedClock()
	audioState := audio.NewState()
	audioSwitch := audio.NewSwitch(audioState, clock)
	encoders := encoder.NewCoordinator(encoder.NewState("encoder-primary-1", "encoder-backup-1"), clock)
	playoutIntegration := playout.NewIntegration(playout.NewState())
	coordinator := NewCoordinator(NewState(), audioSwitch, encoders, playoutIntegration, clock)

	event := newEvent(t)
	if _, err := coordinator.Failover(event, "1080p50-backup"); err != nil {
		t.Fatalf("failover failed: %v", err)
	}

	path, ok := audioState.Path(event.ID)
	if !ok {
		t.Fatalf("audio path for event %s does not exist", event.ID)
	}
	if path.PrimaryAudioLive {
		t.Fatalf("primary audio must be muted after failover")
	}
	if path.PrimaryVideoLive {
		t.Fatalf("primary video must be retired after failover")
	}
	if !path.BackupAudioLive || !path.BackupVideoLive {
		t.Fatalf("backup media must be connected after failover")
	}

	// The recorded sequence is the authoritative ordering of path changes.
	// The primary retirement steps must precede the backup connection step;
	// otherwise the legacy audio keeps playing while the backup source is
	// already on air, producing a double-audio overlay on program output.
	primarySteps := map[string]bool{
		"retire-primary-video": false,
		"mute-primary-audio":   false,
	}
	backupSeen := false
	for _, step := range path.Sequence {
		if step == "connect-backup-media" {
			backupSeen = true
		}
		if seen, ok := primarySteps[step]; ok {
			primarySteps[step] = true
			if backupSeen {
				t.Fatalf("step %q occurred after backup media was connected; primary path must retire first", step)
			}
			_ = seen
		}
	}
	for step, seen := range primarySteps {
		if !seen {
			t.Fatalf("primary retirement step %q was not recorded", step)
		}
	}
	if !backupSeen {
		t.Fatalf("backup media connection step was not recorded")
	}
}

// TestFailoverNeverOverlapsPrimaryAndBackupAudio reconstructs the path state
// step-by-step and asserts that at no intermediate point do primary audio and
// backup audio carry live signal simultaneously.
func TestFailoverNeverOverlapsPrimaryAndBackupAudio(t *testing.T) {
	clock := fixedClock()
	audioState := audio.NewState()
	audioSwitch := audio.NewSwitch(audioState, clock)
	encoders := encoder.NewCoordinator(encoder.NewState("encoder-primary-1", "encoder-backup-1"), clock)
	playoutIntegration := playout.NewIntegration(playout.NewState())
	coordinator := NewCoordinator(NewState(), audioSwitch, encoders, playoutIntegration, clock)

	event := newEvent(t)
	if _, err := coordinator.Failover(event, "1080p50-backup"); err != nil {
		t.Fatalf("failover failed: %v", err)
	}

	path, _ := audioState.Path(event.ID)
	primaryAudioLive := true
	for _, step := range path.Sequence {
		switch step {
		case "primary-open":
			primaryAudioLive = true
		case "mute-primary-audio":
			primaryAudioLive = false
		case "connect-backup-media":
			if primaryAudioLive {
				t.Fatalf("backup audio connected while primary audio still live (step %q); double-audio overlay", step)
			}
		}
	}
}
