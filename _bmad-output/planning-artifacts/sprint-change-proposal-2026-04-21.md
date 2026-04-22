# Sprint Change Proposal — Interactive TUI Mode (Epic 6)

**Workflow:** `bmad-correct-course`
**Author:** prabath (via Correct Course agent)
**Date:** 2026-04-21
**Change Request:** `_bmad-output/planning-artifacts/change-request-interactive-tui-mode.md`
**Change Name:** Interactive TUI mode (`todo tui`)
**Scope Classification:** Major — new Epic + PRD edits + architecture delta + new dependency
**Risk Class:** Medium — mitigated by reuse of existing domain/store/autosave surfaces

---

## Section 1 — Issue Summary

### Triggering event

The current PRD (revised 2026-04-21) caps Phase 1 scope at **non-interactive Cobra subcommands** and explicitly places "richer TUI" in **Vision (Future) / out of scope**. The user wants to open that phase now—while Epic 5 (CLI polish) is still wrapping up—by adding a full-screen interactive TUI built on `charmbracelet/bubbletea`.

### Why this is a Correct Course event, not an Epic 5 polish story

- Introduces a **new interaction model** (event loop, render loop, key/focus state, raw-terminal mode).
- Introduces **three new runtime dependencies** (`bubbletea`, `bubbles`, `lipgloss`).
- Introduces a **new architectural surface** (`internal/tui/`) and changes the lifecycle contract for `flock` and the autosave runner.
- Introduces a **new NFR** (non-TTY guard, NFR-A3 proposed).
- Touches the **PRD product scope boundary** directly—this requires an explicit scope-change decision, not a story-level addition.

### Resolved open questions (§5.3 of the change request)


| #   | Question                                                                   | Decision                                                                                                                                                                                                    | Rationale                                                                                                                                                                                                                                                           |
| --- | -------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Q1  | Does Space-to-toggle on a **completed** row un-complete it?                | **Yes — introduce `Uncomplete` domain function.**                                                                                                                                                           | The "checkbox-like" mental model (PRD Executive Summary, FR12) requires bidirectionality. A completed row that you cannot un-complete in the TUI is confusing. Story 6.4 owns this domain addition; existing `done` command behavior is unchanged.                  |
| Q2  | Should the TUI honor `NO_COLOR` and `--no-color`?                          | **Yes.**                                                                                                                                                                                                    | `lipgloss` natively respects `NO_COLOR` via `termenv`. Story 6.6 verifies this and extends `docs/accessibility-verification.md`. NFR-A2 must hold inside the TUI.                                                                                                   |
| Q3  | Is Windows (`gofrs/flock` + autosave ticker) safe before building further? | **Prove it in Story 6.1 before moving to 6.2.** Story 6.1 acceptance criteria require a working lock+autosave smoke test with the no-op `tui` subcommand on Windows before further TUI stories are started. | Risk is real; early proof reduces blast radius.                                                                                                                                                                                                                     |
| Q4  | New Epic 6, or Phase 2 containing Epic 6?                                  | **Epic 6 in the same phase.**                                                                                                                                                                               | Adding a Phase 2 wrapper would create bureaucratic overhead with no benefit for a solo learning project. The PRD's "Phase 2 (Post-MVP): not defined" section becomes the landing zone for anything beyond Epic 6. Epic 6 is the first defined post-MVP deliverable. |


---

## Section 2 — Impact Analysis

### Epic impact


| Epic                    | Impact                                                                                                                                                                             |
| ----------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Epic 1 (Foundation)     | None — store/lock/autosave are reused as-is                                                                                                                                        |
| Epic 2 (Capture)        | None — add command unchanged                                                                                                                                                       |
| Epic 3 (Triage/list)    | None — list command unchanged; TUI reuses domain filters from `internal/domain/visibility.go`                                                                                      |
| Epic 4 (Completed view) | None — completed command unchanged                                                                                                                                                 |
| Epic 5 (Polish)         | **Pre-req**: stories 5-1, 5-3, 5-5, 5-6 are in `review` and must close before Epic 6 dev starts. Story 5-5 (autosave routing consistency) is specifically load-bearing for Epic 6. |
| **Epic 6 (NEW)**        | Full new epic — 7 stories defined in Section 4                                                                                                                                     |


### Story impact

- **5-5 (mutation feedback consistency pass):** The deferred-work item noting that `internal/autosave/runner.go` bypasses `cmd/storeerr.go` must be resolved in this story before Epic 6 can safely build a second TUI call-site on the runner. This is why the change request calls it out as a gate.
- **No existing stories change their acceptance criteria.** Epic 6 is purely additive.

### Artifact conflicts


| Artifact             | Conflict type                                                       | Resolution                                                      |
| -------------------- | ------------------------------------------------------------------- | --------------------------------------------------------------- |
| `prd.md`             | Scope boundary violation — "richer TUI" is currently "out of scope" | PRD edits in Section 3 below                                    |
| `architecture.md`    | Missing `internal/tui/` package, missing TUI lifecycle contract     | Architecture delta in Section 3 below (delta doc, not a re-run) |
| `epics.md`           | Missing Epic 6                                                      | New epic in Section 4 below                                     |
| `sprint-status.yaml` | No Epic 6 entries                                                   | Updated sprint plan in Section 5 below                          |


### Technical impact

- **New Go module dependencies:** `github.com/charmbracelet/bubbletea`, `github.com/charmbracelet/bubbles`, `github.com/charmbracelet/lipgloss`. These are stable, widely used, and Windows Terminal / PowerShell compatible for the features used.
- **New domain function:** `Uncomplete(t Task) Task` in `internal/domain/complete.go` (or a new `internal/domain/uncomplete.go`).
- **New package:** `internal/tui/` (model, update, view, keys).
- **New command file:** `cmd/tui.go`.
- **Lock lifecycle change:** `*flock.Flock` held for the duration of the TUI session (same pattern as `cmd/watch.go`), not released per-keystroke. Documented in architecture delta.
- **Autosave interaction:** TUI mutations call `autosave.Runner.ReplaceTasks` (identical to the watch path) — no second write path. TUI `q`/`Esc` calls `autosave.Runner.Flush` before releasing the lock.
- **No changes to existing `cmd/*_test.go`** — Epic 6 adds new tests only.

---

## Section 3 — Detailed Change Proposals

### 3A — PRD Edits (`prd.md`)

> Handoff: queue `bmad-edit-prd` with this section as input. All edits are additive; no existing FR is removed. The PRD revision date should update to 2026-04-21.

---

**3A-1 — Executive Summary: acknowledge interactive mode**

SECTION: Executive Summary (second paragraph, starting "The app persists…")

OLD (last two sentences of the first paragraph block):

```
… and **durable persistence with periodic saves** plus **clear success/error feedback**—so the exercise produces software you can **actually trust for your own list**, not a throwaway demo.
```

NEW (add one sentence immediately after):

```
… and **durable persistence with periodic saves** plus **clear success/error feedback**—so the exercise produces software you can **actually trust for your own list**, not a throwaway demo. A **Phase 2** interactive **TUI mode** (`todo tui`) adds a full-screen keyboard-driven view alongside the non-interactive subcommands, built on `charmbracelet/bubbletea`; the non-interactive commands remain the primary interface and are unchanged.
```

RATIONALE: The Executive Summary must not contradict the scope. Adding TUI without updating the summary creates a gap between the summary's implied "non-interactive only" framing and the actual product.

---

**3A-2 — Product Scope → Growth Features (Post-MVP): define Phase 2**

SECTION: Product Scope → Growth Features (Post-MVP)

OLD:

```
- **Not specified for this release.** Scope is **MVP-only** until you explicitly add follow-on goals.
```

NEW:

```
- **Phase 2 — Interactive TUI mode:** `todo tui` subcommand providing a full-screen scrollable task list with arrow-key navigation, space-to-toggle completion (including un-complete), filter switching, and clean-exit flush — built on `charmbracelet/bubbletea` + `bubbles` + `lipgloss`. Reuses existing domain, store, lock, and autosave surfaces. Defined in Epic 6.
- **Further post-Phase-2 work:** Not specified. Scope is Phase 2 until you explicitly add follow-on goals.
```

RATIONALE: Converts the previously empty post-MVP section into an explicit Phase 2 line item, directly satisfying acceptance signal #2 of the change request.

---

**3A-3 — Product Scope → Vision (Future): remove "richer TUI" from the out-of-scope list**

SECTION: Product Scope → Vision (Future)

OLD:

```
- **Open.** Possible later directions (e.g. sync, richer TUI, categories) are **out of scope** until you define a new phase.
```

NEW:

```
- **Open.** Possible later directions beyond Phase 2 (e.g. sync, categories, multi-pane TUI layouts, mouse support, in-TUI add/edit/delete) are **out of scope** until you define a new phase. The Phase 2 TUI (`todo tui`, Epic 6) is now defined and in scope.
```

RATIONALE: "Richer TUI" was the placeholder for this feature. Now that Phase 2 is defined, the Vision section should no longer list TUI as entirely deferred.

---

**3A-4 — CLI Tool Specific Requirements → Interactivity: add TUI as second tier**

SECTION: CLI Tool Specific Requirements → Technical Architecture Considerations → Interactivity

OLD:

```
- **Interactivity:** **Primary** path is **human-in-the-loop** (list + **checkbox-like** completion affordance). **Limited** non-interactive use may exist later; **v1** does not require a full **scripting API**, but commands should be **invokable** from a shell with **predictable exit behavior** where feasible (see **Scripting Support**).
```

NEW:

```
- **Interactivity:** Two supported interactivity tiers:
  1. **Non-interactive subcommands (Phase 1 / primary):** `add`, `list`, `done`, `delete`, `completed`, `purge` — human-in-the-loop with **checkbox-like** completion affordance per FR12; predictable exit behavior for scripting.
  2. **Interactive TUI (Phase 2):** `todo tui` — full-screen raw-terminal mode, arrow-key navigation, space-to-toggle, filter switching. Requires a TTY; non-TTY invocation exits non-zero with a clear stderr message (NFR-A3). Phase 1 commands remain unchanged and continue to work without a TTY.
```

RATIONALE: The PRD currently implies a single interactivity tier. The TUI is a distinct tier with different terminal requirements.

---

**3A-5 — Functional Requirements: add FR26–FR31 for TUI**

SECTION: Functional Requirements — new subsection after FR25

NEW (add entire subsection):

```markdown
### Interactive TUI mode (Phase 2)

- **FR26:** The user can launch a full-screen interactive TUI with `todo tui`; the TUI renders the same unified task set that `list` (no flags) shows by default.
- **FR27:** Inside the TUI, the user can navigate the task list with arrow keys (↑/↓), page keys (PgUp/PgDn), and Home/End; the selected row is visually indicated.
- **FR28:** Inside the TUI, the user can toggle a task's completion state (incomplete → done, done → incomplete) by pressing Space on the selected row; the toggle is persisted via the existing domain and autosave layers (no second write path).
- **FR29:** Inside the TUI, the user can filter the visible list to: all tasks (`a`), incomplete only (`i`), completed only (`c`), overdue incomplete only (`o`), matching the semantics of `list` filter flags.
- **FR30:** Inside the TUI, the user can reload the task list from disk (`r`) and toggle a help overlay (`?`) listing key bindings; quit with `q` or `Esc` flushes any pending autosave and releases the store lock before exit.
- **FR31:** If `todo tui` is invoked when stdout is not a TTY, the process exits non-zero with a clear message on stderr explaining that TUI mode requires an interactive terminal.
```

RATIONALE: Provides a traceable FR contract for Epic 6 stories, consistent with how FR1–FR25 govern Epics 1–5.

---

**3A-6 — Non-Functional Requirements: extend NFR-P1, NFR-P2, NFR-A1, NFR-A2; add NFR-A3**

SECTION: Non-Functional Requirements

**NFR-P1** — append:

```
This budget extends to the TUI render path: initial render and each keystroke-driven re-render of up to 500 tasks must complete within the same 1-second P95 budget.
```

**NFR-P2** — append:

```
Inside the TUI session, the autosave ticker must not freeze the render loop for more than 500 ms at P95 (same bound as the non-interactive path).
```

**NFR-A1** — append:

```
The TUI mode is keyboard-first by design; all navigation and mutation use named key bindings documented in the help overlay (FR30).
```

**NFR-A2** — append:

```
NFR-A2 holds inside the TUI: STATUS labels (OPEN / OVERDUE / DONE) render as text on every visible row; lipgloss color is decoration only and must never be the sole overdue signal.
```

**NEW NFR-A3** — add after NFR-A2:

```
- **NFR-A3 (TUI TTY guard):** `todo tui` invoked when stdout is not a TTY (e.g., piped, redirected, or a dumb terminal) exits with a non-zero code and writes a clear explanation to stderr. No partial TUI output is emitted to stdout in this case.
```

RATIONALE: NFR-A3 is a new contract without precedent in Phase 1. The NFR-P1/P2 and NFR-A1/A2 extensions ensure existing commitments apply inside the new mode.

---

### 3B — Architecture Delta

> Handoff: **do not re-run `bmad-create-architecture`**. Instead, append the following delta section to `architecture.md` under a new top-level heading. The base architecture document remains the source of truth for Epics 1–5.

---

**Append to `architecture.md`:**

```markdown
---

## Architecture Delta — Epic 6: Interactive TUI Mode (2026-04-21)

This section extends the base architecture for `internal/tui/` and the `todo tui` subcommand. All base architecture decisions (domain purity, store-only I/O, shared formatter, stdout/stderr contract) continue to apply for Epics 1–5. The TUI surface adds the following.

### New dependency set

| Package | Version guidance | Role |
|---|---|---|
| `github.com/charmbracelet/bubbletea` | latest stable (v1.x) | Event loop, raw terminal, Model/Update/View |
| `github.com/charmbracelet/bubbles` | latest stable | `list`/`table` widget, `key`, `help` |
| `github.com/charmbracelet/lipgloss` | latest stable | Declarative style (colors, borders) |

Add via `go get` during Story 6.1. All three are compatible with Windows Terminal / PowerShell for the feature subset used (navigation, text color, no mouse, no sixel graphics).

### New packages and files

```text
cmd/
  tui.go              # Cobra RunE: TTY guard → acquire lock → start autosave runner → Start bubbletea

internal/
  tui/
    model.go          # TUI model struct: task list, cursor, filter, dirty flag
    update.go         # Pure (model, tea.Msg) → (model, tea.Cmd); no I/O
    view.go           # Pure model → string; uses lipgloss for styling
    keys.go           # tea.KeyMap definition (shared between update and help bubble)
    model_test.go     # Unit tests on Update and filter transitions — no real terminal
  domain/
    uncomplete.go     # Uncomplete(t Task) Task — new domain function (Story 6.4)
    uncomplete_test.go
```

### Lock lifecycle (TUI session)

Phase 1 commands hold the `*flock.Flock` handle for the duration of a single `RunE` call (acquire → load → mutate → save → release). The TUI session is long-running, identical to `cmd/watch.go`:

```
cmd/tui.go RunE:
  1. Resolve config
  2. Acquire exclusive lock (gofrs/flock) → hold for session duration
  3. store.Load → []domain.Task
  4. Start autosave.Runner (same as cmd/watch.go)
  5. bubbletea.NewProgram(model).Run()   ← blocks until q/Esc
  6. autosave.Runner.Flush() + cancel runner
  7. Release lock
  8. Exit 0
```

The lock is **never released and re-acquired per keystroke**. This is safe because `todo tui` is the only writer during the session (single-writer contract, FR23). A second `todo` invocation that attempts to acquire the lock will see the standard contention error from `internal/store/lock.go`.

### Autosave interaction

Space-to-toggle (FR28) calls the domain layer (`domain.Complete` or `domain.Uncomplete`) then calls `autosave.Runner.ReplaceTasks(tasks)` — identical to the path that `cmd/watch.go` would use after mutation. The autosave ticker drives the periodic write; `Runner.Flush` on quit ensures no dirty state is abandoned. `store.Save` is never called directly from `internal/tui/`.

### TTY guard

`cmd/tui.go` checks `internal/format/tty.IsTerminal(os.Stdout)` before starting `bubbletea`. If false: print to stderr, exit non-zero (NFR-A3, FR31).

### NO_COLOR / lipgloss

`lipgloss` reads `NO_COLOR` and `COLORTERM` automatically via `termenv`. Story 6.6 adds an explicit smoke test asserting that running with `NO_COLOR=1` produces output with STATUS labels present and no ANSI escape sequences.

### Performance budget (NFR-P1/P2)

- **Initial render:** load ≤ O(n) tasks into a `bubbles/list` or `bubbles/table` model; render is a string diff (bubbletea's renderer). Expected well within 1 s for 500 tasks on a developer-class machine.
- **Keystroke latency:** pure `Update` function with no I/O; re-render is a diff patch. Negligible.
- **Autosave tick:** Runner runs in a separate goroutine; tick is a background write. The render loop is not blocked. Bounded by same NFR-P2 <500 ms guarantee.
- **Story 6.7** provides a synthetic 500-task fixture performance check to formally validate these budgets before the epic is marked done.

### Test strategy

- `**internal/tui/model_test.go`:** Table-driven unit tests on `Update(model, msg) → model`. Send synthetic `tea.KeyMsg` values (e.g. `tea.Key{Type: tea.KeySpace}`) and assert model state (cursor position, task completion flag, filter). No real terminal, no bubbletea `Program`. This matches the project's established pattern of testing business rules without terminal I/O.
- **No real-terminal integration tests in CI** — consistent with the existing avoidance of brittle I/O tests noted in `project-context.md`.
- **Windows smoke:** Story 6.6 acceptance criteria include a manual checklist run on Windows Terminal + PowerShell (same as `docs/accessibility-verification.md` pattern from Story 5.6).

### Architectural constraints (non-negotiable)

These constraints from Section 7 of the change request are codified here as architecture rules:

1. **Reuse, don't fork:** All mutations in TUI go through `internal/domain/` functions and `autosave.Runner.ReplaceTasks`. No direct `store.Save` from `internal/tui/`.
2. **Single writer stays single writer:** `*flock.Flock` held for the duration of the session; same contract as `cmd/watch.go`.
3. **IST everywhere:** `internal/tui/view.go` displays times via `internal/format/time.go` and `internal/timezone/ist.go`.
4. **STATUS over color:** `internal/tui/view.go` renders STATUS text (OPEN/OVERDUE/DONE) unconditionally; lipgloss color is additive.
5. **Autosave is the saver:** `autosave.Runner` is the only path that calls `store.Save` during a TUI session.
6. **Cobra commands keep working:** Existing `cmd/*_test.go` must pass after Epic 6; `cmd/tui.go` is additive only.

```

---

### 3C — Open Questions Resolution Record

All four open questions from §5.3 of the change request have been resolved (see Section 1, "Resolved open questions"). No questions are formally deferred.

---

## Section 4 — Epic 6: Interactive TUI Mode

> Handoff: queue `bmad-create-epics-and-stories` to generate individual story files from this epic definition. Use this section as input verbatim.

---

### Epic 6: Interactive TUI mode — `todo tui`

Users can launch a full-screen, keyboard-driven TUI that shows the unified task list, lets them navigate with arrow keys, toggle completion with Space (both directions), filter views, and quit cleanly — reusing all existing domain, store, lock, and autosave infrastructure without any duplication of business rules.

**FRs covered:** FR26, FR27, FR28, FR29, FR30, FR31
**NFRs touched:** NFR-P1 (TUI render budget), NFR-P2 (autosave inside TUI), NFR-A1 (keyboard-first), NFR-A2 (STATUS-over-color inside TUI), NFR-A3 (new — TTY guard)
**New dependencies:** `charmbracelet/bubbletea`, `charmbracelet/bubbles`, `charmbracelet/lipgloss`
**New domain function:** `domain.Uncomplete` (Story 6.4)

---

#### Story 6.1: Add bubbletea/bubbles/lipgloss deps and wire no-op `todo tui` subcommand

As a **solo user**,
I want **`todo tui` to exist as a valid subcommand that acquires the store lock and starts the autosave runner before exiting cleanly**,
So that **the scaffolding and Windows-specific wiring (flock + bubbletea lifecycle) is proven safe before any TUI UI is built (FR31 — TTY guard; NFR-A3)**.

**Acceptance Criteria:**

**Given** Windows Terminal / PowerShell  
**When** the user runs `todo tui`  
**Then** the process acquires the exclusive store lock, creates an autosave runner, immediately flushes and releases the lock, and exits **0** with a placeholder message  
**And** `go get` adds `bubbletea`, `bubbles`, and `lipgloss` to `go.mod` / `go.sum`  
**And** `todo tui` when stdout is **not** a TTY (e.g. piped to `Out-Null`) exits **non-zero** and prints a clear stderr message (FR31, NFR-A3)  
**And** all existing `cmd/*_test.go` and `internal/**_test.go` still pass.

**Dev notes:** TTY guard uses `internal/format/tty.IsTerminal(os.Stdout)`. Lock + autosave lifecycle follows `cmd/watch.go` exactly.

---

#### Story 6.2: Read-only TUI — render unified list with arrow-key navigation and quit

As a **solo user**,
I want **a full-screen scrollable table of all tasks (STATUS, ID, DESCRIPTION, CREATED IST, COMPLETE-BY IST) that I can navigate with arrow keys and quit cleanly**,
So that **I can scan my task list interactively without typing a command (FR26, FR27, FR30)**.

**Acceptance Criteria:**

**Given** a populated task store and a TTY  
**When** the user runs `todo tui`  
**Then** a full-screen bubbletea program launches showing all tasks (complete and incomplete) in a scrollable table with columns STATUS, ID, DESCRIPTION, CREATED (IST), COMPLETE-BY (IST)  
**And** ↑/↓ move row selection; PgUp/PgDn page through; Home/End jump to first/last  
**And** `q` / `Esc` flushes the autosave runner and releases the lock before exit (FR30)  
**And** STATUS labels (OPEN / OVERDUE / DONE) are always present in text (NFR-A2); lipgloss color is additive  
**And** `internal/tui/update_test.go` tests cover cursor movement and quit-message handling via synthetic key messages without a real terminal.

**Dev notes:** Use `bubbles/table` or `bubbles/list` for the scrollable widget. View delegates time formatting to `internal/format/time.go`.

---

#### Story 6.3: Filter switching — `i` / `c` / `o` / `a` keys reuse domain visibility layer

As a **solo user**,
I want **to filter the TUI list to incomplete / completed / overdue / all tasks with a single keypress**,
So that **I get the same focused views as `list -i / -c / -o` without leaving the TUI (FR29)**.

**Acceptance Criteria:**

**Given** the TUI is running with a mixed task list  
**When** the user presses `i` / `c` / `o` / `a`  
**Then** the visible rows change to match the semantics of `list --incomplete` / `list --completed` / `list --overdue` / `list` (all) respectively  
**And** the active filter is indicated in the status bar or header line  
**And** filter logic delegates to `internal/domain/visibility.go` functions (no duplicated filtering logic in `internal/tui/`)  
**And** unit tests in `internal/tui/update_test.go` cover all four filter transitions.

---

#### Story 6.4: Space-to-toggle done/undone routed through autosave runner

As a **solo user**,
I want **to toggle a task between done and not-done by pressing Space on the selected row**,
So that **I can complete (and un-complete) tasks without leaving the TUI (FR28)**.

**Acceptance Criteria:**

**Given** the TUI is running  
**When** the user presses Space on an **incomplete** row  
**Then** the task is marked complete via `domain.Complete`, `autosave.Runner.ReplaceTasks` is called, and the row STATUS updates to **DONE** in the next render  
**When** the user presses Space on a **completed** row  
**Then** the task is marked incomplete via the new `domain.Uncomplete` function, `autosave.Runner.ReplaceTasks` is called, and the row STATUS reverts to **OPEN** or **OVERDUE** as appropriate  
**And** `internal/domain/uncomplete.go` contains `Uncomplete(t Task) Task` with unit tests  
**And** no `store.Save` call is made directly from `internal/tui/`; the autosave runner owns persistence  
**And** existing `cmd/done.go` and `internal/domain/complete.go` are unchanged.

---

#### Story 6.5: Help overlay (`?`) and reload from disk (`r`)

As a **solo user**,
I want **a toggleable help overlay showing all key bindings and a reload key to refresh the list from disk**,
So that **I can discover the TUI bindings without leaving the terminal and pick up external changes (FR30)**.

**Acceptance Criteria:**

**Given** the TUI is running  
**When** the user presses `?`  
**Then** a help overlay appears listing all key bindings (↑↓ PgUp PgDn Home End Space i c o a r ? q/Esc); pressing `?` again dismisses it  
**When** the user presses `r`  
**Then** `store.Load` is called, the in-memory task list is replaced, and `autosave.Runner.ReplaceTasks` is called with the freshly loaded tasks  
**And** the `bubbles/help` component is used for the overlay (reuse existing bubbles dep from 6.1)  
**And** key bindings are defined once in `internal/tui/keys.go` and referenced by both `update.go` and the help overlay.

---

#### Story 6.6: TTY guard + NO_COLOR parity + Windows Terminal / PowerShell smoke checklist

As a **solo user**,
I want **the TUI to respect `NO_COLOR`, fail fast without a TTY, and be verified working on Windows Terminal + PowerShell**,
So that **NFR-A2, NFR-A3, and the Windows compatibility contract are formally met before Epic 6 closes**.

**Acceptance Criteria:**

**Given** `NO_COLOR=1` is set in the environment  
**When** the user runs `todo tui`  
**Then** the TUI renders with no ANSI escape sequences and STATUS labels remain fully readable (NFR-A2)  
**And** `$env:NO_COLOR=1; todo tui` on Windows Terminal produces the same result  
**Given** stdout is redirected (not a TTY)  
**When** the user runs `todo tui | Out-Null`  
**Then** the process exits non-zero with a clear stderr message and no TUI output on stdout (FR31, NFR-A3)  
**And** a checklist entry is added to `docs/accessibility-verification.md` (or equivalent) documenting the TUI-specific checks  
**And** the checklist is checked by a manual run on Windows Terminal + PowerShell.

---

#### Story 6.7: Performance verification against NFR-P1/P2 with synthetic 500-task fixture

As a **solo user**,
I want **the TUI's render and autosave paths formally spot-checked against the NFR-P1 (<1s) and NFR-P2 (<500ms) budgets with a 500-task store**,
So that **Epic 6 closes with the same performance confidence bar Epic 5 set for the non-interactive path**.

**Acceptance Criteria:**

**Given** a synthetic JSON store fixture with 500 tasks (mix of complete/incomplete/overdue, generated by a test helper or script)  
**When** `todo tui` is launched on a developer-class Windows machine  
**Then** the initial render (time from process start to first stable frame) is observable to be **under 1 second** at P95 (NFR-P1)  
**And** the autosave ticker fire during the session does not freeze the TUI render for more than **500 ms** (NFR-P2) — verified by observation or a unit-level benchmark on the runner  
**And** results are noted in `docs/accessibility-verification.md` or a dedicated `docs/performance-notes.md`  
**And** cold start (`todo --help` to exit) remains under 2 seconds with the new deps added (NFR-P3 regression check).

---

#### Story 6.x (Optional): README and docs update for TUI

As a **solo user**,
I want `**README.md` and `docs/accessibility-verification.md` updated to document `todo tui` key bindings, TTY requirement, and NO_COLOR behavior**,
So that **the tool's documentation matches its expanded scope**.

**Acceptance Criteria:**

**Given** Epic 6 stories 6.1–6.7 are complete  
**When** the user reads `README.md`  
**Then** a new "Interactive TUI mode" section explains `todo tui`, lists key bindings, states the TTY requirement, and notes NO_COLOR behavior  
**And** `docs/accessibility-verification.md` includes TUI-specific checks alongside the existing Phase 1 checklist.

---

## Section 5 — Updated Sprint Plan

### Philosophy

1. **Close Epic 5 reviews first.** Stories 5-1, 5-3, 5-5, 5-6 are in `review`. Story 5-5 is specifically load-bearing for Epic 6 (autosave routing consistency surface). Epic 6 dev work does not start until all four are `done`.
2. **Epic 6 stories are sequential.** Each story gates the next: 6.1 proves the scaffolding, 6.2 proves read-only rendering, 6.3 adds filters, 6.4 adds mutation, 6.5 adds discoverability, 6.6 adds platform verification, 6.7 closes with performance validation.
3. **6.x (docs) is optional** and can be done in parallel with or after 6.7.

### Sprint plan table

| Phase | Action | Owner | Prerequisite |
|---|---|---|---|
| **A — Close Epic 5** | Run `bmad-code-review` on story 5-1 (help) | Dev + code-review agent | None |
| | Run `bmad-code-review` on story 5-3 (PS completion) | Dev + code-review agent | None (parallel with 5-1) |
| | Run `bmad-code-review` on story 5-5 (mutation feedback consistency) | Dev + code-review agent | None (parallel) |
| | Run `bmad-code-review` on story 5-6 (accessibility checklist) | Dev + code-review agent | None (parallel) |
| | Land all four stories (`done`); mark Epic 5 `done` | Dev | All four reviews pass |
| **B — Architecture delta** | Append delta section to `architecture.md` (Section 3B above) | Dev | Epic 5 done |
| | Append Epic 6 to `epics.md` (Section 4 above) | Dev | Architecture delta appended |
| | Update `prd.md` via `bmad-edit-prd` (Section 3A above) | Dev + edit-prd agent | Epic 5 done |
| **C — Epic 6 dev** | Story 6.1: deps + no-op subcommand + lock/autosave smoke | Dev | Phase B complete |
| | Story 6.2: read-only TUI, navigation, quit | Dev | 6.1 done |
| | Story 6.3: filter switching | Dev | 6.2 done |
| | Story 6.4: Space-to-toggle + `domain.Uncomplete` | Dev | 6.3 done |
| | Story 6.5: help overlay + reload | Dev | 6.4 done |
| | Story 6.6: TTY guard + NO_COLOR + Windows smoke | Dev | 6.5 done |
| | Story 6.7: 500-task performance verification | Dev | 6.6 done |
| | Story 6.x: README + docs update (optional) | Dev | 6.7 done |
| | Mark Epic 6 `done` | Dev | All 6.1–6.7 done |

### Sprint status YAML additions (for `sprint-status.yaml`)

```yaml
  epic-6: backlog
  6-1-bubbletea-deps-and-no-op-tui-subcommand: backlog
  6-2-read-only-tui-render-navigation-quit: backlog
  6-3-filter-switching-i-c-o-a-reuse-visibility-layer: backlog
  6-4-space-to-toggle-done-undone-autosave-runner: backlog
  6-5-help-overlay-and-reload-from-disk: backlog
  6-6-tty-guard-no-color-parity-windows-smoke: backlog
  6-7-performance-verification-500-task-nfr-p1-p2: backlog
  epic-6-retrospective: optional
```

---

## Section 6 — Implementation Handoff

### Scope classification

**Major** — new epic + PRD edits + architecture delta + new dependency + new domain function.

### Handoff routing


| Deliverable                      | Recipient agent                                              | Notes                                                       |
| -------------------------------- | ------------------------------------------------------------ | ----------------------------------------------------------- |
| PRD edits (Section 3A)           | `bmad-edit-prd`                                              | All 6 edit proposals; queue after Epic 5 closes             |
| Architecture delta (Section 3B)  | Dev (manual append or `bmad-create-architecture` delta mode) | Append verbatim to `architecture.md`; no re-run needed      |
| Epic 6 stories (Section 4)       | `bmad-create-epics-and-stories`                              | Use this proposal as input; generate individual story files |
| Sprint status update (Section 5) | Dev (manual)                                                 | Append YAML block to `sprint-status.yaml`                   |
| Epic 5 code reviews              | `bmad-code-review`                                           | Run immediately; parallel for 5-1, 5-3, 5-5, 5-6            |


### Success criteria for this proposal

This proposal is considered complete if:

1. [x] Names the change "Interactive TUI mode" and references the change request brief.
2. [x] Lists all PRD sections to edit (matches §6.1 of the change request) with before/after text.
3. [x] Decides on architecture delta doc (not a full re-run) and provides the delta content.
4. [x] Defines Epic 6 with 7 stories (6.1–6.7) plus an optional 6.x.
5. [x] Explicitly schedules Epic 5 review cleanup (`bmad-code-review` on 5-1, 5-3, 5-5, 5-6) before Epic 6 dev work.
6. [x] Resolves all four open questions from §5.3 with recorded decisions.

---

*Correct Course workflow complete, prabath! Next step: run `bmad-code-review` on the four in-review Epic 5 stories in parallel, then queue the artifact updates in the order shown in the sprint plan table.*