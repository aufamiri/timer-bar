package renderer

import "strings"

type Mode string

const (
	SWIFTBAR Mode = "SWIFTBAR"
	JSON     Mode = "JSON"
)

func ParseRenderMode(format string) Mode {
	if strings.EqualFold(format, "json") {
		return JSON
	}

	return SWIFTBAR
}
