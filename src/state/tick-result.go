package state

type TickResult struct {
	PrevMode    TaskState
	CurrentMode TaskState
	TaskName    string
	TimeElapsed string
}
