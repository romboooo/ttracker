package report

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/romboooo/ttracker/model"
)

type testSessionStore struct {
	sessions []model.Session
	err      error
}

func (s testSessionStore) SessionsBetween(context.Context, time.Time, time.Time) ([]model.Session, error) {
	return s.sessions, s.err
}

func TestForRangeClipsAndSortsSessions(t *testing.T) {
	from := time.Date(2026, time.November, 14, 9, 0, 0, 0, time.UTC)
	to := from.Add(2 * time.Hour)
	store := testSessionStore{sessions: []model.Session{
		{Class: "kitty", StartTime: from.Add(-time.Hour), EndTime: from.Add(time.Hour)},
		{Class: "code-oss", StartTime: from.Add(30 * time.Minute), EndTime: to.Add(time.Hour)},
		{Class: "outside", StartTime: to, EndTime: to.Add(time.Hour)},
	}}

	got, err := ForRange(context.Background(), store, from, to)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d rows, want 2: %#v", len(got), got)
	}
	if got[0].Class != "code-oss" || got[0].Duration != 90*time.Minute {
		t.Errorf("first row = %#v, want code-oss for 90m", got[0])
	}
	if got[1].Class != "kitty" || got[1].Duration != time.Hour {
		t.Errorf("second row = %#v, want kitty for 1h", got[1])
	}
}

func TestDurationInRange(t *testing.T) {
	from := time.Date(2026, time.November, 14, 9, 0, 0, 0, time.UTC)
	to := from.Add(time.Hour)
	tests := []struct {
		name  string
		start time.Time
		end   time.Time
		want  time.Duration
	}{
		{name: "clips before range", start: from.Add(-time.Hour), end: from.Add(30 * time.Minute), want: 30 * time.Minute},
		{name: "clips after range", start: from.Add(30 * time.Minute), end: to.Add(time.Hour), want: 30 * time.Minute},
		{name: "inside range", start: from, end: to, want: time.Hour},
		{name: "outside range", start: to, end: to.Add(time.Hour), want: 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := DurationInRange(model.Session{StartTime: test.start, EndTime: test.end}, from, to)
			if got != test.want {
				t.Errorf("DurationInRange() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestForRangeReturnsStoreError(t *testing.T) {
	wantErr := errors.New("database unavailable")
	_, err := ForRange(context.Background(), testSessionStore{err: wantErr}, time.Now(), time.Now().Add(time.Hour))
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
}

func TestSortByDurationBreaksTiesByClass(t *testing.T) {
	got := SortByDuration(map[string]time.Duration{
		"zen":   time.Minute,
		"kitty": time.Minute,
	})
	if len(got) != 2 || got[0].Class != "kitty" || got[1].Class != "zen" {
		t.Fatalf("tied durations sorted as %#v, want kitty then zen", got)
	}
}

func TestPeriodStart(t *testing.T) {
	location := time.FixedZone("UTC+3", 3*60*60)
	now := time.Date(2026, time.November, 19, 15, 4, 5, 0, location)
	tests := []struct {
		period string
		want   time.Time
	}{
		{period: "today", want: time.Date(2026, time.November, 19, 0, 0, 0, 0, location)},
		{period: "week", want: time.Date(2026, time.November, 16, 0, 0, 0, 0, location)},
		{period: "month", want: time.Date(2026, time.November, 1, 0, 0, 0, 0, location)},
		{period: "year", want: time.Date(2026, time.January, 1, 0, 0, 0, 0, location)},
	}
	for _, test := range tests {
		t.Run(test.period, func(t *testing.T) {
			got, err := PeriodStart(test.period, now)
			if err != nil {
				t.Fatal(err)
			}
			if !got.Equal(test.want) {
				t.Errorf("PeriodStart(%q) = %s, want %s", test.period, got, test.want)
			}
		})
	}
}
