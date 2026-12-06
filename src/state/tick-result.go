package state

type TickResult struct {
	PrevMode    TaskState
	NextMode    TaskState
	TaskName    string
	TimeElapsed string
}
