package state

import (
	"time"
)

const (
	Mode     = "MODE"
	TaskName = "TASK_NAME"
	EndTime  = "END_TIME"
)

type stateStore struct {
	Mode     TaskState
	TaskName string
	EndTime  time.Time
}

func parseStateStore(kvResult map[string]string) stateStore {
	parsedEndTime, err := time.Parse(time.RFC3339, kvResult[EndTime])
	if err != nil {
		parsedEndTime = time.Now()
	}

	return stateStore{
		Mode:     parseTaskState(kvResult[Mode]),
		TaskName: kvResult[TaskName],
		EndTime:  parsedEndTime,
	}
}

func (T stateStore) toMapOfStrings() map[string]string {
	data := make(map[string]string)

	data[Mode] = string(T.Mode)
	data[TaskName] = T.TaskName
	data[EndTime] = T.EndTime.Format(time.RFC3339)

	return data
}
