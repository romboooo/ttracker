package tracker

import (
	"context"
	"errors"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"
)

type memorySessionStore struct {
	sessions []Session
	err      error
}

type memoryActiveStatus struct {
	class string
	start time.Time
	sets  int
}

func (s *memoryActiveStatus) Set(class string, start time.Time) error {
	s.class = class
	s.start = start
	s.sets++
	return nil
}

func (s *memoryActiveStatus) Clear() error {
	s.class = ""
	return nil
}

func (s *memorySessionStore) SaveSession(_ context.Context, session Session) error {
	if s.err != nil {
		return s.err
	}
	s.sessions = append(s.sessions, session)
	return nil
}

func TestTrackEventsDistinguishesSocketFailureAndUnexpectedClose(t *testing.T) {
	readErr := errors.New("socket read failed")
	tests := []struct {
		name     string
		terminal eventMessage
		wantErr  string
	}{
		{name: "unexpected close", terminal: eventMessage{closed: true}, wantErr: "closed unexpectedly"},
		{name: "read failure", terminal: eventMessage{closed: true, err: readErr}, wantErr: "read Hyprland event socket"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store := &memorySessionStore{}
			events := make(chan eventMessage, 1)
			events <- test.terminal
			start := time.Date(2026, time.November, 14, 10, 0, 0, 0, time.UTC)
			err := runEventsForTest(context.Background(), events, nil, store, []time.Time{start})
			if err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("error = %v, want it to contain %q", err, test.wantErr)
			}
			if len(store.sessions) != 0 {
				t.Fatalf("saved %d unfinished sessions after socket failure", len(store.sessions))
			}
		})
	}
}

func TestTrackEventsSavesCurrentSessionOnShutdown(t *testing.T) {
	start := time.Date(2026, time.November, 14, 10, 0, 0, 0, time.UTC)
	store := &memorySessionStore{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := runEventsForTest(ctx, make(chan eventMessage), nil, store, []time.Time{start, start.Add(time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	if len(store.sessions) != 1 {
		t.Fatalf("saved %d sessions, want 1", len(store.sessions))
	}
	got := store.sessions[0]
	if got.Class != "kitty" || !got.StartTime.Equal(start) || !got.EndTime.Equal(start.Add(time.Minute)) {
		t.Fatalf("saved session = %#v", got)
	}
}

func TestTrackEventsPausesAndResumesWithoutCountingPausedTime(t *testing.T) {
	start := time.Date(2026, time.November, 14, 10, 0, 0, 0, time.UTC)
	store := &memorySessionStore{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	signals := make(chan os.Signal, 2)
	signals <- syscall.SIGUSR1
	signals <- syscall.SIGUSR2

	nowValues := []time.Time{
		start,
		start.Add(time.Minute),
		start.Add(10 * time.Minute),
		start.Add(11 * time.Minute),
	}
	nowIndex := 0
	now := func() time.Time {
		value := nowValues[nowIndex]
		nowIndex++
		return value
	}
	readActiveClass := func() (string, error) {
		cancel()
		return "firefox", nil
	}

	status := &memoryActiveStatus{}
	err := trackEvents(ctx, make(chan eventMessage), signals, store, status, "kitty", readActiveClass, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(store.sessions) != 2 {
		t.Fatalf("saved %d sessions, want 2", len(store.sessions))
	}
	if got := store.sessions[0]; got.Class != "kitty" || got.EndTime.Sub(got.StartTime) != time.Minute {
		t.Errorf("session before pause = %#v", got)
	}
	if got := store.sessions[1]; got.Class != "firefox" || got.StartTime != start.Add(10*time.Minute) || got.EndTime.Sub(got.StartTime) != time.Minute {
		t.Errorf("session after resume = %#v", got)
	}
	if status.class != "" || status.sets != 2 {
		t.Errorf("active status after shutdown = %#v, want cleared after initial and resume writes", status)
	}
}

func runEventsForTest(
	ctx context.Context,
	events <-chan eventMessage,
	idleSignals <-chan os.Signal,
	store sessionSaver,
	times []time.Time,
) error {
	index := 0
	now := func() time.Time {
		value := times[index]
		index++
		return value
	}
	err := trackEvents(ctx, events, idleSignals, store, &memoryActiveStatus{}, "kitty", func() (string, error) {
		return "kitty", nil
	}, now)
	return err
}
