package renderer

import "io"

type Action struct {
	ActionName string
	Command    string
}

type View struct {
	Title   string   `json:"title"`
	Detail  string   `json:"detail"`
	Actions []Action `json:"actions"`
}

type renderer interface {
	render(w io.Writer, view View) error
}
