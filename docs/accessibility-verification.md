# Accessibility and NO_COLOR verification (release checklist)

This document satisfies **NFR-A1** (keyboard/shell-only operation), **NFR-A2** / **UX-DR12** (overdue cues not color-only; **NO_COLOR** runs stay plain text), and records optional **NFR-P1** / **NFR-P3** spot-checks. Repeat before each release; record results in the **Sign-off** table at the end.

**Environment:** Windows, PowerShell (or compatible shell). **Binary:** built `todo.exe` at repo root (`go build -o todo.exe .`).

---

## 1. Keyboard-only core flow (NFR-A1)

**Scope:** "Keyboard-only" means the **shell + executable**: type commands and flags; no pointing device required. The app does not present a GUI.

**Prerequisites:** Build `.\todo.exe`. Use an **isolated config** so you do not touch your real store (replace paths):

```powershell
$tmp = New-Item -ItemType Directory -Path ([System.IO.Path]::GetTempPath()) -Name ("todo-a11y-" + [guid]::NewGuid().ToString("n"))
$cfg = Join-Path $tmp "config.toml"
$store = Join-Path $tmp "tasks.json"
@"
autosave_interval_seconds = 0
[storage]
path = "$($store.Replace('\','\\'))"
"@ | Set-Content -Path $cfg -Encoding utf8
$exe = Join-Path (Get-Location) "todo.exe"
```

**Script (type or paste line by line; use Tab completion only if you already loaded it—optional):**

| Step | Command | Pass if |
|------|---------|---------|
| 1 | `& $exe --help` | Help prints; subcommands listed. |
| 2 | `& $exe --config $cfg add "verify keyboard flow" --complete-by 2099-01-01T00:00:00Z` | Success line on stdout with task id and timestamps. |
| 3 | `& $exe --config $cfg list` | Incomplete task listed; **STATUS** column visible; affordance `[ ] todo done <id>` present. |
| 4 | Note the `<id>` from the output above, then type: `& $exe --config $cfg done <id>` | `Marked task <id> done.` on stdout. |
| 5 | `& $exe --config $cfg completed` | Completed row appears with **[x]** / **DONE** semantics per help. |
| 6 | `& $exe list --help` and `& $exe completed --help` | Subcommand help reachable without mouse. |

**Pass:** All rows succeed without using a mouse.

---

## 2. NO_COLOR: plain text and no ANSI (NFR-A2, UX-DR12)

**Prerequisites:** This section requires a store with at least one **incomplete** task whose **complete-by** is **before now** (i.e. an overdue task). Use a fresh isolated config and store — do not reuse the Section 1 store (which has a far-future due date). Example setup:

```powershell
$tmp2 = New-Item -ItemType Directory -Path ([System.IO.Path]::GetTempPath()) -Name ("todo-nocolor-" + [guid]::NewGuid().ToString("n"))
$cfg2 = Join-Path $tmp2 "config.toml"
$store2 = Join-Path $tmp2 "tasks.json"
@"
autosave_interval_seconds = 0
[storage]
path = "$($store2.Replace('\','\\'))"
"@ | Set-Content -Path $cfg2 -Encoding utf8
& $exe --config $cfg2 add "overdue item" --complete-by 2000-01-01T00:00:00Z
```

Then set **`NO_COLOR`** to any non-empty value for the session:

```powershell
$env:NO_COLOR = "1"
```

| Step | Command | Pass if |
|------|---------|---------|
| A | `& $exe --config $cfg2 list --incomplete` | **STATUS** contains **`OVERDUE`** (plain text). |
| B | Same stdout | Output contains **no** escape bytes: `[char]0x1b` must not appear (search or `\| Format-Hex`). |
| C | `& $exe --config $cfg2 completed` | **stdout** has **no** `\x1b` bytes; completed rows use text labels (**DONE**, **[x]**) as in non-color mode. |

**Expected substrings (open list):** `OVERDUE`, `STATUS`, task **id** — align with `internal/format.DefaultListStatusOverdue` and table headers.

**Pass:** Rows A–C succeed; no ANSI in stdout for these commands.

Unset when done:

```powershell
Remove-Item env:NO_COLOR
```

---

## 3. Regression: automated guardrails

The following tests (non-exhaustive) back the bar above; run before release:

```powershell
go test ./...
go vet ./...
```

Notable cases: `cmd/list_test.go` — `TestList_NO_COLOR_StillPlainFOnBuffer`, `TestList_OverdueTask_ShowsOVERDUE`, `TestList_NO_COLOR_Overdue_ShowsOVERDUEInOutput`; `cmd/completed_test.go` — `TestCompleted_NO_COLOR_StillPlainFOnBuffer`; `internal/format/table_test.go` — overdue F/B+C render tests.

---

## 4. Optional performance spot-checks (NFR-P1, NFR-P3)

These are **documentation-only**; hardware and AV noise vary. Treat failures as **investigate / file issue**, not necessarily release blockers.

### NFR-P3 — cold start to first useful output (~2s P95 "feel")

Measure wall time for help (first line of output):

```powershell
Measure-Command { & $exe --help | Out-Null }
```

**Pass (informal):** Repeated runs on a developer-class Windows machine typically well under **2s**; if consistently higher, note **"not measured"** or **"slow environment"** in the sign-off table.

### NFR-P1 — interactive list + done (~1s P95 "feel" with ~500 tasks)

1. **Populate ~500 tasks** (example: loop `add` with distinct descriptions, or generate valid `tasks.json` with `schema_version` **1** and 500 tasks—must respect domain validation).
2. From an **interactive** terminal with **unset** `NO_COLOR`, run:

```powershell
Measure-Command { & $exe --config $cfg list | Out-Null }
Measure-Command { & $exe --config $cfg done <some-id> | Out-Null }
```

**Pass (informal):** Subjective **P95** under **1s** excluding cold OS/AV spikes; if variance is high, record **honest "not measured"** and still ship docs.

---

## 5. Interactive TUI checks (Epic 6 / Phase 2 — FR26–FR31, NFR-A2, NFR-A3)

These checks must be run manually on **Windows Terminal + PowerShell** (same environment as §1) once Epic 6 stories 6.1–6.7 are complete (Story 6.6 acceptance criteria).

**Prerequisites:** Same isolated config and store setup as §1; ensure the store has a mix of incomplete, overdue, and completed tasks.

```powershell
# Add one overdue and one future task if needed:
& $exe --config $cfg add "overdue TUI task" --complete-by 2000-01-01T00:00:00Z
& $exe --config $cfg add "open TUI task"    --complete-by 2099-01-01T00:00:00Z
```

### 5A. Basic TUI launch and navigation (FR26, FR27)

| Step | Action | Pass if |
|------|--------|---------|
| 1 | `& $exe --config $cfg tui` | Full-screen TUI opens; table with STATUS / ID / DESCRIPTION / CREATED / DUE columns visible. |
| 2 | Press ↑ / ↓ | Selected row moves; highlighted row changes. |
| 3 | Press PgDn / PgUp | View pages through tasks. |
| 4 | Press Home / End | Cursor jumps to first / last row. |
| 5 | Press `q` | TUI exits cleanly; previous terminal content restored (alt-screen). |

### 5B. Filter switching (FR29)

| Step | Key | Pass if |
|------|-----|---------|
| 1 | `i` | Header shows "Filter: Incomplete"; only incomplete tasks visible. |
| 2 | `c` | Header shows "Filter: Completed"; only completed tasks visible. |
| 3 | `o` | Header shows "Filter: Overdue"; only overdue incomplete tasks visible. |
| 4 | `a` | Header shows "Filter: All"; all tasks visible again. |

### 5C. Space-to-toggle (FR28)

| Step | Action | Pass if |
|------|--------|---------|
| 1 | Navigate to an incomplete row; press Space | STATUS changes to **DONE**; autosave runner marks dirty (no explicit store.Save in TUI). |
| 2 | Navigate to a completed row; press Space | STATUS reverts to **OPEN** or **OVERDUE** as appropriate. |
| 3 | Quit with `q`; run `& $exe --config $cfg list` | Toggled state persisted (autosave flushed on quit). |

### 5D. Help overlay (FR30)

| Step | Action | Pass if |
|------|--------|---------|
| 1 | Press `?` inside the TUI | Help overlay listing all key bindings appears. |
| 2 | Press `?` again | Returns to task list. |

### 5E. Reload from disk (FR30)

| Step | Action | Pass if |
|------|--------|---------|
| 1 | While TUI is open, in a separate shell add a task: `& $exe --config $cfg add "new task" --complete-by 2099-01-01T00:00:00Z` | - |
| 2 | Press `r` in TUI | Status bar shows "Reloaded N task(s)"; new task appears in list. |

### 5F. TTY guard (FR31, NFR-A3)

| Step | Command | Pass if |
|------|---------|---------|
| 1 | `& $exe --config $cfg tui \| Out-Null` | Process exits non-zero; stderr contains a message about TTY requirement; no TUI content on stdout. |

### 5G. NO_COLOR parity (NFR-A2, Story 6.6)

| Step | Command | Pass if |
|------|---------|---------|
| 1 | `$env:NO_COLOR = "1"; & $exe --config $cfg tui` | TUI renders with no ANSI escape sequences; STATUS labels (OPEN / OVERDUE / DONE) remain fully readable. |
| 2 | `Remove-Item env:NO_COLOR` | - |

### 5H. Performance spot-check (NFR-P1, NFR-P2, Story 6.7)

Use a synthetic 500-task fixture (see §4 instructions adapted for `todo tui`):

| Check | Pass if |
|-------|---------|
| Initial render (500 tasks) | Subjectively under 1 second from invocation to first frame (P95). |
| Autosave tick during session | No visible freeze of TUI render during a background save. |
| Cold start regression | `Measure-Command { & $exe --help \| Out-Null }` still well under 2s (NFR-P3). |

Record results in the sign-off table below.

---

## 6. Sign-off

| Date (UTC) | Version / git SHA | Keyboard script (§1) | NO_COLOR (§2) | go test / go vet | NFR-P1 / P3 notes |
|------------|-------------------|----------------------|-----------------|------------------|-------------------|
| | | Pass / Fail | Pass / Fail | Pass / Fail | Pass / Fail | e.g. measured / not measured |

**"Pass"** for §1: all table steps completed without mouse. **"Pass"** for §2: **OVERDUE** visible in text with `NO_COLOR=1`, and no `\x1b` in stdout for `list` / `completed` as tested. **"Pass"** for §5: all TUI checks 5A–G completed as documented.
