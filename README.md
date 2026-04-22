# todo

A personal task list for the command line. Two ways to use it:

- **Commands** — `add`, `list`, `done`, `delete`, and friends for quick one-liners and scripts.
- **Interactive TUI** — `todo tui` opens a full-screen task browser you control with the keyboard.

---

## Prerequisites

- **Go 1.26+**

---

## Build

```powershell
go build -o todo.exe .
```

---

## Quick start

```powershell
todo add "Buy milk" --complete-by 2026-04-25T17:00:00+05:30
todo add "Fix the bug" --complete-by EOB

todo list          # all tasks
todo list -i       # incomplete only
todo list -o       # overdue only
todo list -c       # completed only

todo done <id>
todo delete <id>

todo tui           # interactive browser (requires a real terminal)
```

---

## Commands

### `add` — create a task

```powershell
todo add "<description>" --complete-by <deadline>
```

`--complete-by` is required. Accepted formats:

| Value | Meaning |
|---|---|
| `2026-04-25T17:00:00Z` | RFC 3339 timestamp (UTC) |
| `2026-04-25T22:30:00+05:30` | RFC 3339 with explicit offset |
| `EOB` | Today at 17:00 IST (India Standard Time) |

Quote multi-word descriptions in PowerShell. Dates without a time (`2026-04-25`) and natural-language values (`tomorrow`) are not accepted.

---

### `list` — view tasks

```powershell
todo list        # all tasks
todo list -i     # incomplete only
todo list -c     # completed only
todo list -o     # overdue incomplete only
```

Each row shows: **ID · STATUS · done/incomplete marker · created · due · description**

STATUS is always shown as text (`OPEN`, `OVERDUE`, or `DONE`). On a color terminal, overdue rows appear red and completed rows green — color is decorative and never the only signal. When output is piped or `NO_COLOR` is set, plain tab-separated text is used instead.

The marker column on open tasks shows `[ ] todo done <id>` — copy-paste it to mark that task done.

Only one of `-i`, `-c`, or `-o` can be used at a time.

---

### `done` — mark a task completed

```powershell
todo done <id>
```

Marks the task done and saves. Exits with an error if the id is not found or the task is already completed.

---

### `delete` — remove a task

```powershell
todo delete <id>
```

Permanently removes the task. No confirmation prompt — see `purge` if you want to remove everything with a confirmation step.

---

### `completed` — view completed tasks

```powershell
todo completed
```

Same as `todo list -c`.

---

### `purge` — delete all tasks

```powershell
todo purge          # prompts [y/N] in a terminal
todo purge --force  # skips the prompt (for scripts)
```

Removes every task. This cannot be undone from the tool.

- In a terminal you get a `[y/N]` prompt — press Enter or `n` to cancel with no change.
- In a script or pipe, `--force` is required; without it the command refuses and exits with an error.
- An already-empty task list exits cleanly with no change.

---

### `watch` — run autosave in the background

```powershell
todo watch
```

Runs in the foreground until **Ctrl+C**, periodically saving any in-memory changes to disk. Useful when you want a persistent background process keeping the file up to date. The save interval comes from `autosave_interval_seconds` in your config (set to `0` to disable the timer while keeping the process running).

---

### `config` — show resolved settings

```powershell
todo config              # show config file path and storage path
todo config --check-store  # also verify the task file is valid
```

Prints the paths that todo is actually using after loading config. `--check-store` reads the task file and exits with an error if it is corrupt or unreadable.

---

### `tui` — interactive task browser

See the [Interactive TUI](#interactive-tui) section below.

---

### `version` — show version

```powershell
todo version
```

---

## Interactive TUI

```powershell
todo tui
```

Opens a full-screen task browser. Shows all tasks by default; use filter keys to narrow the view.

> **Requires a real terminal.** Running `todo tui` piped or redirected prints an error and exits — no partial output is written to the pipe.

### Keys

| Key | What it does |
|-----|---|
| ↑ / ↓ | Move up / down |
| PgUp / PgDn | Page up / down |
| Home / End | Jump to first / last row |
| **Space** | Toggle selected task: done ↔ incomplete |
| **a** | Show all tasks |
| **i** | Show incomplete tasks |
| **c** | Show completed tasks |
| **o** | Show overdue tasks |
| **r** | Reload from disk |
| **?** | Show / hide key-binding help |
| **q / Esc** | Save and quit |

Press **?** at any time inside the TUI to see the key-binding overlay.

### Colors and accessibility

Set `NO_COLOR=1` to turn off colors. Status labels (`OPEN`, `OVERDUE`, `DONE`) are always shown as text — color is never the only way to tell statuses apart.

### Saving

Changes you make (toggling tasks) are saved automatically in the background. Quitting with **q**, **Esc**, or **Ctrl+C** always flushes any unsaved changes before the window closes.

---

## Configuration

Todo reads a TOML config file. The default location is `%AppData%\todo\config.toml` on Windows.

```powershell
todo config              # see the paths currently in use
todo --config C:\path\to\config.toml list   # override for one command
```

Minimal `config.toml`:

```toml
autosave_interval_seconds = 60

[storage]
path = "C:\\Users\\You\\AppData\\Local\\todo\\tasks.json"
```

Storage path must be absolute. Set `autosave_interval_seconds = 0` to disable periodic autosave (applies to `todo watch` and `todo tui`).

---

## Running two instances at the same time

Only one `todo` command can write to the task file at a time. If a second command runs while a write is in progress, it exits immediately with an error — it does not wait. This includes `todo tui`, which holds the write lock for the whole session.

---

## Errors

- **Errors go to stderr; results go to stdout.** Exit code 0 means success.
- If the task file is missing, todo treats it as an empty list — not an error.
- If the task file is corrupt or unreadable, you get an error with the file path and a hint.
- `todo tui` and `todo watch` retry recoverable save errors automatically. After five failures in a row they exit with an error.

---

## PowerShell tab completion

```powershell
# Load for this session
Invoke-Expression (.\todo.exe completion powershell | Out-String)

# Persist across sessions — add the line above to your $PROFILE, or run:
.\scripts\load-completion.ps1
```

After loading, press **Tab** after `todo` to see available subcommands. Tab completion is not supported in `cmd.exe`.

---

## Tests

```powershell
go test ./...
go vet ./...
```

---

## Accessibility checklist

[docs/accessibility-verification.md](docs/accessibility-verification.md) covers keyboard-only workflows, `NO_COLOR` behavior, and TUI-specific checks.
