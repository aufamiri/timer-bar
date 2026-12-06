package command

import (
	"log/slog"
	"time-bar/src/state"

	"github.com/spf13/cobra"
)

func done(_ *cobra.Command, _ []string) error {
	err := state.Done()
	if err != nil {
		slog.Error("Failed to enter done state", slog.String("error", err.Error()))
		panic(err)
	}

	return nil
}

var doneCmd = &cobra.Command{
	Use:   "done",
	Short: "Complete current focus or break",
	RunE:  done,
}

func init() {
	rootCmd.AddCommand(doneCmd)
}
