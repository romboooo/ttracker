package cli

import (
	"github.com/romboooo/ttracker/tracker"
	"github.com/spf13/cobra"
)

func newRunCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "run",
		Short: "track active Hyprland windows",
		RunE: func(cmd *cobra.Command, args []string) error {
			return tracker.Run()
		},
	}
}
