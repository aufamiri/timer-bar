package command

import (
	"log/slog"
	"time-bar/src/state"

	"github.com/spf13/cobra"
)

func startBreak(_ *cobra.Command, _ []string) error {
	err := state.StartBreak()
	if err != nil {
		slog.Error("Failed to enter break state", slog.String("error", err.Error()))
		panic(err)
	}

	return nil
}

var breakCmd = &cobra.Command{
	Use:   "break",
	Short: "Start a break",
	RunE:  startBreak,
}

func init() {
	rootCmd.AddCommand(breakCmd)
}
