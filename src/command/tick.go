package command

import (
	"log/slog"
	"time-bar/src/notification"
	"time-bar/src/state"

	"github.com/spf13/cobra"
)

func tick() state.TickResult {
	tickResult, err := state.TickTaskState()
	if err != nil {
		slog.Error("Failed to tick the task state", slog.String("error", err.Error()))
		panic(err)
	}

	if tickResult.PrevMode == tickResult.CurrentMode {
		slog.Debug(
			"No update from ticking",
			slog.String("PrevMode", string(tickResult.PrevMode)),
			slog.String("NextMode", string(tickResult.CurrentMode)),
		)

		return tickResult
	}

	if tickResult.CurrentMode == state.DONE {
		notification.SendNotification("Time's up!", "Finished: "+tickResult.TaskName)
	}

	return tickResult
}

func tickCommand(_ *cobra.Command, _ []string) error {
	tick()

	return nil
}

var tickCmd = &cobra.Command{
	Use:   "tick",
	Short: "Check timer expiry",
	RunE:  tickCommand,
}

func init() {
	rootCmd.AddCommand(tickCmd)
}
