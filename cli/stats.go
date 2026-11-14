package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/romboooo/ttracker/report"
	"github.com/romboooo/ttracker/storage"
	"github.com/spf13/cobra"
)

type statsJSONItem struct {
	Class           string  `json:"class"`
	DurationSeconds float64 `json:"duration_seconds"`
	Duration        string  `json:"duration"`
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

			if jsonOutput {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(toStatsJSONItems(items))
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

func toStatsJSONItems(items []report.SessionDuration) []statsJSONItem {
	jsonItems := make([]statsJSONItem, 0, len(items))
	for _, item := range items {
		jsonItems = append(jsonItems, statsJSONItem{
			Class:           item.Class,
			DurationSeconds: item.Duration.Seconds(),
			Duration:        item.Duration.Round(time.Second).String(),
		})
	}
	return jsonItems
}
