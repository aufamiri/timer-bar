package command

import (
	"fmt"
	"log/slog"
	"time-bar/src/renderer"
	"time-bar/src/state"

	"github.com/spf13/cobra"
)

func render(_ *cobra.Command, args []string) error {
	tickResult := tick()

	title := generateTitle(tickResult)
	detail := generateDetail(tickResult)
	actions := generateAvailableActions(tickResult)

	view := renderer.View{
		Title:   title,
		Detail:  detail,
		Actions: actions,
	}

	err := renderer.Render(view, renderer.ParseRenderMode(args[0]))
	if err != nil {
		slog.Error("Failed to render task:", slog.String("error", err.Error()))
		panic(err)
	}

	return nil
}

func generateTitle(result state.TickResult) string {
	slog.Debug("Rendering title for render", slog.String("Current Mode", string(result.CurrentMode)))

	switch result.CurrentMode {
	case state.FOCUS:
		return fmt.Sprintf("🎯 %s · %s", result.TaskName, result.TimeElapsed)
	case state.BREAK:
		return fmt.Sprintf("☕ Break · %s", result.TimeElapsed)
	case state.DONE:
		return fmt.Sprintf("✅ %s — time's up", result.TaskName)
	}

	// IDLE state
	return "⚠️ No focus set"
}

func generateDetail(result state.TickResult) string {
	if result.CurrentMode != state.FOCUS && result.CurrentMode != state.DONE {
		slog.Debug("Skipping generating details due to mode", slog.String("Current Mode", string(result.CurrentMode)))
		return ""
	}

	return result.TaskName
}

func generateAvailableActions(result state.TickResult) []renderer.Action {
	actions := make([]renderer.Action, 0)

	if result.CurrentMode == state.DONE {
		actions = append(actions, renderer.Action{ActionName: "Break", Command: "break"})
	}

	if result.CurrentMode == state.IDLE || result.CurrentMode == state.DONE {
		actions = append(actions, renderer.Action{ActionName: "Start task", Command: "start"})
	}

	if result.CurrentMode == state.BREAK || result.CurrentMode == state.FOCUS {
		actions = append(actions, renderer.Action{ActionName: "Done", Command: "done"})
	}

	slog.Debug("Successfully generate available actions", slog.String("Current Mode", string(result.CurrentMode)), slog.Any("Actions", actions))
	return actions
}

var renderCmd = &cobra.Command{
	Use:       "render [swiftbar|json]",
	Short:     "Tick and render current state",
	ValidArgs: []string{"swiftbar", "json"},
	RunE:      render,
}

func init() {
	rootCmd.AddCommand(renderCmd)
}
