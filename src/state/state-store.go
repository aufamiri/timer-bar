package state

import (
	"strconv"
	"time"
)

const (
	Mode     = "MODE"
	TaskName = "TASK_NAME"
	EndTime  = "END_TIME"
	Notified = "NOTIFIED"
)

type stateStore struct {
	Mode     TaskState
	TaskName string
	EndTime  time.Time
	Notified bool
}

func parseStateStore(kvResult map[string]string) stateStore {
	parsedEndTime, err := time.Parse("15:04:05", kvResult[EndTime])
	if err != nil {
		parsedEndTime = time.Now()
	}

	parsedNotified, err := strconv.ParseBool(kvResult[Notified])
	if err != nil {
		parsedNotified = false
	}

	return stateStore{
		Mode:     parseTaskState(kvResult[Mode]),
		TaskName: kvResult[TaskName],
		EndTime:  parsedEndTime,
		Notified: parsedNotified,
	}
}

func (T stateStore) toMapOfStrings() map[string]string {
	data := make(map[string]string)

	data[Mode] = string(T.Mode)
	data[TaskName] = T.TaskName
	data[EndTime] = T.EndTime.Format(time.RFC3339)
	data[Notified] = strconv.FormatBool(T.Notified)

	return data
}
