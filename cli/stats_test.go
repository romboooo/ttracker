package cli

import (
	"testing"
	"time"

	"github.com/romboooo/ttracker/report"
	"github.com/romboooo/ttracker/tracker"
)

func TestAddActiveSessionAddsElapsedTimeAndClipsToPeriod(t *testing.T) {
	periodStart := time.Date(2026, time.November, 14, 0, 0, 0, 0, time.UTC)
	now := periodStart.Add(5 * time.Minute)
	active := &tracker.ActiveSession{
		Class:     "kitty",
		StartTime: periodStart.Add(-10 * time.Minute),
	}
	items := []report.SessionDuration{
		{Class: "kitty", Duration: 2 * time.Minute},
		{Class: "code-oss", Duration: 4 * time.Minute},
	}

	got := addActiveSession(items, active, periodStart, now)
	if len(got) != 2 || got[0].Class != "kitty" || got[0].Duration != 7*time.Minute {
		t.Fatalf("stats with active session = %#v, want kitty 7m then code-oss 4m", got)
	}

	jsonItems := toStatsJSONItems(got, active, periodStart, now)
	var activeItem *statsJSONItem
	for i := range jsonItems {
		if jsonItems[i].Class == "kitty" {
			activeItem = &jsonItems[i]
			break
		}
	}
	if activeItem == nil {
		t.Fatal("active class missing from JSON stats")
	}
	if activeItem.ActiveSinceUnixMS != active.StartTime.UnixMilli() {
		t.Errorf("active start = %d, want %d", activeItem.ActiveSinceUnixMS, active.StartTime.UnixMilli())
	}
	if activeItem.ActivePeriodSinceUnixMS != periodStart.UnixMilli() {
		t.Errorf("period active start = %d, want %d", activeItem.ActivePeriodSinceUnixMS, periodStart.UnixMilli())
	}
	if activeItem.SnapshotUnixMS != now.UnixMilli() {
		t.Errorf("snapshot time = %d, want %d", activeItem.SnapshotUnixMS, now.UnixMilli())
	}
}

func TestAddActiveSessionIgnoresAbsentOrFutureSession(t *testing.T) {
	periodStart := time.Date(2026, time.November, 14, 0, 0, 0, 0, time.UTC)
	now := periodStart.Add(time.Minute)
	items := []report.SessionDuration{{Class: "kitty", Duration: time.Second}}

	if got := addActiveSession(items, nil, periodStart, now); len(got) != 1 || got[0].Duration != time.Second {
		t.Fatalf("stats without active session = %#v", got)
	}
	future := &tracker.ActiveSession{Class: "zen", StartTime: now.Add(time.Second)}
	if got := addActiveSession(items, future, periodStart, now); len(got) != 1 || got[0].Class != "kitty" {
		t.Fatalf("stats with future active session = %#v", got)
	}
}
