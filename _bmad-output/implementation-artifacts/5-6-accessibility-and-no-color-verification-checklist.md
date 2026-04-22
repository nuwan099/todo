# Story 5.6: Accessibility and NO_COLOR verification checklist

Status: done

## Story

As a **solo user**,
I want **keyboard-only flows and text-only overdue cues verified before release**,
so that **the MVP meets the accessibility bar we set (NFR-A1, NFR-A2; UX-DR12)**.

[Source: `_bmad-output/planning-artifacts/epics.md` — Epic 5 / Story 5.6; `prd.md` — NFR-A1, NFR-A2; `ux-design-specification.md` — UX-DR12; `_bmad-output/project-context.md`]

## Acceptance Criteria

1. **Given** documented manual test steps **or** automated checks that cover the release bar
  **When** a reviewer runs `**add` → `list` → `done` → `completed`** using **keyboard only** (no pointing device)  
   **Then** each step is achievable from the shell per **NFR-A1** (invoke CLI, pass flags/args, read output, run next command)  
   **And** **help** remains reachable without mouse (e.g. `.\todo.exe --help`, subcommand `--help`).
2. **Given** the same checklist context
  **When** `**NO_COLOR`** is set to any non-empty value and the user runs `**list`** (and `**completed`** where overdue/completed semantics matter)  
   **Then** **overdue** for open tasks remains obvious from **plain text** (e.g. **STATUS** column **OVERDUE** / agreed labels per `internal/format`) — **not** color-only **(NFR-A2, UX-DR12)**  
   **And** **stdout** contains **no ANSI escape sequences** for those commands (align with existing `TestList_NO_COLOR_StillPlainFOnBuffer`, `TestCompleted_NO_COLOR_StillPlainFOnBuffer`).
3. **Given** regression need
  **When** the checklist is finalized  
   **Then** results and **pass/fail** (or sign-off date) are recorded in `**README.md`** **or** a file under `**docs/`** (new file acceptable, e.g. `docs/accessibility-verification.md`) so future releases can repeat the same steps  
   **And** the doc names the **exact commands**, **environment** (`NO_COLOR`), and **what “pass” means** for each row.
4. **Given** whole-product NFR spot-checks (epics wording)
  **When** practical on a **developer-class Windows** machine  
   **Then** document how to **spot-check** **NFR-P1** (default interactive `**list`** + `**done`** under **1s** at **P95** feel with up to **~500** tasks — exclude AV/shell noise) and **NFR-P3** (cold start under **2s** at P95 to first useful output)  
   **And** treat failures as **investigate / file issue** — this story **does not** require a CI perf lab; **documentation + honest “not measured”** is acceptable if hardware variance blocks measurement.
5. **Given** quality bar
  **When** `go test ./...` and `go vet ./...` run after any new test/doc code  
   **Then** they pass  
   **And** if you add automated coverage, prefer **targeted** tests (e.g. explicit `**NO_COLOR` + overdue** row on a non-TTY stdout) over duplicating entire formatter suites — reuse patterns in `cmd/list_test.go`, `internal/format/table_test.go`.

## Tasks / Subtasks

- **Task 1 — Inventory existing automated guardrails** (AC: #2, #5)  
  - Confirm `**internal/format/tty.go`** — `UseInteractiveListLayout` disables B+C when `**NO_COLOR`** or non-terminal stdout.  
  - List tests that already assert **no ANSI**, **OVERDUE** text, F-style: `cmd/list_test.go` (`TestList_NO_COLOR_*`, `TestList_OverdueTask_ShowsOVERDUE`), `cmd/completed_test.go`, `internal/format/table_test.go`.  
  - Identify gap: overdue + **explicit `NO_COLOR`** in `**cmd**` integration (optional if formatter tests already cover F-style overdue — justify in Dev Agent Record if skipped).
- **Task 2 — Author verification doc** (AC: #1, #3, #4)  
  - Add `**docs/accessibility-verification.md`** (or a clearly named sibling) with: **keyboard-only** script (PowerShell examples using `.\todo.exe`, isolated `--config` + temp store if needed), `**NO_COLOR=1`** (or `$env:NO_COLOR=1`) steps for `**list` / `completed`**, **expected substrings** (e.g. `OVERDUE`, no `\x1b`), and a **sign-off table** (date, version/git SHA, pass/fail).  
  - Add **NFR-P1 / NFR-P3** spot-check subsection: e.g. `Measure-Command { .\todo.exe … }` notes, ~500-task store generation approach (`go test` temp data or documented script), caveats for P95.  
  - Link from `**README.md`** (short “Accessibility verification” anchor) to the doc.
- **Task 3 — Optional test tightening** (AC: #2, #5)  
  - If Task 1 found a gap, add **one** focused test (e.g. `TestList_NO_COLOR_Overdue_ShowsOVERDUEInOutput`) — temp config+store, `t.Setenv("NO_COLOR","1")`, assert `**format.DefaultListStatusOverdue`** in stdout and no ESC bytes.  
  - Run `**go test ./...`** / `**go vet ./...`**.
- **Task 4 — Close out** (AC: #3–#5)  
  - Ensure **Dev Agent Record** lists files touched.  
  - No decorative Unicode in **new** user-facing strings (UX-DR12).

## Dev Notes

### Product / UX

- **NFR-A1:** Core flows (**add**, **list**, **complete**, **view completed**, **help**) operable **without a pointing device** — for this CLI, “keyboard-only” means **shell + executable**; document that as the validation scope.  
- **NFR-A2 / UX-DR12:** **NO_COLOR** run must leave **overdue** obvious from **text**; **STATUS** labels (**OPEN** / **OVERDUE**) are the contract — see `**internal/format/table.go`** `DefaultListStatusOverdue`.  
- **UX-DR3 alignment:** Non-TTY or **NO_COLOR** ⇒ **F-style** / no ANSI — already implemented in `**cmd/list.go`**, `**cmd/completed.go`**.

### Architecture compliance


| Topic          | Rule                                                                                                 |
| -------------- | ---------------------------------------------------------------------------------------------------- |
| **Formatting** | `**internal/format`** owns table/render rules; `**cmd/`** wires TTY/**NO_COLOR** and stdout buffers. |
| **Streams**    | Success → **stdout**; errors → **stderr** (unchanged from Epic 5).                                   |
| **Docs**       | Prefer `**docs/`** for long checklist; `**README`** only needs a pointer.                            |


### Library / framework requirements


| Dependency                 | Version / note                                              |
| -------------------------- | ----------------------------------------------------------- |
| **github.com/spf13/cobra** | **v1.10.2** (`go.mod`) — unchanged.                         |
| **golang.org/x/term**      | Used for `term.IsTerminal` in `**internal/format/tty.go`**. |


### File structure requirements


| Path                                                  | Action                                                                |
| ----------------------------------------------------- | --------------------------------------------------------------------- |
| `docs/accessibility-verification.md` (or chosen name) | **Add** — checklist + NFR spot-check instructions.                    |
| `README.md`                                           | **Edit** — link to verification doc.                                  |
| `cmd/list_test.go` (optional)                         | **Edit** — only if adding explicit NO_COLOR+overdue integration test. |


### Testing requirements

- Do **not** weaken existing tests; new tests should **add** coverage for the stated gap only.  
- Run `**go test ./...`** after edits.

### Previous story intelligence

- **5.5** (`5-5-mutation-feedback-consistency-pass.md`): `**cmd/mutation_feedback.go`** — mutation **stdout** wording normalized; this story **does not** change mutation tone unless a checklist run exposes a **contradiction** with accessibility wording (unlikely).  
- **3.3** (`3-3-tty-vs-pipe-and-no-color-f-style-output-when-non-interactive.md`): **NO_COLOR** / non-TTY **F-style** baseline — build the verification doc on top of that behavior.  
- **3.2** (**overdue** emphasis): list **STATUS** already encodes overdue in **text**; verification confirms it under **NO_COLOR**.

### Git intelligence summary

- Git metadata unavailable in this workspace session — rely on file inventory above.

### Latest tech information

- **Go 1.26** (`go.mod`).  
- **NO_COLOR** convention: non-empty env disables styling (aligned with `cmd/list.go` `os.Getenv("NO_COLOR") != ""`).

### Project context reference

- Windows CLI only; stdin/stdout/stderr semantics for scripts `[_bmad-output/project-context.md](../project-context.md)`.

### References

- `epics.md` — Epic 5, Story 5.6 (~lines 532–544).  
- `prd.md` — NFR-A1, NFR-A2, NFR-P1, NFR-P3.  
- `ux-design-specification.md` — UX-DR12, keyboard/color sections (~lines 681–704).  
- `architecture.md` — Accessibility, `internal/format/` boundaries.  
- `internal/format/tty.go`, `internal/format/table.go` — **TTY / NO_COLOR** and **OVERDUE** constants.  
- `cmd/list.go`, `cmd/completed.go` — runtime **NO_COLOR** wiring.

## Dev Agent Record

### Agent Model Used

Composer (Cursor agent)

### Debug Log References

### Completion Notes List

- **Task 1:** Confirmed `UseInteractiveListLayout` returns false when `noColor` is true or stdout nil; `cmd/list.go` / `cmd/completed.go` set `noColor := os.Getenv("NO_COLOR") != ""`. Existing tests: `TestList_NO_COLOR_StillPlainFOnBuffer`, `TestList_OverdueTask_ShowsOVERDUE` (buffer ⇒ non-TTY; no explicit `NO_COLOR`), `TestCompleted_NO_COLOR_StillPlainFOnBuffer`, `internal/format/table_test.go` overdue F/B+C. **Gap:** no `cmd` test combined explicit `NO_COLOR` with overdue open task — addressed in Task 3.
- **Task 2:** Added `docs/accessibility-verification.md` (keyboard-only PowerShell script, `NO_COLOR` steps, substring/ANSI checks, sign-off table, NFR-P1/P3 spot-check notes). Linked from `README.md` under **Accessibility verification**.
- **Task 3:** Added `TestList_NO_COLOR_Overdue_ShowsOVERDUEInOutput` in `cmd/list_test.go`. `go test ./...` and `go vet ./...` pass.

### File List

- `docs/accessibility-verification.md`
- `README.md`
- `cmd/list_test.go`
- `_bmad-output/implementation-artifacts/sprint-status.yaml`

### Review Findings

- [x] [Review][Patch] Section 2 overdue-task prerequisite buried in parenthetical — false-pass risk [docs/accessibility-verification.md, Section 2, Step A]
- [x] [Review][Patch] "Copy" wording in Section 1 Step 4 implies mouse use in keyboard-only flow [docs/accessibility-verification.md, Section 1, table row Step 4]

## Change Log

- 2026-04-20: Story created (ready-for-dev) — accessibility + NO_COLOR verification checklist, optional tests, docs — Ultimate context engine analysis completed - comprehensive developer guide created
- 2026-04-20: Implementation complete — verification doc, README link, `TestList_NO_COLOR_Overdue_ShowsOVERDUEInOutput`; sprint status → review
- 2026-04-21: Code review passed — 2 doc patches applied (Section 2 overdue setup scaffolded, "Copy" wording fixed); sprint status → done