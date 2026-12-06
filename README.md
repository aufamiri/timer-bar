# timer-bar

**Focus task + countdown directly in your menu bar (macOS, with KDE Plasma 6 planned).**

Standard Pomodoro timers often fail for two reasons:

1. **Task drift:** A bare countdown shows time passing, but doesn't remind you *what* you meant to be working on.

2. **Forgetting to start:** Most timer apps sit quietly when idle, giving no visual cue when you aren't tracking a session.

`timer-bar` acts as a persistent "sticky note" in your menu bar—displaying your active focus task right next to the countdown, and showing a `⚠️ No focus set` warning whenever no session is running.

## Project Status

* ✅ **Core CLI (`timer-bar`)**: State machine (`start`, `break`, `done`, `tick`, `render`), atomic state storage (`/tmp/store`), desktop notifications/alerts (`beeep`), and `install` subcommand.

* ✅ **macOS Host (SwiftBar)**: 1-second polling integration (`timer-bar.1s.sh`) displaying status and countdown in the menu bar.

* 🚧 **Planned / Backlog**:

  * Starting a new task directly from the menu bar / panel (requires implementing native text input prompts, e.g., `osascript` dialogs on macOS or a QML input popup on KDE). Currently, sessions must be started via the CLI.

  * Colored status labels (`#FF3B30` red idle / green done) in SwiftBar.

  * Truncating long task names (`…`) in the menu bar header.

  * Configurable environment variables (`FOCUS_MIN`, `BREAK_MIN`, etc.).

  * Linux KDE Plasma 6 QML plasmoid (`dev.local.timerbar`).

## Visual States

| State | Menu Bar Display | Notes | 
| ----- | ----- | ----- | 
| **Idle** | `⚠️ No focus set` | Shown when no session is active *(red styling planned)* | 
| **Focus** | `🎯 <task> · 24:13` | Counts down remaining `MM:SS` | 
| **Focus Done** | `✅ <task> — time's up` | Triggers desktop alert on expiry *(green styling planned)* | 
| **Break** | `☕ Break · 03:41` | Counts down break duration | 

## Architecture

`timer-bar` uses a **stateless CLI + thin UI host** model rather than a persistent background daemon:

* **Core CLI (`timer-bar`):** Written in Go (using Cobra for subcommands and `beeep` for cross-platform desktop notifications and alert sounds). It manages an atomic key-value state file (`/tmp/store`) storing `mode`, `task`, `end_epoch`, and `notified`, and advances state transitions on demand.

* **macOS Front End (SwiftBar):** A 1-second polling wrapper script (`timer-bar.1s.sh`) that executes `timer-bar render swiftbar`.

* **Linux Front End (KDE Plasma 6 — *Backlog*):** Planned QML widget polling `timer-bar render json` every `1000 ms`.

### State Machine

```
 idle ──start──▶ focus ──time up / done──▶ focus_done ──break──▶ break ──time up / done──▶ idle
  ▲                                          │  │
  └──────────────────done────────────────────┘  └──start──▶ focus

```

* **`start [task] [minutes]`**: Starts a focus session (`1–60` minutes, defaulting to `30`). *(Interactive GUI text input when starting from the panel without arguments is not implemented yet—pass the task via CLI.)*

* **`break`**: Starts a break session (defaulting to `5` minutes).

* **`done`**: Transitions `focus` $\rightarrow$ `focus_done` (without triggering an expiry alert) or transitions `focus_done` / `break` $\rightarrow$ `idle`.

## Prerequisites

`timer-bar` never installs system dependencies automatically.

### macOS

* [**SwiftBar**](https://swiftbar.app/):

  ```bash
  brew install --cask swiftbar
  ```

* Launch SwiftBar once and select a **Plugin Directory** when prompted.

### Linux (KDE Plasma 6 — *Backlog*)

* `kpackagetool6` to register the widget (usually pre-installed on Plasma 6, or installable via your package manager):

  ```bash
  # Debian / Ubuntu / Kubuntu
  sudo apt install libkf6package-bin

  # Fedora
  sudo dnf install kf6-kpackage

  # Arch Linux
  sudo pacman -S kpackage
  ```

  *(Note: Automated prerequisite checks for Linux are not currently implemented in `timer-bar install`.)*

## Build & Installation

### 1. Build from Source

Clone the repository and compile the static Go binary:

```bash
git clone https://github.com/aufamiri/timer-bar.git
cd timer-bar

# If go.mod is at the repository root:
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o timer-bar .

# (Or if go.mod is inside src/:)
# CGO_ENABLED=0 go build -C src -trimpath -ldflags="-s -w" -o ../timer-bar .
```

### 2. Install Host Integration

Run the built-in `install` command. It atomically copies the binary to `~/.local/bin/timer-bar` and sets up the host front end:

```bash
./timer-bar install
```

* **On macOS:** Verifies SwiftBar is installed and configured (aborting cleanly without making changes if missing), writes `timer-bar.1s.sh` into your SwiftBar Plugin Directory, and triggers `swiftbar://refreshallplugins`. *(Allow notifications for Script Editor / Terminal if prompted.)*

* **On Linux (KDE Plasma 6 — *Backlog*):** Installs or upgrades the widget package (`dev.local.timerbar`) via `kpackagetool6`. Once installed, add it to your panel via **Right-click panel → Add Widgets → search "Timer Bar"**.

## CLI Usage

Since starting a new session from the panel UI is not implemented yet, start sessions from your terminal:

```bash
# Start a 30-minute focus session
timer-bar start "Write migration"

# Start a custom 45-minute focus session
timer-bar start "Code review" 45

# Mark current focus session complete (offers a break) or return to idle
timer-bar done

# Start a break from focus_done
timer-bar break

# Render current state (used by UI hosts)
timer-bar render swiftbar
timer-bar render json

# Enable verbose debug logging (written to stderr)
timer-bar -v tick
```

## Defaults & Storage

Currently, timer durations and paths use hardcoded constants (custom environment variable overrides are planned):

* **Default Focus Duration:** `30` minutes (allowed range: `1–60` minutes via `start` argument)

* **Default Break Duration:** `5` minutes

* **State File Location:** `/tmp/store` (ephemeral state stored in `/tmp`, cleared on reboot)