package installer

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
)

func Install() error {
	binPath, err := resolveBinaryPath()
	if err != nil {
		return err
	}
	slog.Debug("resolved binary path", "path", binPath, "os", runtime.GOOS)

	switch runtime.GOOS {
	case "darwin":
		return macOSInstaller{}.doInstall(binPath)
	case "linux":
		return linuxInstaller{}.doInstall(binPath)
	default:
		return fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}
}

func resolveBinaryPath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("resolve executable path: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return exe, nil
}
