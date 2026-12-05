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

	if mode != UNKNOWN {
		stateStore.Mode = mode
	}

	if task != "" {
		stateStore.TaskName = task
		stateStore.Notified = false

		if endTime > 0 && endTime <= 60 {
			stateStore.EndTime = time.Now().Add(time.Duration(endTime) * time.Minute)
		} else {
			stateStore.EndTime = time.Now().Add(DefaultEndTimeDuration * time.Minute)
		}
	}

	return file.WriteKVFile(StorePath, stateStore.toMapOfStrings())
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
