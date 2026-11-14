package tracker

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestActiveSessionStatusRoundTripAndClear(t *testing.T) {
	runtimeDir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)

	started := time.Date(2026, time.November, 14, 12, 30, 45, 123000000, time.UTC)
	if err := WriteActiveSession(ActiveSession{Class: "code-oss", StartTime: started}); err != nil {
		t.Fatalf("write active session: %v", err)
	}

	path := filepath.Join(runtimeDir, "ttracker", "active.json")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat active status: %v", err)
	}
	if got := info.Mode().Perm(); got != 0600 {
		t.Errorf("active status permissions = %04o, want 0600", got)
	}

	got, err := ReadActiveSession()
	if err != nil {
		t.Fatalf("read active session: %v", err)
	}
	if got == nil || got.Class != "code-oss" || !got.StartTime.Equal(started) {
		t.Fatalf("read active session = %#v, want class and start time from write", got)
	}

	if err := ClearActiveSession(); err != nil {
		t.Fatalf("clear active session: %v", err)
	}
	got, err = ReadActiveSession()
	if err != nil {
		t.Fatalf("read cleared active session: %v", err)
	}
	if got != nil {
		t.Fatalf("read after clear = %#v, want nil", got)
	}
}
