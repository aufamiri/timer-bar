package command

import (
	"log/slog"
	"time-bar/src/notification"
	"time-bar/src/state"
)

func Tick() state.TickResult {
	tickResult, err := state.TickTaskState()
	if err != nil {
		slog.Error("Failed to tick the task state", slog.String("error", err.Error()))
		panic(err)
	}

	if tickResult.PrevMode == tickResult.NextMode {
		slog.Debug(
			"No update from ticking",
			slog.String("PrevMode", string(tickResult.PrevMode)),
			slog.String("NextMode", string(tickResult.NextMode)),
		)

		return tickResult
	}

	if tickResult.NextMode == state.DONE {
		notification.SendNotification(tickResult.TaskName)
	}

	return tickResult
}
