package installer

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type macOSInstaller struct{}

func (macOSInstaller) doInstall(binPath string) error {
	var missing []string

	// 1. Check SwiftBar.app
	swiftBarInstalled := pathExists("/Applications/SwiftBar.app")
	if !swiftBarInstalled {
		if home, err := os.UserHomeDir(); err == nil {
			swiftBarInstalled = pathExists(filepath.Join(home, "Applications", "SwiftBar.app"))
		}
	}
	if swiftBarInstalled {
		fmt.Println("✅ SwiftBar.app found")
	} else {
		fmt.Println("❌ SwiftBar.app not found")
		missing = append(missing, "Install SwiftBar: brew install --cask swiftbar")
	}

	// 2. Check SwiftBar PluginDirectory
	pluginDir, err := readSwiftBarPluginDir()
	if err != nil || pluginDir == "" {
		fmt.Println("❌ SwiftBar PluginDirectory not configured")
		missing = append(missing, "Open SwiftBar once and choose a Plugin Directory")
	} else {
		fmt.Printf("✅ SwiftBar PluginDirectory: %s\n", pluginDir)
	}

	// Abort before making changes if any requirement is missing
	if len(missing) > 0 {
		fmt.Println("\nMissing requirements (no changes made):")
		for _, m := range missing {
			fmt.Printf("  • %s\n", m)
		}
		return fmt.Errorf("install aborted: missing prerequisites")
	}

	// 3. Copy binary into ~/.local/bin/timer-bar and write wrapper script
	installedBin, err := ensureLocalBin(binPath)
	if err != nil {
		return err
	}
	fmt.Printf("✅ Linked CLI at %s\n", installedBin)

	wrapperPath := filepath.Join(pluginDir, "timer-bar.1s.sh")
	wrapperContent := fmt.Sprintf("#!/usr/bin/env bash\nexec %q render swiftbar\n", installedBin)
	if err := os.WriteFile(wrapperPath, []byte(wrapperContent), 0o755); err != nil {
		return fmt.Errorf("write SwiftBar wrapper %s: %w", wrapperPath, err)
	}
	fmt.Printf("✅ Installed SwiftBar plugin at %s\n", wrapperPath)

	// 4. Trigger plugin reload
	_ = exec.Command("open", "-g", "swiftbar://refreshallplugins").Run()

	fmt.Println("\nℹ️  Reminder: allow notifications for Script Editor / Terminal in System Settings if prompted.")
	return nil
}

func readSwiftBarPluginDir() (string, error) {
	out, err := exec.Command("defaults", "read", "com.ameba.SwiftBar", "PluginDirectory").Output()
	if err != nil {
		return "", err
	}
	dir := strings.TrimSpace(string(out))
	if strings.HasPrefix(dir, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			dir = filepath.Join(home, dir[2:])
		}
	}
	return dir, nil
}
