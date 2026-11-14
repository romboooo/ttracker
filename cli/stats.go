package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/romboooo/ttracker/desktop"
	"github.com/romboooo/ttracker/report"
	"github.com/romboooo/ttracker/storage"
	"github.com/romboooo/ttracker/tracker"
	"github.com/spf13/cobra"
)

type statsJSONItem struct {
	Class                   string  `json:"class"`
	DurationSeconds         float64 `json:"duration_seconds"`
	Duration                string  `json:"duration"`
	IconName                string  `json:"icon_name,omitempty"`
	ActiveSinceUnixMS       int64   `json:"active_since_unix_ms,omitempty"`
	ActivePeriodSinceUnixMS int64   `json:"active_period_since_unix_ms,omitempty"`
	SnapshotUnixMS          int64   `json:"snapshot_unix_ms,omitempty"`
}

func newStatsCmd() *cobra.Command {

	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "stats [today|week|month|year]",
		Short: "gives stat of active windows",

		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			store, err := storage.Connect()

			if err != nil {
				return err
			}

			defer store.Close()

			period := "today"
			if len(args) > 0 {
				period = args[0]
			}

			var items []report.SessionDuration

			switch period {
			case "today":
				items, err = report.Today(context.Background(), store)
			case "week":
				items, err = report.ThisWeek(context.Background(), store)
			case "month":
				items, err = report.ThisMonth(context.Background(), store)
			case "year":
				items, err = report.ThisYear(context.Background(), store)
			default:
				return fmt.Errorf("unknown stats period %q", period)
			}
			if err != nil {
				return err
			}
			active, err := tracker.ReadActiveSession()
			if err != nil {
				return fmt.Errorf("read active session status: %w", err)
			}
			snapshotAt := time.Now()
			periodStart, err := report.PeriodStart(period, snapshotAt)
			if err != nil {
				return err
			}
			if active != nil && active.StartTime.After(snapshotAt) {
				active = nil
			}
			items = addActiveSession(items, active, periodStart, snapshotAt)

			if jsonOutput {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(toStatsJSONItems(items, active, periodStart, snapshotAt))
			}
			return printStats(items, nil)
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "output as JSON")
	return cmd
}

func printStats(items []report.SessionDuration, err error) error {
	if err != nil {
		return err
	}

	for _, item := range items {
		fmt.Printf("%s: %s\n", item.Class, item.Duration.Round(time.Second).String())
	}

	return nil
}

func addActiveSession(items []report.SessionDuration, active *tracker.ActiveSession, periodStart, now time.Time) []report.SessionDuration {
	if active == nil {
		return items
	}
	start := active.StartTime
	if start.Before(periodStart) {
		start = periodStart
	}
	if !now.After(start) {
		return items
	}

	durations := make(map[string]time.Duration, len(items)+1)
	for _, item := range items {
		durations[item.Class] = item.Duration
	}
	durations[active.Class] += now.Sub(start)
	return report.SortByDuration(durations)
}

func toStatsJSONItems(items []report.SessionDuration, active *tracker.ActiveSession, periodStart, snapshotAt time.Time) []statsJSONItem {
	jsonItems := make([]statsJSONItem, 0, len(items))
	for _, item := range items {
		iconName, _ := desktop.IconNameForClass(item.Class)
		jsonItem := statsJSONItem{
			Class:           item.Class,
			DurationSeconds: item.Duration.Seconds(),
			Duration:        item.Duration.Round(time.Second).String(),
			IconName:        iconName,
		}
		if active != nil && item.Class == active.Class {
			countedSince := active.StartTime
			if countedSince.Before(periodStart) {
				countedSince = periodStart
			}
			jsonItem.ActiveSinceUnixMS = active.StartTime.UnixMilli()
			jsonItem.ActivePeriodSinceUnixMS = countedSince.UnixMilli()
			jsonItem.SnapshotUnixMS = snapshotAt.UnixMilli()
		}
		jsonItems = append(jsonItems, jsonItem)
	}
	return jsonItems
}
