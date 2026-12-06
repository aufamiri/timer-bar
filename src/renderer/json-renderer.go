package renderer

import (
	"encoding/json"
	"io"
)

type jsonRenderer struct{}

func (jsonRenderer) render(w io.Writer, v View) error {
	return json.NewEncoder(w).Encode(v)
}
