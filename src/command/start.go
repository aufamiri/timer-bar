package command

import (
	"log/slog"
	"strconv"
	"time-bar/src/state"

	"github.com/spf13/cobra"
)

func start(_ *cobra.Command, args []string) error {
	if len(args) == 2 {
		slog.Debug("Start a new task", slog.String("taskName", args[0]), slog.String("minutes", args[1]))
	} else {
		slog.Debug("Start a new task", slog.String("taskName", args[0]))
	}

	var parsedDuration int

	if len(args) == 2 && args[1] != "" {
		tempParsedDuration, err := strconv.Atoi(args[1])
		if err != nil {
			slog.Error("Failed to parse task duration.", slog.String("duration", args[1]), slog.String("error", err.Error()))
			panic(err)
		}

		parsedDuration = tempParsedDuration
	}

	err := state.WriteTaskState(state.FOCUS, args[0], parsedDuration)
	if err != nil {
		slog.Error("Failed to write task state.", slog.String("taskName", args[0]), slog.String("duration", strconv.Itoa(parsedDuration)), slog.String("error", err.Error()))
		panic(err)
	}

	return nil
}

var startCmd = &cobra.Command{
	Use:   "start [task] [minutes]",
	Short: "Start a focus session",
	Args:  cobra.RangeArgs(1, 2),
	RunE:  start,
}

func init() {
	rootCmd.AddCommand(startCmd)
}
