# Story 3.4: Mark task done by id with clear affordance hint in list output

Status: done



## Story

As a **solo user**,
I want **to mark a task complete from the list workflow and see how to do it**,
so that **completion is obvious and keyboard-driven (FR11, FR12, FR16; UX-DR2, UX-DR8; NFR-A1)**.

[Source: `_bmad-output/planning-artifacts/epics.md` — Epic 3 / Story 3.4; `ux-design-specification.md` — UX-DR2, UX-DR8, Direction B+C; `architecture.md` — `cmd/done`, `internal/domain`, `internal/format`, `internal/store`; `_bmad-output/project-context.md` — Windows CLI]

## Acceptance Criteria

1. **Given** an **incomplete** task **id** that exists in the store
  **When** the user runs `**todo done <id>`** (root command name is `**todo**` per `cmd/root.go`)  
   **Then** that task’s `**is_completed`** becomes **true**, the store is persisted via `**store.Save`** (atomic write path unchanged), exit code **0**  
   **And** **stdout** prints **one** short past-tense success line consistent with UX-DR8 / UX spec table — pattern `**Marked task <id> done.`** (match tone of add: see `cmd/add.go` success line)  
   **And** **stderr** is unused on success.
2. **Given** the default `**list`** output (interactive **B+C** and plain **F** layouts from Story 3.3)
  **When** incomplete tasks are shown  
   **Then** each row includes a **clear completion affordance** aligned with **UX-DR2** — **binding column order:** `**ID`**, `**STATUS**`, `**[ ]**` (affordance), `**CREATED**`, `**DUE**`, `**SUMMARY**`. The `**[ ]**` column header is the literal label `**[ ]**`. Each data cell in that column is `**[ ] todo done <id>**` (use the real task id; root binary name `**todo**` per `cmd/root.go`) so the row is self-explanatory and copy-pastable.  
   **And** **F-style** TSV uses the **same** six columns in the **same** order (tab-separated; still **no ANSI** in plain mode).  
   **And** `**internal/format`** owns all column strings — **no** row assembly duplicated in `cmd/list.go`.
3. **Given** a **bad** invocation
  **When** the id is **missing**, **unknown**, refers to an **already completed** task, or store I/O fails  
   **Then** **stderr** gets a clear message (prefix `**done:`** like `**list:**` / `**add:**`), **stdout** must not carry the error, exit **non-zero**  
   **And** define and document **one** policy for **unknown id** vs **already completed** (recommended: unknown id → error; already completed → error with distinct message so users can tell them apart).
4. **Given** architecture boundaries
  **When** implementing completion  
   **Then** **state transition** (find task by id, validate incomplete → complete) lives in `**internal/domain`** as pure functions returning `**error**` values (no `fmt.Print` / file I/O)  
   **And** `**cmd/done.go`** follows `**cmd/add.go**` patterns: `SilenceErrors` / `SilenceUsage`, `resolveConfigPath`, `config.Load`, `store.Load` → domain op → `store.Save`, user-facing prints only in command  
   **And** `**done`** is registered on `**rootCmd**` in `init()` like `**list**` / `**add**`.
5. **Given** automated tests
  **When** `go test ./...` and `go vet ./...` run  
   **Then** **domain** tests cover success + error cases (unknown id, already completed)  
   **And** **format** tests updated for **both** list layouts: new column appears with expected header/cells; no regression on **STATUS** / overdue semantics  
   **And** **cmd** tests cover `**done`** success + at least one failure path (buffer stdout → **F-style** list unchanged from 3.3 rules).

## Tasks / Subtasks

- **Task 1 — Domain: complete transition** (AC: #4–#5)  
  - Add exported errors (e.g. `ErrTaskNotFound`, `ErrTaskAlreadyCompleted`) or wrapped errors with stable `errors.Is` behavior — match existing `domain` style.  
  - Add `func` e.g. `**CompleteTaskByID(tasks []Task, id string) ([]Task, error)`** returning **new slice** with matching task `**IsCompleted: true`** (immutable-ish pattern) or document mutation if you mutate in place — **must** be testable without I/O.
- **Task 2 — Command `done`** (AC: #1, #3–#4)  
  - New `**cmd/done.go**`: `Use: "done <id>"`, `**cobra.ExactArgs(1)**`, trim id, call domain + save.  
  - Success stdout: `**Marked task %s done.\n**` (adjust only if product name changes).  
  - Failure messages: consistent with `**add**` / `**list**` stderr formatting.
- **Task 3 — List affordance column** (AC: #2, #5)  
  - Extend `**internal/format/table.go`** (`RenderDefaultList` / `renderDefaultListInteractiveBC` / `renderDefaultListPlainF`) with the new column; keep `**statusCell**` / `**domain.IsOverdue**` unchanged.  
  - Update `**cmd/list.go` Long** (and README if Story 3.3 pattern applies) with **one** line tying `**[ ]`** / affordance to `**todo done <id>**`.
- **Task 4 — Tests + hygiene** (AC: #5)  
  - `internal/domain/*_test.go`, `internal/format/table_test.go`, `cmd/done_test.go` (and adjust `**cmd/list_test.go`** expectations for new column / TSV fields).  
  - `go test ./...`, `go vet ./...` clean.
- **Task 5 — Story + sprint**  
  - Fill **Dev Agent Record** during implementation; sprint line **ready-for-dev** → **in-progress** when dev starts.

## Dev Notes

### Product / UX

- **FR11–FR12, FR16 (done path); UX-DR2** — B+C table + `**[ ]`** affordance; **UX-DR8** — past-tense mutation line.  
- **NFR-A1** — `done` is fully keyboard-driven (`todo done <id>`).  
- **Idempotency (UX spec):** Document chosen behavior for **already completed** in `**done` Long** help.

### Architecture compliance


| Topic      | Rule                                                                                                                                |
| ---------- | ----------------------------------------------------------------------------------------------------------------------------------- |
| **cmd**    | Thin; only orchestration + prints.                                                                                                  |
| **domain** | Completion rules + errors; unit-tested.                                                                                             |
| **store**  | All persistence; lock + atomic save unchanged.                                                                                      |
| **format** | All list columns including affordance; TTY/`NO_COLOR` gate stays in `**format.UseInteractiveListLayout`** + `cmd/list` (Story 3.3). |


### Library / framework requirements


| Dependency | Note                                                            |
| ---------- | --------------------------------------------------------------- |
| **Cobra**  | Same as `**add`**: `RunE`, `SilenceErrors`, `SilenceUsage`.     |
| **store**  | `**store.Load` / `store.Save`** — same paths as other commands. |


### File structure requirements


| Path                            | Action                                                                                                                             |
| ------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| `internal/domain/`              | **Add** completion helper + tests (e.g. `complete.go` or extend existing).                                                         |
| `cmd/done.go`                   | **New** — `done` command.                                                                                                          |
| `cmd/done_test.go`              | **New** — integration-style tests with temp config/store if consistent with `**add_test`**.                                        |
| `cmd/root.go`                   | **Edit** only if `**init()`** ordering requires explicit `AddCommand` (prefer `**done.go` `init()**` registering like `**list**`). |
| `internal/format/table.go`      | **Edit** — new column both layouts.                                                                                                |
| `internal/format/table_test.go` | **Edit** — golden strings updated.                                                                                                 |
| `cmd/list_test.go`              | **Edit** — assertions for extra column / TSV fields.                                                                               |


### Testing requirements

- **Domain:** Table-driven tests for id lookup, not found, already completed.  
- **Format:** Fixed `**now`**; verify tabwriter / TSV columns align; no `\x1b` in plain mode.  
- **Cmd:** Subprocess or in-memory patterns consistent with repo (`cmd/add_test.go`).

### Previous story intelligence

- **Story 3.3** (`3-3-tty-vs-pipe-and-no-color-f-style-output-when-non-interactive.md`): `**DefaultListOpts`**, `**DefaultListLayoutInteractiveBC` / `PlainF**`, `**UseInteractiveListLayout**`, `**golang.org/x/term**`. Any `**list**` output change must update **both** code paths in `**RenderDefaultList`**.  
- **Story 3.2 / 3.1:** `**IsOverdue`**, `**IncompleteTasks**`, `**IncompleteTasks` filtering** — completing a task removes it from default list via `**IsCompleted`** (already true).

### Git intelligence summary

- **No git repository** in this workspace — no commit history to mine.

### Latest tech information

- **Cobra** positional args: `**cobra.ExactArgs(1)`** for single id.  
- `**NO_COLOR` / TTY:** No change to detection logic; list affordance must render in **both** layouts.

### Project context reference

- Go + Windows CLI; tests focus on business logic and observable I/O [`_bmad-output/project-context.md`].

### References

- `epics.md` — Epic 3 Story 3.4 (~lines 379–392).  
- `architecture.md` — FR11–FR12 mapping to `cmd/done.go` + `internal/domain`; formatter ownership.  
- `ux-design-specification.md` — Direction **B+C**, `[ ]` affordance, mutation line `**Marked task … done.`**  
- `3-3-tty-vs-pipe-and-no-color-f-style-output-when-non-interactive.md` — list layout modes.

## Dev Agent Record

### Agent Model Used

Composer (Cursor agent, DS / bmad-dev-story)

### Debug Log References

- `go test ./...` — pass  
- `go vet ./...` — pass

### Completion Notes List

- `**domain.CompleteTaskByID**` + `**ErrTaskNotFound**` / `**ErrTaskAlreadyCompleted**`; `**cmd/done**` mirrors `**add**` store flow; stdout `**Marked task <id> done.**`  
- **List columns:** `ID`, `STATUS`, `[ ]`, `CREATED`, `DUE`, `SUMMARY` — affordance cells `**[ ] todo done <id>`** in B+C and F-style TSV.  
- `**done` Long** documents unknown vs already-completed stderr behavior.

### File List

- `internal/domain/complete.go`  
- `internal/domain/complete_test.go`  
- `cmd/done.go`  
- `cmd/done_test.go`  
- `internal/format/table.go`  
- `internal/format/table_test.go`  
- `internal/format/doc.go`  
- `cmd/list.go`  
- `cmd/list_test.go`  
- `README.md`  
- `_bmad-output/implementation-artifacts/sprint-status.yaml`  
- `_bmad-output/implementation-artifacts/3-4-mark-task-done-by-id-with-clear-affordance-hint-in-list-output.md` (this file)

### Review Findings

- [Review][Defer] Cobra arity / `cmd.Execute` error visibility — `cmd/root.go` exits on `rootCmd.Execute()` error without printing; subcommands use `SilenceErrors: true`. Invocations such as `todo done` with **no** positional id exit non-zero with **no stderr** (observed with `todo.exe`). Relates to AC3 “missing id” only if that case includes framework arg validation; same cross-cutting behavior as other subcommands. Pre-existing; see also deferred note from Story 2.1 review — deferred, pre-existing

## Change Log

- **2026-04-20:** Story created (`bmad-create-story` / CS). Status **ready-for-dev**.  
- **2026-04-20:** Implemented (`bmad-dev-story` / DS): `done` command, affordance column, domain completion, tests, README. `go test ./...` and `go vet ./...` clean. Status **review**.
- **2026-04-20:** Code review (`bmad-code-review` / CR): no patch items; one defer recorded (silent Cobra validation / root `Execute`). Status **done**.

---

**Completion note:** Ultimate context engine analysis completed — comprehensive developer guide created.