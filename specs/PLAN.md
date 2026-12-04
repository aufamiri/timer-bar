# timer-bar — Focus task + countdown in the menu bar (macOS + KDE Plasma)

## Context

Pomodoro timers alone haven't worked for you, for two reasons:
1. **Drift.** A countdown shows that time is passing but doesn't remind you *what* you meant to be doing.
2. **Forgetting to start.** The macOS Clock app gives no sign when no timer is running.

The idea (from session `6978f61b…`): keep a "sticky note" in the menu bar or panel that shows the current focus task next to the time left, and shows a loud warning whenever no session is running. No existing open-source app does exactly this, so we'll build a small DIY tool. It needs to run on **macOS** and on **Linux with KDE Plasma 6**.

**Decisions made:**
- macOS host: **SwiftBar** (open source, maintained, can refresh every second)
- Linux host: **our own small Plasma 6 widget (plasmoid)** written in QML, so it gets a native look: a red label, a real popup, and buttons.
  - We rejected Kargos because it's an alpha project with an uncertain Plasma 6 fork.
  - We rejected the Command Output widget because it shows plain text only and has no real menu.
- Default session length: **30 min**, which can be overridden for a single session. Break length: **5 min**.
- Idle state: **loud red** `⚠️ No focus set`
- v1 extras: **sound on finish** and **breaks**
- Not in v1: session log, +5 min extend
- `install.sh` **never installs dependencies itself**. It only reports what's missing.
- This plan is stored in the project's **`specs/`** folder

## Architecture

There is one core command-line script that holds all the logic. Two thin front ends, one per host, only display what it outputs and call its actions.

```
timer-bar/
├── specs/PLAN.md                         ← copy of this plan (first step)
├── bin/timer-bar                         ← core CLI (bash): state, actions, expiry, rendering
├── hosts/swiftbar/timer-bar.1s.sh        ← SwiftBar front end: `exec timer-bar render swiftbar`
├── hosts/kde/plasmoid/                   ← Plasma 6 widget package
│   ├── metadata.json                     ← id `dev.local.timerbar`, KPackageStructure `Plasma/Applet`, X-Plasma-API-Minimum-Version `6.0`
│   └── contents/ui/main.qml              ← PlasmoidItem: compact label + popup
├── install.sh                            ← detects the OS, checks requirements, links/installs our own pieces
├── tests/smoke.sh                        ← headless checks of the state machine
└── README.md
```

### State machine (in the core)
```
 idle ──start──▶ focus ──time up / done──▶ focus_done ──break──▶ break ──time up / done──▶ idle
  ▲                                          │  │
  └──────────────────done────────────────────┘  └──start──▶ focus
```
There are only **3 action commands**: `start`, `break` and `done`. What `done` does depends on the mode:
- **focus:** goes to focus_done, the same as when the timer runs out, but with no notification or sound because you pressed it yourself. You're then offered a break.
- **focus_done or break:** goes to idle.

### Core CLI: `bin/timer-bar <subcommand>`
| Subcommand | Effect |
|---|---|
| `start [task] [minutes]` | `minutes` sets the length for this session only and must be a whole number from 1 to 600 (otherwise it errors); it defaults to `FOCUS_MIN`. With no arguments it shows two dialogs, one for the task and one for the minutes (prefilled with `FOCUS_MIN`, so Enter accepts 30). Cancel or an empty task changes nothing. Sets `mode=focus` and `end_epoch=now+minutes*60`. Example: `timer-bar start "Write migration" 45` |
| `break` | Sets `mode=break` and `end_epoch=now+BREAK_MIN*60` |
| `done` | focus → focus_done (sets `notified=1`, so `tick` won't notify). focus_done or break → idle. In idle it does nothing. |
| `tick` | Checks for expiry. If the time is up and `notified` isn't set, it notifies, plays the sound, moves to the next state (focus→focus_done, break→idle), and sets `notified=1`. Called by `render`. |
| `render swiftbar` | Runs `tick`, then prints the title line, `---`, and the menu items for the current mode in SwiftBar format |
| `render json` | Runs `tick`, then prints one JSON line for the plasmoid, e.g. `{"mode":"focus","title":"🎯 x · 24:13","task":"x","remaining":1453,"default_minutes":30,"actions":[{"id":"done","label":"Done"}]}` |

**State storage:** one `key=value` file (`mode`, `task`, `end_epoch`, `notified`). Each write goes to a temp file first and is then moved into place with `mv`, so a refresh never sees a half-written file. A missing file means `idle`.

**Config:** `FOCUS_MIN=30` and `BREAK_MIN=5`, which environment variables can override. For tests there are also `TIMER_BAR_STATE_DIR` (where state is stored), `TIMER_BAR_NOW` (overrides the clock), and `TIMER_BAR_QUIET=1` (no dialog, notification or sound).

**Cleaning the task text:**
- Replace `|` with `¦`, because SwiftBar treats `|` as a separator.
- Strip newlines.
- Escape `"`, `\`, and control characters in the JSON output.
- Escape quotes before passing the text to AppleScript.

### What differs per platform (one small helper function each, chosen by `uname`)
| Concern | macOS | Linux / KDE |
|---|---|---|
| State dir | `~/Library/Application Support/timer-bar` | `${XDG_STATE_HOME:-~/.local/state}/timer-bar` |
| Task prompt (only when `start` has no task) | `osascript … display dialog … default answer ""` | `kdialog --inputbox`, falling back to `zenity --entry`. The plasmoid normally passes the task itself. |
| Notification | `osascript -e 'display notification …'` | `notify-send -a timer-bar` |
| Sound | `afplay /System/Library/Sounds/Glass.aiff &` | `paplay /usr/share/sounds/freedesktop/stereo/complete.oga &`, falling back to `canberra-gtk-play` |

### What you see
| Mode | Title | macOS (SwiftBar) | KDE (plasmoid) |
|---|---|---|---|
| idle | `⚠️ No focus set` | `color=#FF3B30,#FF453A` | `Kirigami.Theme.negativeTextColor` (red), bold |
| focus | `🎯 <task> · 24:13` | default color | default text color |
| focus_done | `✅ <task> — time's up` | green | `Kirigami.Theme.positiveTextColor` |
| break | `☕ Break · 03:41` | default color | `Kirigami.Theme.disabledTextColor` (dim) |

In the title, the task is cut to about 30 characters with `…`. The full text appears in the SwiftBar dropdown and the plasmoid popup.

### Menu actions by mode (the same list for both hosts)
| Mode | Items → command |
|---|---|
| idle | Start focus… → `start` |
| focus | Done → `done` |
| focus_done | Start 5-min break → `break` · New session… → `start` · Done → `done` |
| break | Done → `done` |

On SwiftBar, each item is a line like `bash=<core> param1=<action> terminal=false refresh=true`.

### KDE plasmoid (`hosts/kde/plasmoid/contents/ui/main.qml`)
- **Polling:** a `Plasma5Support.DataSource { engine: "executable" }` runs `"$HOME/.local/bin/timer-bar" render json` every 1000 ms. It uses an absolute path because plasmashell's PATH may not include `~/.local/bin`. The output is parsed with `JSON.parse` into a `state` property.
- **compactRepresentation (the panel):** a `PlasmaComponents.Label` showing `state.title`, colored by mode as in the table above. Clicking it toggles the popup.
- **fullRepresentation (the popup):**
  - when **idle:** a `TextField` ("What are you focusing on?"), a `SpinBox` for minutes (1–600, prefilled with `default_minutes`) and a **Start** button that runs `timer-bar start '<task>' <minutes>`. Enter in the text field starts too, so KDE never needs the start dialogs. "New session…" in focus_done switches the popup to this same form.
  - in **other modes:** the full task text, then one `PlasmaComponents.Button` per entry in `state.actions`, each running `timer-bar <id>`.
  - After any action it re-polls right away and closes the popup.
- **Shell safety:** wrap the task in single quotes, with each `'` replaced by `'\''`, before building the command. Pass minutes only after checking they're an integer.
- **Error state:** if the output is empty or isn't valid JSON, the label shows `⚠️ timer-bar error` in red, and the popup shows the raw output, so problems are visible instead of failing silently.

### `install.sh`
- **Nothing is installed automatically.** The script checks what's needed, prints a ✅/❌ list with the command to install anything missing (e.g. `brew install --cask swiftbar`, `sudo apt/dnf/pacman install libnotify …`), and exits without making changes if a requirement is missing.
- **Both:** `chmod +x`, and symlink `bin/timer-bar` into `~/.local/bin`.
- **macOS:**
  - check that SwiftBar is installed (`/Applications/SwiftBar.app`)
  - if it is, symlink the front end into SwiftBar's plugin folder (read with `defaults read com.ameba.SwiftBar PluginDirectory`; if none is set, tell you to pick one in SwiftBar first)
  - remind you to allow notifications
- **Linux:**
  - check that `kpackagetool6`, `notify-send` and `paplay` (or `canberra-gtk-play`) are present
  - install or upgrade **our own** widget with `kpackagetool6 -t Plasma/Applet -i hosts/kde/plasmoid`, using `-u` if it's already installed
  - print: "Right-click panel → Add Widgets → search 'Timer Bar'"

## Implementation steps
1. `mkdir specs` and copy this plan to `specs/PLAN.md`.
2. Write `bin/timer-bar`: config, platform helpers, state read/write, actions, tick, `render swiftbar`, `render json`.
3. Write `hosts/swiftbar/timer-bar.1s.sh`.
4. Write the plasmoid (`metadata.json`, `main.qml`).
5. Write `install.sh` and `README.md`.
6. Write `tests/smoke.sh`, run it, and run `shellcheck` on all scripts.
7. Install and test by hand on the Mac, then on the Plasma machine.

## Verification
- **Headless smoke test** (`tests/smoke.sh`, runs on both OSes): uses a temporary `TIMER_BAR_STATE_DIR`, `TIMER_BAR_QUIET=1`, and a fake clock via `TIMER_BAR_NOW`. It checks that:
  - with no state, it renders the red idle line (SwiftBar) and `"mode":"idle"` (JSON)
  - `start "x"` shows `🎯 x · 30:00`
  - `start "x" 45` shows `🎯 x · 45:00`, and the next plain `start` goes back to 30:00
  - `start "x" 0`, `start "x" abc` and `start "x" 601` are rejected and leave the state unchanged
  - moving the clock 30 min ahead switches to focus_done, and `notified=1` is set only once
  - break, then expiry, returns to idle
  - `done` during focus goes to focus_done with no notification, even if the clock later passes `end_epoch`
  - `done` from focus_done or break goes to idle, and does nothing when already idle
  - unknown commands (e.g. `skip`) exit with a usage error
  - a task containing `|`, `'`, `"` and `\` renders correctly in both formats, and the JSON output passes `python3 -m json.tool`
  - a long task is cut short in the title
- **macOS by hand** (`FOCUS_MIN=1 BREAK_MIN=1`):
  - Start in the menu bar → a dialog appears → the countdown ticks every second
  - the minutes dialog accepts 30 with Enter, or a custom value like 2
  - when time is up: one notification plus the Glass sound → ✅ state
  - start the break → it counts down → when it ends: a notification and sound → back to the red idle line
  - pressing Cancel in the dialog changes nothing
  - relaunching SwiftBar mid-session keeps the correct countdown
- **KDE by hand:**
  - after the install, the widget appears in Add Widgets
  - idle shows the red label
  - start from the popup with a task containing a `'` and 2 minutes → the countdown ticks
  - when time is up: a notify-send notification and sound → ✅ state with Break / New session / Done buttons
  - break flow, then back to red idle
  - restarting plasmashell (`systemctl --user restart plasma-plasmashell`) mid-session keeps the countdown
  - temporarily breaking the binary path shows the `⚠️ timer-bar error` state
