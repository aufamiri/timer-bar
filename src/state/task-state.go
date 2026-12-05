package state

type TaskState string

const (
	UNKNOWN TaskState = ""
	IDLE    TaskState = "IDLE"
	FOCUS   TaskState = "FOCUS"
	DONE    TaskState = "DONE"
	BREAK   TaskState = "BREAK"
)

func parseTaskState(data string) TaskState {
	return TaskState(data)
}
