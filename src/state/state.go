package state

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"
	"time-bar/src/file"
)

const StorePath = "/tmp/store"
const DefaultFocusEndTimeDuration = 30
const DefaultBreakEndTimeDuration = 5
const DefaultDoneDisplayedDuration = 5

// StartTask start a new task
func StartTask(mode TaskState, task string, endTime int) error {
	stateStore := getStateStore()

	if stateStore.Mode != IDLE && stateStore.Mode != DONE {
		slog.Error("State store is not idle or done", slog.String("Current state", string(stateStore.Mode)))
		return errors.New("state store is not idle or done")
	}

	newStateStore := stateStore
	if mode != UNKNOWN {
		newStateStore.Mode = mode
	}

	if task != "" {
		newStateStore.TaskName = task

		if endTime > 0 && endTime <= 60 {
			newStateStore.EndTime = time.Now().Add(time.Duration(endTime) * time.Minute)
		} else {
			newStateStore.EndTime = time.Now().Add(DefaultFocusEndTimeDuration * time.Minute)
		}
	}

	return file.WriteKVFile(StorePath, newStateStore.toMapOfStrings())
}

// TickTaskState will calculate the time elapsed, and update the task state if the time elapsed is 0
func TickTaskState() (TickResult, error) {
	slog.Debug("Ticking task state...")
	stateStore := getStateStore()

	if stateStore.Mode == IDLE {
		slog.Debug("Skip ticking task state: IN_IDLE_MODE", slog.String("Current state", string(stateStore.Mode)))
		return TickResult{
			PrevMode:    stateStore.Mode,
			CurrentMode: stateStore.Mode,
			TaskName:    stateStore.TaskName,
			TimeElapsed: "00:00",
		}, nil
	}

	currentTime := time.Now()
	timeElapsed := stateStore.EndTime.Sub(currentTime)

	slog.Debug("Current task state during ticking", slog.String("Time elapsed", timeElapsed.String()))

	newStateStore := stateStore

	// reset state after more than 5 mins in "DONE"
	if stateStore.Mode == DONE && timeElapsed.Abs() >= DefaultDoneDisplayedDuration*time.Minute {
		newStateStore.Mode = IDLE
		newStateStore.TaskName = ""

		err := file.WriteKVFile(StorePath, newStateStore.toMapOfStrings())
		if err != nil {
			return TickResult{}, err
		}

		return TickResult{
			PrevMode:    stateStore.Mode,
			CurrentMode: newStateStore.Mode,
			TaskName:    "",
			TimeElapsed: "00:00",
		}, nil
	}

	// update state to "DONE"
	if timeElapsed <= time.Duration(0) {
		newStateStore.Mode = DONE

		err := file.WriteKVFile(StorePath, newStateStore.toMapOfStrings())
		if err != nil {
			return TickResult{}, err
		}
	}

	return TickResult{
		PrevMode:    stateStore.Mode,
		CurrentMode: newStateStore.Mode,
		TaskName:    stateStore.TaskName,
		TimeElapsed: formatDuration(timeElapsed),
	}, nil
}

func StartBreak() error {
	slog.Debug("Updating state store to break")
	stateStore := getStateStore()

	if stateStore.Mode != DONE {
		slog.Error("State store is not done", slog.String("Current state", string(stateStore.Mode)))
		return errors.New("state store is not done")
	}

	newStateStore := stateStore
	newStateStore.Mode = BREAK
	newStateStore.EndTime = time.Now().Add(DefaultBreakEndTimeDuration * time.Minute)
	newStateStore.TaskName = ""

	return file.WriteKVFile(StorePath, newStateStore.toMapOfStrings())
}

func Done() error {
	slog.Debug("Updating state store to done")
	stateStore := getStateStore()

	if stateStore.Mode != FOCUS && stateStore.Mode != BREAK {
		slog.Error("State store is not in focus or break", slog.String("Current state", string(stateStore.Mode)))
		return errors.New("state store is not in focus or break")
	}

	newStateStore := stateStore
	newStateStore.Mode = DONE
	newStateStore.EndTime = time.Now()

	return file.WriteKVFile(StorePath, newStateStore.toMapOfStrings())
}

func getStateStore() stateStore {
	storeResults, err := file.ReadKVFile(StorePath)

	if errors.Is(err, os.ErrNotExist) {
		return stateStore{Mode: IDLE}
	}

	if err != nil {
		panic("Failed to read and parse state store files")
	}

	return parseStateStore(storeResults)
}

func formatDuration(duration time.Duration) string {
	if duration <= 0 {
		duration = 0
	}

	totalSeconds := int(duration.Seconds())
	minutes := totalSeconds / 60
	seconds := totalSeconds % 60

	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}
