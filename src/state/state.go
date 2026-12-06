package state

import (
	"errors"
	"log/slog"
	"os"
	"time"
	"time-bar/src/file"
)

const StorePath = "/tmp/store"
const DefaultEndTimeDuration = 30

// GetTaskState get current task state
func GetTaskState() TaskState {
	stateStore := getStateStore()
	return stateStore.Mode
}

// WriteTaskState patch the task state
func WriteTaskState(mode TaskState, task string, endTime int) error {
	stateStore := getStateStore()

	if stateStore.Mode != IDLE {
		slog.Error("State store is not idle", slog.String("Current state", string(stateStore.Mode)))
		return errors.New("state store is not idle")
	}

	newStateStore := stateStore
	if mode != UNKNOWN {
		newStateStore.Mode = mode
	}

	if task != "" {
		newStateStore.TaskName = task
		newStateStore.Notified = false

		if endTime > 0 && endTime <= 60 {
			newStateStore.EndTime = time.Now().Add(time.Duration(endTime) * time.Minute)
		} else {
			newStateStore.EndTime = time.Now().Add(DefaultEndTimeDuration * time.Minute)
		}
	}

	return file.WriteKVFile(StorePath, newStateStore.toMapOfStrings())
}

// TickTaskState will calculate the time elapsed, and update the task state if the time elapsed is 0
func TickTaskState() (TickResult, error) {
	slog.Debug("Ticking task state...")
	stateStore := getStateStore()

	if stateStore.Mode != FOCUS && stateStore.Mode != BREAK {
		slog.Debug("Skip ticking task state: INVALID_MODE", slog.String("Current state", string(stateStore.Mode)))
		return TickResult{
			PrevMode:    stateStore.Mode,
			NextMode:    stateStore.Mode,
			TaskName:    stateStore.TaskName,
			TimeElapsed: "00:00",
		}, nil
	}

	currentTime := time.Now()
	timeElapsed := stateStore.EndTime.Sub(currentTime)
	parsedTimeElapsed := timeElapsed.String()

	slog.Debug("Current task state during ticking", slog.String("Time elapsed", parsedTimeElapsed))

	newStateStore := stateStore
	if timeElapsed <= time.Duration(0) {
		newStateStore.Notified = true
		newStateStore.Mode = DONE

		err := file.WriteKVFile(StorePath, newStateStore.toMapOfStrings())
		if err != nil {
			return TickResult{}, err
		}
	}

	return TickResult{
		PrevMode:    stateStore.Mode,
		NextMode:    newStateStore.Mode,
		TaskName:    stateStore.TaskName,
		TimeElapsed: parsedTimeElapsed,
	}, nil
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
