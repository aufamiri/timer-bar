package renderer

import (
	"fmt"
	"io"
	"strings"
)

type swiftBarRenderer struct {
	BinPath string
}

func (s swiftBarRenderer) render(w io.Writer, v View) error {
	_, _ = fmt.Fprintf(w, "%s\n", sanitizePipe(v.Title))
	_, _ = fmt.Fprintln(w, "---")

	if v.Detail != "" {
		_, _ = fmt.Fprintln(w, sanitizePipe(v.Detail))
		_, _ = fmt.Fprintln(w, "---")
	}

	for _, act := range v.Actions {
		_, _ = fmt.Fprintf(w, "%s | bash=%s param1=%s terminal=false refresh=true\n",
			sanitizePipe(act.ActionName), s.BinPath, act.Command)
	}
	return nil
}

func sanitizePipe(text string) string {
	text = strings.ReplaceAll(text, "|", "¦")
	text = strings.ReplaceAll(text, "\n", " ")
	return strings.ReplaceAll(text, "\r", "")
}
