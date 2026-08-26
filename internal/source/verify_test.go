package source_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-142/internal/model"
	"github.com/wyw14/cry-142/internal/source"
)

func TestSourceSwitchRetryRequiresCurrentSignalLock(t *testing.T) {
	clock := func() time.Time { return time.Unix(100, 0).UTC() }
	state := source.NewState()
	coordinator := source.NewCoordinator(state, clock)
	id := model.NewSourceID()
	first := coordinator.Switch(id)
	second := coordinator.Switch(id)
	if first.CurrentCommand == second.CurrentCommand {
		t.Fatal("switch commands are not unique")
	}
	if err := coordinator.Confirm(id, first.CurrentCommand, true, true); err == nil {
		t.Fatal("prior switch acknowledgement was accepted")
	}
	if coordinator.Ready(id) {
		t.Fatal("source became ready from a retired command")
	}
}
