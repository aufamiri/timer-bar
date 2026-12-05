package command

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time-bar/src/state"
)

func Start() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: timer-bar start <taskName> <minutes, optional>")
		return
	}

	if len(os.Args) == 4 {
		slog.Debug("Start a new task", slog.String("taskName", os.Args[2]), slog.String("minutes", os.Args[3]))
	} else {
		slog.Debug("Start a new task", slog.String("taskName", os.Args[2]))
	}

	var parsedDuration int

	if len(os.Args) == 4 && os.Args[3] != "" {
		tempParsedDuration, err := strconv.Atoi(os.Args[3])
		if err != nil {
			slog.Error("Failed to parse task duration.", slog.String("duration", os.Args[3]), slog.String("error", err.Error()))
			panic(err)
		}

		parsedDuration = tempParsedDuration
	}

	err := state.WriteTaskState(state.FOCUS, os.Args[2], parsedDuration)
	if err != nil {
		slog.Error("Failed to write task state.", slog.String("taskName", os.Args[2]), slog.String("duration", os.Args[3]), slog.String("error", err.Error()))
		panic(err)
	}
}
