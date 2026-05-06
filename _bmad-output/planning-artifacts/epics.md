---

## stepsCompleted:

- step-01-validate-prerequisites
- step-02-design-epics
- step-03-create-stories
- step-04-final-validation
inputDocuments:
- _bmad-output/planning-artifacts/prd.md
- _bmad-output/planning-artifacts/architecture.md
- _bmad-output/planning-artifacts/ux-design-specification.md
- _bmad-output/planning-artifacts/ux-design-directions.html

# simple-demo-app-for-bmad - Epic Breakdown

## Overview

This document provides the complete epic and story breakdown for simple-demo-app-for-bmad, decomposing the requirements from the PRD, UX Design if it exists, and Architecture requirements into implementable stories.

## Requirements Inventory

### Functional Requirements

```
FR1: The user can create a task with human-readable description text.
FR2: The user can set a complete-by (deadline) time for a task when it is created or updated (as supported by the product).
FR3: The product records a created timestamp for each task.
FR4: The user can view each task's created and complete-by times in views where that task appears.
FR5: The user can view a default task list that includes only tasks that are not completed.
FR6: The user can view a separate list or view that includes only completed tasks, using a dedicated command or option.
FR7: Completed tasks do not appear in the default incomplete task list.
FR8: The product determines whether an incomplete task is overdue (complete-by time is before the current time).
FR9: The user can see at a glance which incomplete tasks are overdue in the default list (consistent, obvious treatment).
FR10: Overdue incomplete tasks are visually distinguished from not-yet-due incomplete tasks in the default list.
FR11: The user can mark an incomplete task as completed while reviewing tasks in a list-oriented interaction.
FR12: The user can recognize how to toggle completion for each listed task (one clear completion affordance per task row in supported list views).
FR13: The product persists the task collection to disk so it survives process restarts.
FR14: The product saves task data to disk periodically (not only when the user exits), according to rules defined by the product.
FR15: The product avoids presenting a silent total loss of the task list without explanation when a recoverable error occurs during load or save (aligned with the trust journeys and elicitation).
FR16: The user receives clear success or failure indication after mutating operations (create, complete, destructive actions, etc.).
FR17: The user must confirm destructive operations that can bulk-delete or wipe a large portion of task data before they take effect.
FR18: The user can supply operational settings (e.g., storage location, save cadence) through a configuration file.
FR19: When configuration is invalid, the user receives a clear error and the product does not silently proceed as if configuration were valid.
FR20: The user can request help that explains available commands, options, and configuration location.
FR21: The user can use shell tab completion for subcommands and key flags on Windows (PowerShell as the primary documented shell).
FR22: The process returns a zero exit status on successful completion of a command and a non-zero status when the user-facing outcome is an error (as defined by the product).
FR23: The product's documented behavior explains whether multiple simultaneous instances are supported; if not, the user understands constraints or sees defined behavior when conflicts arise.
FR26: The user can launch a full-screen interactive TUI with `todo tui`; the TUI renders the same unified task set that `list` (no flags) shows by default.
FR27: Inside the TUI, the user can navigate the task list with arrow keys (up/down), page keys (PgUp/PgDn), and Home/End; the selected row is visually indicated.
FR28: Inside the TUI, the user can toggle a task's completion state (incomplete → done, done → incomplete) by pressing Space on the selected row; the toggle is persisted via the existing domain and autosave layers (no second write path).
FR29: Inside the TUI, the user can filter the visible list to: all tasks (a), incomplete only (i), completed only (c), overdue incomplete only (o), matching the semantics of list filter flags.
FR30: Inside the TUI, the user can reload the task list from disk (r) and toggle a help overlay (?) listing key bindings; quit with q or Esc flushes any pending autosave and releases the store lock before exit.
FR31: If `todo tui` is invoked when stdout is not a TTY, the process exits non-zero with a clear message on stderr explaining that TUI mode requires an interactive terminal.
```

### NonFunctional Requirements

```
NFR-P1 (interactive responsiveness): For a task collection of up to 500 open and completed tasks on a typical developer-class Windows machine, list and toggle-complete flows in the default interactive path complete in under 1 second at the 95th percentile (excluding first-time cold start and antivirus interference outside the app's control). This budget extends to the TUI render path: initial render and each keystroke-driven re-render of up to 500 tasks must complete within the same 1-second P95 budget.
NFR-P2 (predictable saves): Periodic saves are bounded so they do not freeze the UI/session for more than 500 ms at P95 under the same assumptions, or the product documents longer pauses and when they occur. Inside the TUI session, the autosave ticker must not freeze the render loop for more than 500 ms at P95.
NFR-P3 (startup): Cold start to first usable prompt (or first command completion) is under 2 seconds at P95 on the same class of machine, excluding external shell configuration.
NFR-S1 (local-only v1): The product does not open network listeners or send task content over the network as part of MVP scope unless explicitly added later.
NFR-S2 (path safety): Configuration and file paths are validated so the task store cannot be written via obvious path traversal or unexpected drive roots relative to the configured location (exact rules documented with the implementation).
NFR-S3 (secrets): The product does not require storing passwords or API keys for v1; if optional future auth were added, it would be a new requirement.
NFR-A1 (keyboard-first): Core flows (add, list, complete, view completed, help) are operable without a pointing device, consistent with a CLI product. The TUI mode is keyboard-first by design; all navigation and mutation use named key bindings documented in the help overlay.
NFR-A2 (terminal presentation): Visual aspects of contrast and font size follow the host terminal settings; the product does not rely on color alone as the only overdue signal (a secondary cue such as label or marker accompanies color when color is used). NFR-A2 holds inside the TUI: STATUS labels (OPEN / OVERDUE / DONE) render as text on every visible row; lipgloss color is decoration only.
NFR-A3 (TUI TTY guard): `todo tui` invoked when stdout is not a TTY (e.g., piped, redirected, or a dumb terminal) exits with a non-zero code and writes a clear explanation to stderr. No partial TUI output is emitted to stdout in this case.
```

### Additional Requirements

```
- Starter template: Cobra + cobra-cli — first implementation story if the repo is not yet scaffolded (`go install cobra-cli`, `cobra-cli init`, add subcommands); aligns with subcommand/help/completion expectations.
- Runtime baseline: Target Go 1.26.x (or newer supported stable) per architecture.
- Task store: JSON file on disk, UTF-8, top-level schemaVersion plus tasks collection; stable string id per task; fields for description, created, complete-by, completed; validate on load; reject unknown schemaVersion with clear stderr and non-zero exit (no silent empty list).
- Persistence writes: Atomic persistence via write temp file → Sync → Rename in the same directory as the store; optional rotating backup (.bak) or last-good copy per PRD/elicitation.
- Config: TOML format; spf13/viper for merging defaults, file, and pflag overrides from Cobra; precedence defaults → config file → CLI flags where flags exist; invalid config → clear stderr, non-zero exit.
- Concurrency / FR23: gofrs/flock (or equivalent) for store locking on Windows; document single-writer vs multi-instance behavior in help.
- I/O contract: stdout for normal results; stderr for errors and diagnostics; exit 0 on success, non-zero on user-visible failure.
- Naming: JSON on disk snake_case keys (e.g. schema_version, complete_by, created_at, is_completed) with matching json struct tags; TOML config snake_case; CLI flags kebab-case long names; Cobra commands lowercase verbs.
- Structure: cmd/* thin (flags + RunE); internal/domain pure (no fmt.Print for users, no file I/O); internal/store load/save/flock/atomic; internal/format table rendering only; tests co-located on domain and store.
- Timestamps in JSON: RFC 3339 strings (UTC in file; display conversion per config as documented).
- PowerShell: Completion script generation and install documentation (scripts/install-completion.ps1 or equivalent).
- No REST/HTTP API, no network listeners in MVP.
- Implementation sequence hint: module + Cobra scaffold → config + validate → domain + tests → store + flock + atomic writes → commands → PowerShell completion.
- Periodic save loop: single owning layer to be chosen at implementation and documented in README/help.
```

### UX Design Requirements

```
UX-DR1: Implement the "terminal design system": one shared formatter package owns column widths, headers, truncation, wrapping, and vocabulary for default list, completed list, and consistent help wording (no duplicated column logic in commands).
UX-DR2: Primary interactive default list uses combined Direction B+C: table with header row and separator (or equivalent), plus STATUS column with plain words (OVERDUE, OPEN/OK) and a per-row "[ ]" style affordance column; align with column labels in ux-design-directions.html Direction B and C (ID, STATUS, CREATED, DUE, SUMMARY).
UX-DR3: When stdout is not a TTY or NO_COLOR is set, suppress ANSI styling; use F-style simplified stable columns for piping/scripts (tab-separated or fixed columns per Direction F mockup); semantics remain non-ambiguous without color.
UX-DR4: Overdue signaling must never be color-only: STATUS column and/or markers (e.g. [OVERDUE]) always present per row when applicable; optional ANSI may amplify but not replace text.
UX-DR5: Stream router behavior: success output and read-only tables on stdout; all errors/diagnostics on stderr; exit code 0 only when the user-visible outcome succeeded; document once in help.
UX-DR6: Help surface: hierarchical help with copy-pastable examples on leaf commands (add, list, done, completed); global help lists verbs; document config file and data file locations using the same vocabulary as on-screen labels (OVERDUE, column headers).
UX-DR7: PowerShell tab completion is first-class: metadata/source aligned with the same command tree as help (subcommands + key flags); document installation for PowerShell primary; note cmd limitations if any.
UX-DR8: Mutation feedback: short past-tense success lines on stdout for add/done (e.g. pattern like "Marked task N done."); failures on stderr with what failed, path, and suggested next step (e.g. todo help config).
UX-DR9: Destructive operations: interactive confirmation (y/N default safe) before bulk/wipe; define non-interactive policy (fail closed or --force) and document in help.
UX-DR10: Empty states: default list empty → stdout message suggesting add with example (not an error); completed-only empty → neutral message.
UX-DR11: Responsive terminal layout: read COLUMNS / console width when available; degrade by truncating description before dropping ID, STATUS, or dates; target ~80 cols floor with documented truncation rules in help.
UX-DR12: Accessibility bar: keyboard-only paths for add, list, done, completed, help; NO_COLOR run must leave overdue obvious from text alone; avoid decorative Unicode that narrates poorly where a simple marker works.
UX-DR13: ux-design-directions.html "How to use": keep one formatter so help text and output vocabulary stay aligned; F variant for non-TTY explicitly reflected in implementation.
```

### FR Coverage Map

```
FR1: Epic 2 — Create task with human-readable description text
FR2: Epic 2 — Set complete-by (deadline) on create/update
FR3: Epic 2 — Record created timestamp per task
FR4: Epic 2 — View created and complete-by times where task appears
FR5: Epic 3 — Default task list shows only incomplete tasks
FR6: Epic 4 — Dedicated completed-only list/view (command or option)
FR7: Epic 3 — Completed tasks excluded from default incomplete list
FR8: Epic 3 — Determine overdue (open + complete-by before now)
FR9: Epic 3 — At-a-glance overdue in default list
FR10: Epic 3 — Visually distinguish overdue vs not-yet-due in default list
FR11: Epic 3 — Mark complete from list-oriented interaction
FR12: Epic 3 — One clear completion affordance per task row
FR13: Epic 1 — Persist task collection to disk across restarts
FR14: Epic 1 — Periodic saves (not only on exit)
FR15: Epic 1 — No silent total loss on recoverable load/save errors
FR16: Epics 2, 3, 5 — Clear success/failure after mutating operations (implemented per command; consistent messaging finalized with Epic 5)
FR17: Epic 5 — Confirm destructive bulk-delete/wipe before effect
FR18: Epic 1 — Operational settings via configuration file
FR19: Epic 1 — Invalid config → clear error, no silent proceed
FR20: Epic 5 — Help for commands, options, config location
FR21: Epic 5 — Shell tab completion (PowerShell primary) for subcommands/flags
FR22: Epic 5 — Exit 0 on success, non-zero on user-visible error
FR23: Epic 1 — Documented multi-instance behavior / locking / conflict handling
FR26: Epic 6 — TUI launch and unified task list render
FR27: Epic 6 — Arrow-key navigation inside TUI
FR28: Epic 6 — Space-to-toggle completion (both directions) inside TUI
FR29: Epic 6 — Filter switching (i/c/o/a) inside TUI
FR30: Epic 6 — Help overlay, reload from disk, quit-with-flush inside TUI
FR31: Epic 6 — Non-TTY guard for todo tui
```

**NFR mapping (cross-cutting):** NFR-P1–P3 (performance, startup, save bounds) — validated across Epic 1 (I/O cadence), Epic 3 (list/toggle path), Epic 5 and Epic 6 as whole-product checks. NFR-S1–S3 — Epic 1 (local-only, path safety, no secrets). NFR-A1–A2 — Epic 3–6 (keyboard-first, non-color-only overdue). NFR-A3 — Epic 6 (TTY guard).

## Epic List

### Epic 1: Trustworthy foundation — configuration and durable storage

Users can run the CLI with a real config story (paths, autosave cadence), persist tasks to disk with crash-safe writes and locking, recover or surface errors clearly on load/save/config failure, and understand multi-instance rules—without silent total loss of data when errors are recoverable.

**FRs covered:** FR13, FR14, FR15, FR18, FR19, FR23

**Implementation notes:** Cobra + cobra-cli scaffold; JSON task store with schema versioning; atomic write (temp → sync → rename); gofrs/flock; Viper + TOML; baseline stdout/stderr and exit behavior (completed in Epic 5 for full CLI contract).

---

### Epic 2: Capture tasks with deadlines

Users can create tasks with description and complete-by time, rely on created timestamps, and see those times in outputs— with clear success or failure when adding tasks.

**FRs covered:** FR1, FR2, FR3, FR4, FR16 (add path)

---

### Epic 3: Triage the active list — overdue, complete, and the work surface

Users get an incomplete-only default list with unmistakable overdue treatment (not color-only), a clear per-row completion affordance, and completed items leaving the default view—matching the "checkbox" mental model and B+C terminal table design.

**FRs covered:** FR5, FR7, FR8, FR9, FR10, FR11, FR12, FR16 (done path)

**Implementation notes:** Shared formatter package; TTY vs pipe / NO_COLOR; column vocabulary aligned with UX directions.

---

### Epic 4: Review completed work separately

Users can open a dedicated completed-only command or option for day review without mixing finished work into the active list.

**FRs covered:** FR6

---

### Epic 5: Professional CLI — discoverability, scripting contract, and destructive safety

Users get hierarchical help with examples and paths, PowerShell tab completion aligned with commands, consistent exit codes, confirmation before risky bulk/wipe operations, and polished accessibility posture (keyboard-first, non-color-only signals) across the tool.

**FRs covered:** FR17, FR20, FR21, FR22, FR16 (destructive and consistency pass)

**Implementation notes:** Completion scripts/docs; help/completion/registry alignment; optional golden tests for formatter outputs.

---

### Epic 6: Interactive TUI mode — `todo tui`

Users can launch a full-screen, keyboard-driven TUI that shows the unified task list, lets them navigate with arrow keys, toggle completion with Space (both directions), filter views, and quit cleanly — reusing all existing domain, store, lock, and autosave infrastructure without any duplication of business rules.

**FRs covered:** FR26, FR27, FR28, FR29, FR30, FR31
**NFRs touched:** NFR-P1, NFR-P2, NFR-A1, NFR-A2, NFR-A3
**New dependencies:** `charmbracelet/bubbletea`, `charmbracelet/bubbles`, `charmbracelet/lipgloss`
**New domain function:** `domain.Uncomplete` (Story 6.4)

---

## Epic 1: Trustworthy foundation — configuration and durable storage

Users can run the CLI with a real config story (paths, autosave cadence), persist tasks to disk with crash-safe writes and locking, recover or surface errors clearly on load/save/config failure, and understand multi-instance rules—without silent total loss of data when errors are recoverable.

**UX-DRs addressed in this epic:** UX-DR5 (baseline streams), UX-DR13 (formatter ownership begins in Epic 3; config paths documented here where applicable).

### Story 1.1: Set up initial project from starter template (Cobra + cobra-cli)

As a **solo user**,
I want **a runnable Windows CLI binary with a root command and standard project layout**,
So that **later features plug into a consistent structure (architecture starter: `cobra-cli init`, module layout per Architecture)**.

**Acceptance Criteria:**

**Given** a clean module directory  
**When** the developer runs the app with `--help` or `version`  
**Then** the process exits **0** and prints usage or version to **stdout**  
**And** the repo follows the agreed layout (`main.go`, `cmd/`, `internal/` placeholders as needed) and **no network listeners** are introduced (NFR-S1).

---

### Story 1.2: TOML configuration load, validation, and unsafe-path rejection

As a **solo user**,
I want **operational settings from a TOML config file (e.g. storage path, autosave interval)**,
So that **I can control where data lives and how often it saves without recompiling (FR18, FR19; NFR-S2)**.

**Acceptance Criteria:**

**Given** a config file path resolved per product rules (defaults documented)  
**When** the file is **missing** or **invalid TOML** or contains **unsafe/invalid paths** per documented rules  
**Then** the app writes a **clear message to stderr**, exits **non-zero**, and **does not** silently fall back as if config were valid (FR19)  
**And** valid config loads into a typed struct with **snake_case** keys matching architecture (Additional Requirements).

---

### Story 1.3: Domain task model and on-disk JSON contract

As a **developer**,
I want **pure domain types and JSON tags for tasks (id, description, timestamps, completed) with RFC 3339 times and snake_case keys**,
So that **persistence and CLI layers share one contract (Additional Requirements; FR13 prerequisite)**.

**Acceptance Criteria:**

**Given** `internal/domain` package with no `fmt`/`os` user printing  
**When** tasks are marshaled/unmarshaled to JSON  
**Then** fields use **snake_case** keys, times are **RFC 3339**, and unknown `schema_version` handling is defined at the store layer (Story 1.4)  
**And** unit tests cover parsing edge cases without terminal I/O.

---

### Story 1.4: JSON task store with atomic save and schema validation

As a **solo user**,
I want **my task file written with atomic replace and validated schema on load**,
So that **crashes mid-write do not corrupt my only copy and I do not get an unexplained empty list (FR13, FR15; Additional Requirements)**.

**Acceptance Criteria:**

**Given** a configured store path  
**When** the app saves tasks  
**Then** persistence uses **write temp → Sync → Rename** in the **same directory** as the final file (Additional Requirements)  
**And** on load, **unknown `schema_version`** yields **stderr** message, **non-zero exit**, and **no** silent empty list as success (Additional Requirements)  
**And** optional `**.bak` / last-good** behavior is implemented or explicitly documented if deferred.

---

### Story 1.5: Exclusive store lock and documented multi-instance behavior

As a **solo user**,
I want **defined behavior if two processes touch the same store**,
So that **I am not surprised by corruption or silent merges (FR23; Additional Requirements)**.

**Acceptance Criteria:**

**Given** **gofrs/flock** (or equivalent) around store mutations  
**When** a second instance cannot acquire the lock  
**Then** the user sees a **clear stderr** message and a **non-zero exit**, with behavior summarized in `**--help`** / README (FR23)  
**And** the help text states whether **multiple instances** are supported and what happens on conflict.

---

### Story 1.6: Periodic autosave loop

As a **solo user**,
I want **the app to save on a timer according to config**, not only when I quit,
So that **unexpected closes lose less work (FR14; NFR-P2)**.

**Acceptance Criteria:**

**Given** a running process with loaded store and configured **autosave interval**  
**When** the interval elapses and there are unsaved changes  
**Then** a save occurs using the same atomic path as Story 1.4  
**And** if a periodic save exceeds time bounds, behavior matches **NFR-P2** (bounded pause **or** documented).

---

### Story 1.7: Recoverable load/save errors without silent total loss

As a **solo user**,
I want **honest errors when the store cannot be read or written**,
So that **I never believe I have no tasks when the real problem is IO or corruption (FR15)**.

**Acceptance Criteria:**

**Given** IO failure, permission error, or recoverable corruption path defined by the product  
**When** load or save fails in a recoverable way  
**Then** **stderr** explains the failure with **path** and **next step**, exit is **non-zero**, and the app **does not** print a normal **empty list** as if there were zero tasks unless the file is legitimately empty  
**And** success paths continue to exit **0** (baseline FR22 until Epic 5 hardens globally).

---

## Epic 2: Capture tasks with deadlines

Users can create tasks with description and complete-by time, rely on created timestamps, and see those times in outputs—with clear success or failure when adding tasks.

**UX-DRs addressed:** UX-DR8 (mutation feedback for add), UX-DR5 (streams on failure).

### Story 2.1: Add command creates a task with description and complete-by

As a **solo user**,
I want **to add a task with text and a complete-by time**,
So that **I can capture work and deadlines (FR1, FR2, FR3, FR16)**.

**Acceptance Criteria:**

**Given** a valid store and lock acquired  
**When** the user runs `add` with description and **complete-by** (`--complete-by` or equivalent per CLI design)  
**Then** a new task receives a **stable unique id**, **created** timestamp is set automatically (FR3), and the store persists atomically  
**And** on success, **stdout** shows a **short confirmation** and exit code is **0**; on validation failure, **stderr** + **non-zero** (FR16).

---

### Story 2.2: Add output shows created and complete-by for the new task

As a **solo user**,
I want **to see created and complete-by times immediately after adding**,
So that **I can verify I typed the right deadline (FR4 on the add path)**.

**Acceptance Criteria:**

**Given** a successful `add`  
**When** the command completes  
**Then** **stdout** includes **created** and **complete-by** in human-readable form consistent with later list formatting rules  
**And** times round-trip correctly through JSON (Additional Requirements).

---

## Epic 3: Triage the active list — overdue, complete, and the work surface

Users get an incomplete-only default list with unmistakable overdue treatment (not color-only), a clear per-row completion affordance, and completed items leaving the default view.

**UX-DRs addressed:** UX-DR1, UX-DR2, UX-DR3, UX-DR4, UX-DR10 (default empty), UX-DR11, UX-DR12 (text cues), UX-DR13.

### Story 3.1: Default list shows incomplete tasks only using shared table formatter (B+C)

As a **solo user**,
I want **the default list to hide completed tasks and use a stable table with headers**,
So that **my work surface stays scannable (FR5, FR7; UX-DR1, UX-DR2)**.

**Acceptance Criteria:**

**Given** a mix of completed and open tasks in the store  
**When** the user runs the default `list` command  
**Then** **only incomplete** tasks appear (FR5, FR7)  
**And** output uses the shared `**internal/format`** table builder with **header row** and columns including **ID**, **STATUS**, **CREATED**, **DUE**, **SUMMARY** (or equivalent labels per UX directions)  
**And** **no** completed tasks appear in this view.

---

### Story 3.2: Overdue detection and non-color-only STATUS emphasis

As a **solo user**,
I want **overdue open tasks to be obvious and labeled in text**,
So that **I never rely on color alone (FR8, FR9, FR10; NFR-A2; UX-DR4)**.

**Acceptance Criteria:**

**Given** incomplete tasks with **complete-by** before "now"  
**When** the default list renders  
**Then** each such row shows **STATUS** text including `**OVERDUE`** (or equivalent) **without requiring color**  
**And** not-yet-due rows are distinguishable by **STATUS** text (e.g. **OPEN**/**OK**)  
**And** domain function `IsOverdue` lives in `**internal/domain`**, not only in format (architecture).

---

### Story 3.3: TTY vs pipe and NO_COLOR: F-style output when non-interactive

As a **solo user**,
I want **piped or `NO_COLOR` runs to avoid ANSI and keep columns stable**,
So that **scripts and logs stay clean (UX-DR3; UX-DR13)**.

**Acceptance Criteria:**

**Given** `NO_COLOR` set **or** **stdout is not a TTY**  
**When** the user runs `list`  
**Then** **no ANSI** styling is emitted  
**And** output follows **F-style** stable columns (tabs or fixed columns per Direction F) while preserving **OVERDUE** semantics  
**And** interactive TTY keeps **B+C** table (UX-DR2).

---

### Story 3.4: Mark task done by id with clear affordance hint in list output

As a **solo user**,
I want **to mark a task complete from the list workflow and see how to do it**,
So that **completion is obvious and keyboard-driven (FR11, FR12, FR16; UX-DR2, UX-DR8; NFR-A1)**.

**Acceptance Criteria:**

**Given** an incomplete task id  
**When** the user runs `done <id>` (name as implemented)  
**Then** the task becomes **completed**, persists atomically, **stdout** shows a short past-tense confirmation  
**And** the default `list` output includes a **hint** or `**[ ]` column** pattern documenting the **done** command per row (UX-DR2)  
**And** failures print **stderr** + **non-zero** exit.

---

### Story 3.5: Terminal width-aware truncation

As a **solo user**,
I want **long titles truncated safely before IDs and dates disappear**,
So that **narrow terminals remain usable (UX-DR11)**.

**Acceptance Criteria:**

**Given** `COLUMNS` (or Windows equivalent) resolves to a width  
**When** descriptions exceed available space  
**Then** **SUMMARY** truncates with ellipsis before **ID**, **STATUS**, or **timestamps** are dropped  
**And** behavior is documented in `**--help`** for `list`.

---

### Story 3.6: Empty default list state

As a **solo user**,
I want **a friendly message when there are no open tasks**,
So that **I know the tool works and what to run next (UX-DR10)**.

**Acceptance Criteria:**

**Given** zero incomplete tasks  
**When** the user runs default `list`  
**Then** **stdout** prints a **neutral** empty-state message suggesting `**add`** with an example  
**And** exit code is **0** (not an error).

---

## Epic 4: Review completed work separately

Users can open a dedicated completed-only command or option for day review without mixing finished work into the active list.

**UX-DRs addressed:** UX-DR1 (reuse formatter), UX-DR10 (completed empty).

### Story 4.1: Completed-only list command

As a **solo user**,
I want **a dedicated command that lists only completed tasks**,
So that **I can review what I finished without polluting my active list (FR6)**.

**Acceptance Criteria:**

**Given** completed and incomplete tasks in the store  
**When** the user runs `completed` (name per implementation)  
**Then** **only completed** tasks appear, using the **same formatter** and column vocabulary as `list` where applicable (UX-DR1)  
**And** **created** and **complete-by** (or completed-at if modeled) remain visible per FR4 intent for review  
**And** if there are **no** completed tasks, **stdout** shows a **neutral** empty state (UX-DR10) with exit **0**.

---

## Epic 5: Professional CLI — discoverability, scripting contract, and destructive safety

Users get hierarchical help with examples and paths, PowerShell tab completion aligned with commands, consistent exit codes, confirmation before risky bulk/wipe operations, and polished accessibility posture across the tool.

**UX-DRs addressed:** UX-DR5, UX-DR6, UX-DR7, UX-DR8 (polish), UX-DR9, UX-DR12; FR16/FR22 global pass.

### Story 5.1: Hierarchical help with examples and file locations

As a **solo user**,
I want `**--help` at root and on subcommands with examples and where config/data live**,
So that **I can learn the tool without hunting the README (FR20; UX-DR6)**.

**Acceptance Criteria:**

**Given** any implemented command  
**When** the user passes `--help` or `help`  
**Then** help shows **purpose**, **flags**, and **copy-pastable examples** for `**add`**, `**list`**, `**done**`, `**completed**`  
**And** vocabulary matches on-screen labels (**OVERDUE**, column names)  
**And** config and store paths are documented consistently with runtime resolution.

---

### Story 5.2: Consistent exit codes and stream routing across all commands

As a **solo user**,
I want **exit 0 only on success and errors only on stderr**,
So that **scripts and habits from other CLIs apply (FR22; UX-DR5)**.

**Acceptance Criteria:**

**Given** each command's success and failure paths  
**When** a user-visible error occurs (bad flag, IO, validation)  
**Then** **stderr** contains the error, **stdout** is not used for that error, and exit is **non-zero**  
**And** Cobra is configured (**SilenceErrors**/usage behavior) so the app controls messaging  
**And** success paths exit **0**.

---

### Story 5.3: PowerShell tab completion for subcommands and key flags

As a **solo user**,
I want **tab completion in PowerShell for commands and important flags**,
So that **I make fewer typos (FR21; UX-DR7)**.

**Acceptance Criteria:**

**Given** Windows PowerShell as primary shell  
**When** the user installs completion using shipped **script or `completion` command**  
**Then** tab completion suggests **subcommands** and **documented flags** consistent with help  
**And** installation steps live in **README** or `**docs`** and are linked from help  
**And** **cmd** limitations are noted if applicable.

---

### Story 5.4: Destructive bulk operation with confirmation

As a **solo user**,
I want **to be prompted before a command that deletes or wipes a large portion of tasks**,
So that **I do not accidentally erase my list (FR17; UX-DR9)**.

**Acceptance Criteria:**

**Given** a destructive command exists (e.g. **purge/clear all** — exact name in implementation)  
**When** the user invokes it **interactively**  
**Then** the CLI prompts for confirmation with **safe default (N)**  
**And** non-interactive mode **fails closed** **or** requires an explicit `**--force`** per documented policy  
**And** help documents risk and recovery pointers.

---

### Story 5.5: Mutation feedback consistency pass

As a **solo user**,
I want **the same tone and structure for success lines across add, done, and destructive ops**,
So that **I always know what happened (FR16; UX-DR8)**.

**Acceptance Criteria:**

**Given** all mutating commands  
**When** they succeed or fail  
**Then** **stdout** success lines follow one short pattern; failures use the **error block** pattern (what failed, path, hint)  
**And** strings reuse shared helpers to avoid drift.

---

### Story 5.6: Accessibility and NO_COLOR verification checklist

As a **solo user**,
I want **keyboard-only flows and text-only overdue cues verified before release**,
So that **the MVP meets the accessibility bar we set (NFR-A1, NFR-A2; UX-DR12)**.

**Acceptance Criteria:**

**Given** documented manual test steps or automated checks  
**When** running `**add` → `list` → `done` → `completed`** with **keyboard only** and with `**NO_COLOR` set**  
**Then** **overdue** remains obvious from **text** alone  
**And** results are recorded (short checklist in README or `docs/`) for regression  
**And** where practical, spot-check **NFR-P1** (list + done under **1s** at **P95** with up to **~500** tasks) and **NFR-P3** (cold start under **2s** at P95 on a developer-class Windows machine), excluding factors outside the binary's control.

---

## Epic 6: Interactive TUI mode — `todo tui`

Users can launch a full-screen, keyboard-driven TUI that shows the unified task list, lets them navigate with arrow keys, toggle completion with Space (both directions), filter views, and quit cleanly — reusing all existing domain, store, lock, and autosave infrastructure without any duplication of business rules.

**FRs covered:** FR26, FR27, FR28, FR29, FR30, FR31
**NFRs touched:** NFR-P1 (TUI render budget), NFR-P2 (autosave inside TUI), NFR-A1 (keyboard-first), NFR-A2 (STATUS-over-color inside TUI), NFR-A3 (TTY guard)
**New dependencies:** `charmbracelet/bubbletea`, `charmbracelet/bubbles`, `charmbracelet/lipgloss`
**New domain function:** `domain.Uncomplete` (Story 6.4)

---

### Story 6.1: Add bubbletea/bubbles/lipgloss deps and wire no-op `todo tui` subcommand

As a **solo user**,
I want `**todo tui` to exist as a valid subcommand that acquires the store lock and starts the autosave runner before exiting cleanly**,
So that **the scaffolding and Windows-specific wiring (flock + bubbletea lifecycle) is proven safe before any TUI UI is built (FR31; NFR-A3)**.

**Acceptance Criteria:**

**Given** Windows Terminal / PowerShell
**When** the user runs `todo tui`
**Then** the process acquires the exclusive store lock, creates an autosave runner, immediately flushes and releases the lock, and exits **0** with a placeholder message
**And** `go get` adds `bubbletea`, `bubbles`, and `lipgloss` to `go.mod` / `go.sum`
**And** `todo tui` when stdout is **not** a TTY (e.g. piped to `Out-Null`) exits **non-zero** and prints a clear stderr message (FR31, NFR-A3)
**And** all existing `cmd/*_test.go` and `internal/**_test.go` still pass.

**Dev notes:** TTY guard uses `internal/format/tty.IsTerminal(os.Stdout)`. Lock + autosave lifecycle follows `cmd/watch.go` exactly.

---

### Story 6.2: Read-only TUI — render unified list with arrow-key navigation and quit

As a **solo user**,
I want **a full-screen scrollable table of all tasks (STATUS, ID, DESCRIPTION, CREATED IST, COMPLETE-BY IST) that I can navigate with arrow keys and quit cleanly**,
So that **I can scan my task list interactively without typing a command (FR26, FR27, FR30)**.

**Acceptance Criteria:**

**Given** a populated task store and a TTY
**When** the user runs `todo tui`
**Then** a full-screen bubbletea program launches showing all tasks (complete and incomplete) in a scrollable table with columns STATUS, ID, DESCRIPTION, CREATED (IST), COMPLETE-BY (IST)
**And** up/down arrows move row selection; PgUp/PgDn page through; Home/End jump to first/last
**And** `q` / `Esc` flushes the autosave runner and releases the lock before exit (FR30)
**And** STATUS labels (OPEN / OVERDUE / DONE) are always present in text (NFR-A2); lipgloss color is additive
**And** `internal/tui/update_test.go` tests cover cursor movement and quit-message handling via synthetic key messages without a real terminal.

**Dev notes:** Use `bubbles/table` or `bubbles/list` for the scrollable widget. View delegates time formatting to `internal/format/time.go`.

---

### Story 6.3: Filter switching — `i` / `c` / `o` / `a` keys reuse domain visibility layer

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

### Story 6.4: Space-to-toggle done/undone routed through autosave runner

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

### Story 6.5: Help overlay (`?`) and reload from disk (`r`)

As a **solo user**,
I want **a toggleable help overlay showing all key bindings and a reload key to refresh the list from disk**,
So that **I can discover the TUI bindings without leaving the terminal and pick up external changes (FR30)**.

**Acceptance Criteria:**

**Given** the TUI is running
**When** the user presses `?`
**Then** a help overlay appears listing all key bindings (up/down, PgUp/PgDn, Home/End, Space, i, c, o, a, r, ?, q/Esc); pressing `?` again dismisses it
**When** the user presses `r`
**Then** `store.Load` is called, the in-memory task list is replaced, and `autosave.Runner.ReplaceTasks` is called with the freshly loaded tasks
**And** the `bubbles/help` component is used for the overlay (reuse existing bubbles dep from 6.1)
**And** key bindings are defined once in `internal/tui/keys.go` and referenced by both `update.go` and the help overlay.

---

### Story 6.6: TTY guard + NO_COLOR parity + Windows Terminal / PowerShell smoke checklist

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
**And** a checklist entry is added to `docs/accessibility-verification.md` documenting the TUI-specific checks
**And** the checklist is verified by a manual run on Windows Terminal + PowerShell.

---

### Story 6.7: Performance verification against NFR-P1/P2 with synthetic 500-task fixture

As a **solo user**,
I want **the TUI's render and autosave paths formally spot-checked against the NFR-P1 (<1s) and NFR-P2 (<500ms) budgets with a 500-task store**,
So that **Epic 6 closes with the same performance confidence bar Epic 5 set for the non-interactive path**.

**Acceptance Criteria:**

**Given** a synthetic JSON store fixture with 500 tasks (mix of complete/incomplete/overdue)
**When** `todo tui` is launched on a developer-class Windows machine
**Then** the initial render is observable to be **under 1 second** at P95 (NFR-P1)
**And** the autosave ticker fire during the session does not freeze the TUI render for more than **500 ms** (NFR-P2)
**And** results are noted in `docs/accessibility-verification.md` or a dedicated `docs/performance-notes.md`
**And** cold start (`todo --help` to exit) remains under 2 seconds with the new deps added (NFR-P3 regression check).

---

### Story 6.x (Optional): README and docs update for TUI

As a **solo user**,
I want `**README.md` and `docs/accessibility-verification.md` updated to document `todo tui` key bindings, TTY requirement, and NO_COLOR behavior**,
So that **the tool's documentation matches its expanded scope**.

**Acceptance Criteria:**

**Given** Epic 6 stories 6.1–6.7 are complete
**When** the user reads `README.md`
**Then** a new "Interactive TUI mode" section explains `todo tui`, lists key bindings, states the TTY requirement, and notes NO_COLOR behavior
**And** `docs/accessibility-verification.md` includes TUI-specific checks alongside the existing Phase 1 checklist.

---

## Epic 7: REST API Server — `todo serve`

Expose all task operations (list, create, complete, uncomplete, delete, purge) as a JSON REST API over HTTP, served from a new `todo serve` Cobra subcommand. Reuses all existing domain, store, and config packages without modification. Serves the embedded React frontend as static files from the root path in production.

**FRs covered:** FR32 (server launch), FR33–FR38 (via API surface)
**NFRs touched:** NFR-S4 (new — localhost binding), NFR-P1 (API response latency)
**New Go dependencies:** `github.com/go-chi/chi/v5`; stdlib `embed`

---

### Story 7.1: `todo serve` Cobra subcommand, chi router scaffold, port/host config

As a **solo user**,
I want **`todo serve` to start a chi HTTP server on a configurable localhost address**,
So that **the API is accessible from a browser and all future handler stories have a working scaffold to plug into**.

**Acceptance Criteria:**

**Given** a built `todo.exe` binary
**When** the user runs `todo serve`
**Then** the server starts and listens on `127.0.0.1:8080` by default
**And** `GET /health` returns `200 OK` with body `{"status":"ok"}`
**And** port is configurable via `--port` flag and `server.port` TOML key; host via `server.host` TOML key (NFR-S4)
**And** the server logs its listen address to stdout on startup
**And** all existing `cmd/*_test.go` and `internal/**_test.go` tests still pass.

**Dev notes:** Wire `cmd/serve.go` into `rootCmd` via `init()`. Use `chi.NewRouter()`. Load config via existing `config.Load` to resolve `storePath`, port, and host.

---

### Story 7.2: GET /api/tasks — list tasks with optional filter

As a **solo user**,
I want **the API to return all tasks (or a filtered subset) as JSON**,
So that **the React frontend can fetch and display the task list (FR33, FR34)**.

**Acceptance Criteria:**

**Given** a running `todo serve` and a populated task store
**When** the client calls `GET /api/tasks` (no filter)
**Then** all tasks are returned as a JSON array with shape: `id`, `description`, `created_at`, `complete_by`, `is_completed`, `is_overdue`
**And** `GET /api/tasks?filter=incomplete|completed|overdue|all` applies the same visibility semantics as the CLI `list` filter flags, delegating to `internal/domain/visibility.go`
**And** times are serialised in IST (RFC 3339)
**And** `is_overdue` is computed server-side via `domain.IsOverdue(t, time.Now())`
**And** `200` on success; `500` with `{"error":"..."}` on store load failure
**And** `internal/api/tasks_test.go` covers all four filter values and the empty-store case using `httptest.NewRecorder`.

---

### Story 7.3: POST /api/tasks — create a task

As a **solo user**,
I want **to create a task via a POST request**,
So that **the web UI add-task form can submit new tasks (FR35)**.

**Acceptance Criteria:**

**Given** a running server
**When** the client calls `POST /api/tasks` with `{"description": "...", "complete_by": "..."}`
**Then** a new task is created via `domain.NewTask`, saved atomically via `store.Save`, and returned as `201 Created` with the full task JSON
**And** validation errors (empty description, missing/zero `complete_by`) return `400 Bad Request` with `{"error": "..."}`
**And** `complete_by` accepts RFC 3339 strings (IST or UTC — parsed and normalised to UTC internally)
**And** `httptest` unit tests cover success, empty-description, and zero-complete-by paths.

---

### Story 7.4: PATCH /api/tasks/{id}/complete and /uncomplete — toggle completion

As a **solo user**,
I want **to mark a task done or undone via the API**,
So that **the web UI toggle button works in both directions (FR36)**.

**Acceptance Criteria:**

**Given** a task exists in the store
**When** the client calls `PATCH /api/tasks/{id}/complete`
**Then** the task is marked complete via `domain.Complete`, saved atomically, and returned as `200` with the updated task JSON
**When** the client calls `PATCH /api/tasks/{id}/uncomplete`
**Then** the task is marked incomplete via `domain.Uncomplete`, saved, and returned as `200`
**And** unknown `id` returns `404` with `{"error": "task not found"}`
**And** `httptest` unit tests cover complete, uncomplete, and not-found paths.

---

### Story 7.5: DELETE /api/tasks/{id} — delete one task

As a **solo user**,
I want **to delete a single task via the API**,
So that **the web UI delete button works (FR37)**.

**Acceptance Criteria:**

**Given** a task exists in the store
**When** the client calls `DELETE /api/tasks/{id}`
**Then** the task is removed via `domain.Delete`, saved atomically, and the server returns `204 No Content`
**And** unknown `id` returns `404` with `{"error": "task not found"}`
**And** `httptest` unit tests cover success and not-found paths.

---

### Story 7.6: DELETE /api/tasks — purge all tasks with confirmation token

As a **solo user**,
I want **to purge all tasks via the API only when a confirmation token is provided**,
So that **the web UI bulk-delete is protected against accidental invocation (FR17, FR37)**.

**Acceptance Criteria:**

**Given** a running server with tasks in the store
**When** the client calls `DELETE /api/tasks` with request body `{"confirm": "purge-all"}`
**Then** all tasks are removed, the store is saved atomically, and the server returns `204 No Content`
**And** missing or incorrect `confirm` value returns `400 Bad Request` with an explanation
**And** `httptest` unit tests cover confirmed-purge and missing/wrong-confirm paths.

---

### Story 7.7: Embed compiled React build and serve static files from root

As a **solo user**,
I want **a single `todo serve` command to serve both the API and the React frontend**,
So that **I only need to run one process to use the web UI (FR32)**.

**Acceptance Criteria:**

**Given** `web/dist` exists (produced by `npm run build`)
**When** the developer runs `go build`
**Then** `web/dist` is embedded via `//go:embed all:web/dist` and `go build` succeeds
**When** the user runs `todo serve` and navigates to `http://localhost:8080` in a browser
**Then** the React SPA loads correctly (root `index.html` is served; assets resolve)
**And** all `/api/*` routes continue to work alongside the static file serving
**And** a `Makefile` target or `build.ps1` script documents the two-step build: `npm run build` → `go build`
**And** `web/dist` and `web/node_modules` are listed in `.gitignore`.

---

## Epic 8: React Web UI

A Vite + React single-page application in `web/` that provides a browser-based GUI for all task operations. Fetches data from the Epic 7 REST API. Simple, clean design that mirrors the CLI feature set (list, add, complete/uncomplete, delete, filter by status). Overdue treatment follows the same non-color-only principle as the CLI (FR38 / NFR-A2 spirit).

**FRs covered:** FR32–FR38
**Tools:** React 18, TypeScript, Vite, TailwindCSS (optional utility styling)
**Prerequisite:** Story 7.1 must be done before Story 8.1; Stories 7.2–7.6 should be done before Stories 8.2–8.6.

---

### Story 8.1: Vite + React + TypeScript scaffold in `web/` with dev proxy

As a **developer**,
I want **a working Vite + React + TypeScript project in `web/` that proxies `/api` to the Go server**,
So that **frontend development works without CORS configuration and `npm run build` produces the `web/dist` folder that Story 7.7 embeds**.

**Acceptance Criteria:**

**Given** Story 7.1 is done (Go server running on `:8080`)
**When** the developer runs `cd web && npm install && npm run dev`
**Then** Vite starts on `:5173`; the browser shows a "Todo App" heading; `GET /api/health` proxied through `:5173/api/health` returns `{"status":"ok"}`
**And** `npm run build` produces `web/dist/` with `index.html` and hashed asset files
**And** `vite.config.ts` contains the `/api` proxy rule pointing to `http://localhost:8080`
**And** `web/node_modules` and `web/dist` are added to `.gitignore`
**And** `package.json` and `package-lock.json` are committed.

**Dev notes:** Scaffold with `npm create vite@latest web -- --template react-ts`. Add TailwindCSS if desired following the official Vite + Tailwind guide. Confirm proxy by calling `/api/health` from the browser dev console.

---

### Story 8.2: Task list view — fetch and display tasks with status labels and filter tabs

As a **solo user**,
I want **to see all my tasks in a table in the browser, with filter tabs for all / incomplete / completed / overdue**,
So that **I get the same task visibility as the CLI `list` command and its filter flags (FR33, FR34)**.

**Acceptance Criteria:**

**Given** `todo serve` is running and the store has a mix of tasks
**When** the user loads the web UI in a browser
**Then** tasks are fetched from `GET /api/tasks` and rendered in a table with columns: STATUS, ID, DESCRIPTION, CREATED (IST), COMPLETE-BY (IST)
**And** filter tabs (All / Incomplete / Completed / Overdue) call `GET /api/tasks?filter=...` and update the table
**And** the active filter tab is visually highlighted
**And** OVERDUE rows display the text label "OVERDUE" — not color alone (FR38 / NFR-A2 spirit)
**And** an empty state shows a friendly message when no tasks match the current filter
**And** a visible loading indicator is shown while the fetch is in flight
**And** a visible error message is shown if the API call fails.

---

### Story 8.3: Add task form — description and complete-by input

As a **solo user**,
I want **to add a new task from the browser without opening a terminal**,
So that **I can capture tasks from any context where a browser is open (FR35)**.

**Acceptance Criteria:**

**Given** the web UI is loaded
**When** the user fills in the description field and a complete-by datetime, then submits the form
**Then** `POST /api/tasks` is called with the form values; on success, the new task appears in the task list without a full page reload
**And** the complete-by field defaults to today at 17:00 IST (matching the CLI's `EOB` sentinel concept)
**And** API validation errors (e.g. empty description) are displayed inline next to the relevant field
**And** the form clears on successful submission.

---

### Story 8.4: Toggle task complete/uncomplete inline

As a **solo user**,
I want **to click a toggle on a task row to mark it done or undo it**,
So that **I can manage completion state without leaving the browser (FR36)**.

**Acceptance Criteria:**

**Given** the task list is displayed
**When** the user clicks the toggle (checkbox or button) on an incomplete task row
**Then** `PATCH /api/tasks/{id}/complete` is called; the row STATUS updates to DONE in the UI
**When** the user clicks the toggle on a completed task row
**Then** `PATCH /api/tasks/{id}/uncomplete` is called; the row STATUS reverts to OPEN or OVERDUE as appropriate
**And** the toggle is keyboard-accessible (focusable and operable with Enter/Space)
**And** a visible error is shown if the API call fails (row reverts to previous state).

---

### Story 8.5: Delete task with confirmation

As a **solo user**,
I want **to delete a single task from the browser with a confirmation step**,
So that **I do not accidentally remove tasks (FR37)**.

**Acceptance Criteria:**

**Given** a task row is visible in the list
**When** the user clicks the delete button on a row
**Then** a confirmation prompt appears (browser `confirm()` dialog or an inline "Are you sure?" UI element)
**When** the user confirms
**Then** `DELETE /api/tasks/{id}` is called and the task is removed from the list without a full page reload
**When** the user cancels
**Then** no API call is made and the task remains in the list
**And** a visible error is shown if the DELETE call fails.

---

### Story 8.6: Overdue visual treatment and web UI accessibility pass

As a **solo user**,
I want **overdue tasks to be visually distinct in the web UI using text, not just color**,
So that **the accessibility principle from NFR-A2 ("never color alone") is honoured in the browser UI too (FR38)**.

**Acceptance Criteria:**

**Given** the task list contains at least one overdue incomplete task
**When** the user views the list in any filter that includes it
**Then** the overdue row displays the text label "OVERDUE" in the STATUS column — not just a color change
**And** color (e.g. red text or background tint) may be applied additively but is never the sole overdue signal
**And** the UI is keyboard-navigable: filter tabs, add form fields, toggle buttons, and delete buttons are all reachable by Tab key
**And** each interactive element has a visible focus indicator
**And** the page is usable with browser forced-colors mode active (no information lost when color is overridden).

---

### Story 8.7: Dark mode — default theme with user toggle and localStorage persistence

As a **solo user**,
I want **the web UI to open in dark mode by default and remember my preference**,
So that **the app is comfortable to use in low-light environments and respects my last choice across sessions**.

**Acceptance Criteria:**

**Given** the user opens the web UI for the first time (no stored preference)
**When** the page loads
**Then** dark mode is active — all surfaces use dark backgrounds (gray-900 page, gray-800 cards/header) and light text

**Given** the header contains a theme toggle button
**When** the user clicks it
**Then** the UI switches between dark and light mode instantly with no page reload
**And** the button label reflects the current mode ("☀ Light" when dark, "🌙 Dark" when light)

**Given** the user has toggled the theme
**When** the user reloads or revisits the page
**Then** the previously chosen theme is restored from `localStorage` (`theme` key, values `"dark"` / `"light"`)

**And** all interactive elements (filter tabs, form inputs, buttons) apply correctly styled dark variants
**And** status color semantics are preserved in dark mode (OVERDUE in red, DONE in muted, OPEN in green — all as text-visible variants, not color-only)
**And** `tailwind.config.js` sets `darkMode: 'class'`; the `dark` class is toggled on `<html>` by React state in `App.tsx`; no additional theme context or provider is required.