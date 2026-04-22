# Change Request — Interactive TUI Mode for `todo`

**Author:** prabath
**Date:** 2026-04-21
**Target skill:** `bmad-correct-course` (CC)
**Status:** Draft for CC intake (run in a fresh context window)
**Project:** simple-demo-app-for-bmad

---

## 1. One-line summary

Add an **interactive, full-screen TUI mode** to the `todo` CLI that lets the user **navigate the task list with arrow keys** and **toggle completion with the spacebar**, built on `github.com/charmbracelet/bubbletea` (with `bubbles` for widgets and `lipgloss` for styling).

## 2. What triggered this change

The current PRD (`_bmad-output/planning-artifacts/prd.md`, revised 2026-04-21) explicitly scopes the product to **non-interactive Cobra subcommands** (`add`, `list`, `done`, `delete`, `completed`, `purge`). Under **Product Scope → Vision (Future)** it calls out *"richer TUI"* as **out of scope** until a new phase is defined.

The user wants to open that phase now, while Epic 5 (CLI polish) is still wrapping up. Because this introduces a **new interaction model**, a **new runtime dependency**, a **new architectural surface** (event loop, render loop, focus/key state), and a **new accessibility/non-TTY contract**, it is a **scope change**, not an Epic 5 polish story. Hence: route through Correct Course before any PRD/architecture/sprint edits.

## 3. Proposed feature — user-visible behavior

### 3.1 Entry point

- New subcommand: `todo tui` (working name — CC may rename).
- Reuses the same config resolution, store path, exclusive file lock, and autosave runner as the existing commands.
- If stdout is **not** a TTY (`internal/format/tty.go` already detects this), `todo tui` exits non-zero with a clear stderr message — TUI is interactive-only by design.

### 3.2 Default screen

- Renders the **same task set the unified `list` command shows by default** (all tasks, both incomplete and completed), in a single scrollable table.
- Columns mirror the existing list output: STATUS, ID, DESCRIPTION, CREATED (IST), COMPLETE-BY (IST). NFR-A2 still applies — STATUS label remains authoritative; color is decoration only.

### 3.3 Key bindings (initial proposal)


| Key                  | Action                                                            |
| -------------------- | ----------------------------------------------------------------- |
| `↑` / `↓`            | Move row selection up / down                                      |
| `PgUp` / `PgDn`      | Page through long lists                                           |
| `Home` / `End`       | Jump to first / last row                                          |
| `Space`              | Toggle done / not-done on the selected row                        |
| `i` / `c` / `o`/ `a` | Filter to incomplete / completed / overdue / all                  |
| `r`                  | Reload from disk (re-run `store.Load`)                            |
| `?`                  | Toggle help overlay                                               |
| `q` / `Esc`          | Quit (graceful flush of dirty state via existing autosave runner) |


### 3.4 Persistence

- Toggling a row goes through the **same domain layer** that powers `cmd/done.go` (`internal/domain/complete.go`) and the same store (`internal/store/json_store.go`).
- Saves continue to be driven by the existing `internal/autosave/runner.go` (no parallel write path).
- On `q`, the TUI calls `autosave.Runner.Flush` (or equivalent) before releasing the lock — same shutdown discipline as `todo watch`.

## 4. Why now / value

- **User value:** "checkbox-like" mental model called out repeatedly in the PRD (FR12, Journey 1, Executive Summary "copy-pastable affordances") becomes literal — toggle with one keystroke instead of `todo done <id>`.
- **Learning value:** the original PRD frames this as a learning project (Section 1, "honest purpose"). A TUI epic exercises a meaningfully different Go skill — event loops, terminal raw mode, render diffing — without inventing a new domain.
- **Low blast radius:** the existing Cobra commands keep working unchanged; TUI is additive.

## 5. Scope

### 5.1 In scope (proposed v1 of TUI mode)

- New `todo tui` subcommand, single screen, the four filters above, space-to-toggle, quit/save-clean.
- `bubbletea` + `bubbles` (`list` and/or `table` widget, `help`, `key`) + `lipgloss`.
- Reuse of existing domain, store, lock, autosave, and timezone packages — **no duplication** of business rules.
- Tests on the **TUI Update function** (Bubble Tea's pure `(model, msg) → (model, cmd)` is unit-testable without a real terminal).

### 5.2 Explicitly out of scope (defer to a later phase)

- In-place **edit** of description / complete-by from inside the TUI.
- **Add** new task from inside the TUI (still goes through `todo add`).
- **Delete** from inside the TUI (FR25 still goes through `todo delete <id>` — keeps the destructive-action contract simple).
- Mouse support, theming/config, multi-pane layouts.
- Cross-platform polish beyond what `bubbletea` gives us on Windows Terminal / `cmd.exe` / PowerShell.

### 5.3 Open questions for CC to resolve

1. Does Space-to-toggle on a **completed** row **un-complete** it? Today the domain only models forward `Complete`; reversing it is a new domain rule.
2. Should the TUI honor `NO_COLOR` and `--no-color` parity with the existing list path?
3. Are we OK shipping `bubbletea` on Windows-only without first proving it under the same `gofrs/flock` exclusive lock + `internal/autosave` ticker we use today?
4. Is a new **Epic 6** the right shape, or should this slot into a new top-level "Phase 2" that itself contains TUI as Epic 6?

## 6. Impact analysis (what CC needs to update)

### 6.1 PRD (`_bmad-output/planning-artifacts/prd.md`)

- **Executive Summary:** add a sentence acknowledging the interactive mode alongside the non-interactive commands.
- **Product Scope → Growth Features (Post-MVP)** and **Vision (Future):** promote "richer TUI" out of "not specified" into an actual Phase-2 line item.
- **CLI Tool Specific Requirements → Interactivity:** today says *"Primary path is human-in-the-loop … v1 does not require a full scripting API"* — extend with TUI as a second supported interactivity tier.
- **Functional Requirements:** new FR26+ for TUI launch, navigation, toggle, filter, exit-with-flush. Re-confirm FR12's "completion affordance" now has two satisfying implementations (CLI affordance hint + TUI keystroke).
- **NFRs:**
  - **NFR-P1** P95 < 1s — must hold for TUI render on 500 tasks.
  - **NFR-P2** save pause < 500 ms — must hold inside the TUI loop (no UI freeze on autosave tick).
  - **NFR-A1** keyboard-first — naturally satisfied; reaffirm.
  - **NFR-A2** never-color-alone — must hold inside the TUI (STATUS labels render even without ANSI color).
  - New **NFR-A3 (proposed):** "Interactive TUI mode requires a TTY; non-TTY invocation fails fast with a clear stderr message and non-zero exit."

### 6.2 Architecture (`bmad-create-architecture` may need a delta doc)

- New package, e.g. `internal/tui/` containing model / update / view + a thin entry from `cmd/tui.go`.
- Lifecycle: who owns the `*flock.Flock` handle for the duration of the TUI session vs. the per-command pattern today.
- Interaction with `internal/autosave/runner.go`: the runner currently expects `ReplaceTasks` to mark dirty; the TUI's toggle path needs to call into it rather than `store.Save` directly (also referenced by 5-5 deferred-work item).
- Render performance budget vs. NFR-P1 for 500 tasks.
- Test strategy: pure-function `Update` tests; no real-terminal integration tests in CI (matches existing avoidance of brittle I/O tests in `project-context`).

### 6.3 Epics & Stories (`bmad-create-epics-and-stories`)

Suggested shape — CC may reshape:

- **Epic 6 — Interactive TUI mode**
  - 6.1 Add `bubbletea` / `bubbles` / `lipgloss` deps and a no-op `todo tui` subcommand wired through Cobra + config + lock.
  - 6.2 Read-only TUI: render unified list with arrow-key navigation, page/home/end, quit.
  - 6.3 Filter switching (`i` / `c` / `o` / `a`) reusing `internal/domain/visibility.go`.
  - 6.4 Space-to-toggle done/undone (introduces `Uncomplete` if confirmed in §5.3 Q1) routed through the autosave runner.
  - 6.5 Help overlay (`?`) + key-binding documentation; reload (`r`) from disk.
  - 6.6 TTY guard + `NO_COLOR` parity + Windows Terminal / PowerShell smoke checklist.
  - 6.7 Performance verification against NFR-P1/P2 with synthetic 500-task fixture.
  - Optional 6.x: docs update in `README.md` + `docs/accessibility-verification.md` extension for TUI.

### 6.4 Sprint plan (`bmad-sprint-planning`)

- **Pre-req cleanup:** Epic 5 stories `5-1`, `5-3`, `5-5`, `5-6` are still in `review`. Run `bmad-code-review` and land them before opening Epic 6, so the autosave-runner consistency pass (5-5) is settled — Epic 6 builds directly on that surface.
- After Epic 5 closes, regenerate sprint plan with Epic 6 stories above.

## 7. Constraints and non-negotiables (grounded in current code)

These are not up for negotiation in this change; CC should respect them:

- **Reuse, don't fork:** TUI mutations go through `internal/domain/`* and `internal/store/`*. No second write path.
- **Single writer stays single writer:** the `gofrs/flock` exclusive lock contract (FR23) holds inside the TUI session.
- **IST everywhere:** FR24 — TUI displays/serializes via `internal/timezone/ist.go` and `internal/format/time.go`.
- **STATUS over color:** NFR-A2 holds inside the TUI.
- **Autosave is the saver:** `internal/autosave/runner.go` is the only thing that calls `store.Save` during a long-running session (mirrors `cmd/watch.go`).
- **Cobra commands keep working unchanged:** existing tests in `cmd/*_test.go` must still pass after Epic 6.

## 8. Suggested change classification (for CC)

- **Type:** scope addition (new capability), not correction of existing behavior.
- **Magnitude:** new epic + PRD edits + architecture delta + new dependency. **Not** a sprint-plan-only change.
- **Risk class:** medium — new dep + terminal raw-mode + interaction with file lock and autosave ticker. Mitigated by reusing existing domain/store/autosave layers.
- **Reversibility:** high — `todo tui` is additive; can be feature-flagged or removed without touching existing commands.

## 9. Acceptance signals for the change proposal CC produces

The Correct Course output will be considered good if it:

1. Names the change "Interactive TUI mode" (or equivalent) and explicitly references this brief.
2. Lists the PRD sections to edit (matches §6.1 above) and queues `bmad-edit-prd`.
3. Decides whether `bmad-create-architecture` needs a full re-run or just a delta doc, and queues accordingly.
4. Confirms a new Epic 6 (or equivalent) and queues `bmad-create-epics-and-stories`.
5. Explicitly schedules the Epic 5 review cleanup (`bmad-code-review` on 5-1, 5-3, 5-5, 5-6) before Epic 6 dev work starts.
6. Resolves — or formally defers with a recorded answer — every open question in §5.3.

## 10. Reference inventory (read these if needed)

- PRD: `_bmad-output/planning-artifacts/prd.md`
- Project context: `_bmad-output/project-context.md`
- Sprint status: `_bmad-output/implementation-artifacts/sprint-status.yaml`
- Deferred items (esp. 5-5 autosave routing): `_bmad-output/implementation-artifacts/deferred-work.md`
- Existing list rendering: `cmd/list.go`, `internal/format/unified_list.go`, `internal/format/table.go`
- Existing complete path: `cmd/done.go`, `internal/domain/complete.go`
- Persistence + lock + autosave: `internal/store/json_store.go`, `internal/store/lock.go`, `internal/autosave/runner.go`, `cmd/watch.go`
- TTY detection: `internal/format/tty.go`
- Module manifest: `go.mod` (current deps: cobra, viper, gofrs/flock, x/term)