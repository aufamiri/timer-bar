package installer

import (
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Embed your KDE Plasma 6 widget directory so `timer-bar install` works standalone.
// Adjust the path relative to this file if your package layout differs.
//
// //go:embed all:../hosts/kde/plasmoid
var plasmoidFS embed.FS

type linuxInstaller struct{}

func (linuxInstaller) doInstall(binPath string) error {
	var missing []string

	// Check required KDE
	if _, err := exec.LookPath("kpackagetool6"); err == nil {
		fmt.Println("✅ kpackagetool6 found")
	} else {
		fmt.Println("❌ kpackagetool6 not found")
		missing = append(missing, "Install KDE Plasma 6 packaging tools (e.g. libkf6package-bin / kpackage)")
	}

	// Abort before making changes if any requirement is missing
	if len(missing) > 0 {
		fmt.Println("\nMissing requirements (no changes made):")
		for _, m := range missing {
			fmt.Printf("  • %s\n", m)
		}
		return fmt.Errorf("install aborted: missing prerequisites")
	}

	// 2. Copy binary into ~/.local/bin/timer-bar (matches QML's $HOME/.local/bin/timer-bar)
	installedBin, err := ensureLocalBin(binPath)
	if err != nil {
		return err
	}
	fmt.Printf("✅ Linked CLI at %s\n", installedBin)

	// 3. Extract embedded plasmoid to temp directory and install/upgrade via kpackagetool6
	tmpDir, err := os.MkdirTemp("", "timer-bar-plasmoid-*")
	if err != nil {
		return fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	if err := extractPlasmoid(tmpDir); err != nil {
		return fmt.Errorf("extract embedded plasmoid: %w", err)
	}

	installOut, err := exec.Command("kpackagetool6", "-t", "Plasma/Applet", "-i", tmpDir).CombinedOutput()
	if err != nil {
		slog.Debug("kpackagetool6 -i failed, attempting upgrade (-u)", "output", string(installOut))
		upgradeOut, err2 := exec.Command("kpackagetool6", "-t", "Plasma/Applet", "-u", tmpDir).CombinedOutput()
		if err2 != nil {
			return fmt.Errorf("kpackagetool6 install/upgrade failed:\ninstall: %s\nupgrade: %s",
				strings.TrimSpace(string(installOut)), strings.TrimSpace(string(upgradeOut)))
		}
		fmt.Println("✅ Upgraded KDE Plasma 6 widget (dev.local.timerbar)")
	} else {
		fmt.Println("✅ Installed KDE Plasma 6 widget (dev.local.timerbar)")
	}

	fmt.Println("\nℹ️  Right-click panel → Add Widgets → search 'Timer Bar'")

	return nil
}

func extractPlasmoid(destDir string) error {
	// Find the embedded root containing metadata.json
	var embedRoot string
	_ = fs.WalkDir(plasmoidFS, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() == "metadata.json" {
			embedRoot = filepath.Dir(p)
			return fs.SkipAll
		}
		return nil
	})
	if embedRoot == "" {
		return fmt.Errorf("embedded metadata.json not found")
	}

	sub, err := fs.Sub(plasmoidFS, embedRoot)
	if err != nil {
		return err
	}

	return fs.WalkDir(sub, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(destDir, p)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := fs.ReadFile(sub, p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}
