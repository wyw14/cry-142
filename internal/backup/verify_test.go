package backup_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/wyw14/cry-142/internal/model"
	"github.com/wyw14/cry-142/internal/service"
)

func TestFailoverRetiresPrimaryMediaBeforeBackupConnects(t *testing.T) {
	now := func() time.Time { return time.Unix(100, 0).UTC() }
	runtime, err := service.NewRuntime(t.TempDir(), now)
	if err != nil {
		t.Fatal(err)
	}
	event, err := model.NewLiveEvent("studio", now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := runtime.Backup.Failover(event, "1080p50"); err != nil {
		t.Fatal(err)
	}
	path, ok := runtime.AudioState.Path(event.ID)
	if !ok {
		t.Fatal("audio path missing")
	}
	want := []string{"primary-open", "retire-primary-video", "mute-primary-audio", "connect-backup-media"}
	if !reflect.DeepEqual(path.Sequence, want) {
		t.Fatalf("switch sequence = %v", path.Sequence)
	}
	if path.PrimaryAudioLive || path.PrimaryVideoLive || !path.BackupAudioLive || !path.BackupVideoLive {
		t.Fatalf("media state = %+v", path)
	}
}
