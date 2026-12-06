package state

type TaskState string

const (
	UNKNOWN TaskState = ""
	IDLE    TaskState = "IDLE"
	FOCUS   TaskState = "FOCUS"
	BREAK   TaskState = "BREAK"
	DONE    TaskState = "DONE"
)

func parseTaskState(data string) TaskState {
	return TaskState(data)
}
