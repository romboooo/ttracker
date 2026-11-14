package report

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/romboooo/ttracker/model"
)

type SessionStore interface {
	SessionsBetween(ctx context.Context, from, to time.Time) ([]model.Session, error)
}
type SessionDuration struct {
	Class    string
	Duration time.Duration
}

func PeriodStart(period string, now time.Time) (time.Time, error) {
	startOfToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	switch period {
	case "today":
		return startOfToday, nil
	case "week":
		daysFromMonday := (int(now.Weekday()) + 6) % 7
		return startOfToday.AddDate(0, 0, -daysFromMonday), nil
	case "month":
		return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()), nil
	case "year":
		return time.Date(now.Year(), time.January, 1, 0, 0, 0, 0, now.Location()), nil
	default:
		return time.Time{}, fmt.Errorf("unknown stats period %q", period)
	}
}

func ThisWeek(ctx context.Context, store SessionStore) ([]SessionDuration, error) {
	now := time.Now()
	startOfToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	daysFromMonday := (int(now.Weekday()) + 6) % 7
	startOfWeek := startOfToday.AddDate(0, 0, -daysFromMonday)

	return ForRange(ctx,
		store,
		startOfWeek,
		startOfWeek.AddDate(0, 0, 7),
	)
}

func ThisMonth(ctx context.Context, store SessionStore) ([]SessionDuration, error) {
	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	return ForRange(ctx,
		store,
		startOfMonth,
		startOfMonth.AddDate(0, 1, 0),
	)
}

func ThisYear(ctx context.Context, store SessionStore) ([]SessionDuration, error) {
	now := time.Now()
	startOfYear := time.Date(now.Year(), time.January, 1, 0, 0, 0, 0, now.Location())

	return ForRange(ctx,
		store,
		startOfYear,
		startOfYear.AddDate(1, 0, 0),
	)
}

func Today(ctx context.Context, store SessionStore) ([]SessionDuration, error) {
	now := time.Now()
	startOfToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	return ForRange(ctx,
		store,
		startOfToday,
		startOfToday.AddDate(0, 0, 1),
	)
}

func ForRange(ctx context.Context, store SessionStore, from, to time.Time) ([]SessionDuration, error) {
	sessions, err := store.SessionsBetween(ctx,
		from,
		to,
	)

	if err != nil {
		return nil, err
	}
	return SortByDuration(SummarizeByClass(sessions, from, to)), nil
}

func SortByDuration(summary map[string]time.Duration) []SessionDuration {

	result := make([]SessionDuration, 0, len(summary))

	for class, dur := range summary {
		result = append(result, SessionDuration{
			Class:    class,
			Duration: dur,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Duration == result[j].Duration {
			return result[i].Class < result[j].Class
		}
		return result[i].Duration > result[j].Duration
	})

	return result

}

func SummarizeByClass(sessions []model.Session, from, to time.Time) map[string]time.Duration {
	sessionToTime := make(map[string]time.Duration)

	for _, session := range sessions {
		sessionToTime[session.Class] += DurationInRange(session, from, to)
	}

	for class, dur := range sessionToTime {
		if dur == 0 {
			delete(sessionToTime, class)
		}
	}
	return sessionToTime
}

func DurationInRange(session model.Session, from, to time.Time) time.Duration {
	startTime := session.StartTime
	endTime := session.EndTime

	if from.After(startTime) {
		startTime = from
	}

	if to.Before(endTime) {
		endTime = to
	}

	if !endTime.After(startTime) {
		return 0
	}

	return endTime.Sub(startTime)
}
