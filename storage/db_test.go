package storage

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/romboooo/ttracker/model"
)

func TestConnectUsesXDGDataHomeAndPersistsSessions(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)

	started := time.Date(2026, time.November, 14, 10, 0, 0, 0, time.FixedZone("UTC+3", 3*60*60))
	session := model.Session{
		Class:     "kitty",
		StartTime: started,
		EndTime:   started.Add(time.Minute),
	}

	store, err := Connect()
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveSession(context.Background(), session); err != nil {
		t.Fatalf("save session: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}

	dbPath := filepath.Join(dataHome, "ttracker", "ttracker.db")
	if _, err := os.Stat(dbPath); err != nil {
		t.Fatalf("database not created at XDG_DATA_HOME: %v", err)
	}

	store, err = Connect()
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	sessions, err := store.SessionsBetween(
		context.Background(),
		session.StartTime.Add(-time.Second),
		session.EndTime.Add(time.Second),
	)
	if err != nil {
		t.Fatalf("read sessions after reconnect: %v", err)
	}
	if len(sessions) != 1 {
		t.Fatalf("got %d sessions, want 1", len(sessions))
	}
	if sessions[0].Class != session.Class || !sessions[0].StartTime.Equal(session.StartTime) || !sessions[0].EndTime.Equal(session.EndTime) {
		t.Fatalf("reloaded session = %#v, want %#v", sessions[0], session)
	}
}

func TestSaveSessionRejectsNonPositiveDuration(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	store, err := Connect()
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	start := time.Now()
	for name, end := range map[string]time.Time{
		"zero duration":     start,
		"negative duration": start.Add(-time.Second),
	} {
		t.Run(name, func(t *testing.T) {
			err := store.SaveSession(context.Background(), model.Session{
				Class:     "kitty",
				StartTime: start,
				EndTime:   end,
			})
			if err == nil {
				t.Fatal("SaveSession succeeded, want validation error")
			}
		})
	}
}
