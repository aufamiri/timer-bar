package renderer

import (
	"fmt"
	"log/slog"
	"os"
)

func Render(view View, renderMode Mode) error {
	slog.Debug("Render item with mode", slog.String("mode", string(renderMode)))

	binPath, err := os.Executable()
	if err != nil {
		slog.Error("Failed to get executable path", slog.String("error", err.Error()))
		binPath = ""
	}

	renderFunc, err := mapRenderer(renderMode, binPath)
	if err != nil {
		slog.Error("Failed to create renderer", slog.String("error", err.Error()))
		return err
	}

	return renderFunc.render(os.Stdout, view)
}

func mapRenderer(renderMode Mode, binPath string) (renderer, error) {
	switch renderMode {
	case JSON:
		return jsonRenderer{}, nil
	case SWIFTBAR:
		return swiftBarRenderer{BinPath: binPath}, nil
	default:
		return nil, fmt.Errorf("unknown render format %q: expected 'swiftbar' or 'json'", renderMode)
	}
}
