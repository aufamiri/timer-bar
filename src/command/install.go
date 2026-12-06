package command

import (
	"log/slog"
	"time-bar/src/installer"

	"github.com/spf13/cobra"
)

func install(_ *cobra.Command, _ []string) error {
	err := installer.Install()
	if err != nil {
		slog.Error("Failed to install installer", slog.String("error", err.Error()))
		panic(err)
	}

	return nil
}

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Check host requirements and install the SwiftBar plugin or KDE Plasma widget",
	Args:  cobra.NoArgs,
	RunE:  install,
}

func init() {
	rootCmd.AddCommand(installCmd)
}
