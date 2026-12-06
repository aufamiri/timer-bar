package installer

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// ensureLocalBin copies or links the running binary into ~/.local/bin/timer-bar
// if it isn't already running from there
func ensureLocalBin(binPath string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	localBinDir := filepath.Join(home, ".local", "bin")
	target := filepath.Join(localBinDir, "timer-bar")

	// Skip copying if already running directly from ~/.local/bin/timer-bar
	if binPath == target {
		return target, nil
	}

	if err := os.MkdirAll(localBinDir, 0o755); err != nil {
		return "", fmt.Errorf("create %s: %w", localBinDir, err)
	}

	binFile, err := os.Open(binPath)
	if err != nil {
		return "", fmt.Errorf("open source binary %s: %w", binPath, err)
	}
	defer binFile.Close()

	// Create a temp file in the SAME directory so os.Rename is an atomic filesystem move
	tmpFile, err := os.CreateTemp(localBinDir, "timer-bar.tmp.*")
	if err != nil {
		return "", fmt.Errorf("create temp file in %s: %w", localBinDir, err)
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath) // Clean up if anything fails before Rename

	if _, err := io.Copy(tmpFile, binFile); err != nil {
		_ = tmpFile.Close()
		return "", fmt.Errorf("copy binary bytes: %w", err)
	}
	if err := tmpFile.Chmod(0o755); err != nil {
		_ = tmpFile.Close()
		return "", fmt.Errorf("chmod binary: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return "", fmt.Errorf("close temp binary: %w", err)
	}

	// Atomically replace any existing binary or symlink at target
	if err := os.Rename(tmpPath, target); err != nil {
		return "", fmt.Errorf("move binary to %s: %w", target, err)
	}

	return target, nil
}

func pathExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
