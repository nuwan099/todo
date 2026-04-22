# Story 3.1: Default list shows incomplete tasks only using shared table formatter (B+C)

Status: done



## Story

As a **solo user**,
I want **the default list to hide completed tasks and use a stable table with headers**,
so that **my work surface stays scannable (FR5, FR7; UX-DR1, UX-DR2)**.

[Source: `_bmad-output/planning-artifacts/epics.md` — Epic 3 / Story 3.1; `prd.md` — FR5, FR7; `architecture.md` — `internal/domain/visibility`, `internal/format`, `cmd/list.go`; `ux-design-specification.md` — default list, terminal design system; `_bmad-output/project-context.md` — Windows CLI]

## Acceptance Criteria

1. **Given** a task store containing **both** `is_completed: true` and `is_completed: false` tasks
  **When** the user runs the default `**list`** subcommand (e.g. `todo list`)  
   **Then** **only** tasks with `**is_completed == false`** appear in the output (FR5, FR7)  
   **And** **no** row in stdout represents a completed task.
2. **Given** AC #1
  **When** the table is rendered  
   **Then** rendering goes through a **single shared API** in `**internal/format`** (e.g. `RenderDefaultList` or equivalent name) that builds a **B+C-style** table: **header row** plus a **separator line** (or equivalent visual divider) below headers, consistent with UX Direction B+C [Source: `epics.md` Story 3.1; `ux-design-specification.md`; `planning-artifacts/ux-design-directions.html` — align column labels]  
   **And** column labels include **ID**, **STATUS**, **CREATED**, **DUE**, **SUMMARY** (exact spelling may match UX table; **SUMMARY** carries the task **description**).
3. **Given** AC #1–#2
  **When** timestamps appear in **CREATED** and **DUE** cells  
   **Then** they use `**format.FormatDisplayTime`** (same strings as `add` success output / Epic 3 column contract) — **no** ad-hoc `time.Format` in `cmd/list.go` [Source: `architecture.md` — shared formatter; Story `2-2-…` — `internal/format/time.go`].
4. **Given** incomplete tasks only (for STATUS semantics in this story)
  **When** a row is emitted  
   **Then** **STATUS** shows a **plain-text** label suitable for not-yet-overdue work — use `**OPEN`** (or `**OK**` per UX vocabulary) for **all** incomplete rows in **this** story; **do not** implement `**OVERDUE`** detection here — that is **Story 3.2** (`internal/domain` + STATUS text). This avoids duplicating `**IsOverdue`** in `**format**` or `**cmd**` [Source: `architecture.md` — anti-pattern “Computing overdue inside format or cmd only”; `epics.md` Story 3.2].
5. **Given** the visibility rule (incomplete-only)
  **When** code selects tasks to pass to the formatter  
   **Then** filtering lives in `**internal/domain`** (e.g. new `visibility.go` with tested pure functions), not inlined ad hoc in `cmd` [Source: `architecture.md` — FR5–FR7 → `visibility.go` + `cmd/list.go`].
6. **Given** store load succeeds
  **When** `list` runs  
   **Then** it follows the same **config resolution** and **store load** patterns as `**add`** (shared lock read path via `store.Load`, `formatStoreLoadError` on failure, **stderr** + non-zero exit). **Stdout** remains reserved for the table **only** on success [Source: `cmd/add.go`; `architecture.md` — streams].
7. **Given** automated tests
  **When** `go test ./...` and `go vet ./...` run  
   **Then** **domain** tests prove incomplete-only filtering and ordering assumptions; **format** tests prove header/column alignment and use of `FormatDisplayTime`; **cmd** tests prove observable stdout for a small fixture store (temp dir or `testdata`) — completed tasks absent from output [Source: `project-context.md` — tests focus on business logic + observable CLI].
8. **Given** **zero** incomplete tasks after filtering
  **When** the user runs `list`  
   **Then** exit code is **0** (not an error). **Friendly empty-state copy** is **Story 3.6** (UX-DR10); this story may emit **no body rows** — **interim** behavior (silent stdout vs header-only) must be **one** consistent choice documented in **Dev Agent Record** and adjusted in 3.6 if needed [Source: `epics.md` Story 3.6].

## Tasks / Subtasks

- **Task 1 — Domain visibility helpers** (AC: #1, #5, #7)  
  - Add `internal/domain/visibility.go`: e.g. `IncompleteTasks(tasks []Task) []Task` returning a **new slice** of non-completed tasks only; document sort expectation (e.g. stable by **created_at** ascending, then **id** — pick one and test).  
  - Unit tests in `internal/domain/visibility_test.go` covering all-completed, none-completed, mixed, empty input.
- **Task 2 — Shared table renderer in `internal/format`** (AC: #2, #3, #4, #7)  
  - Add `internal/format/table.go` (name may vary) exporting `**RenderDefaultList**` (or equivalent) taking `[]domain.Task` **already filtered** to incomplete + display options struct if needed later (TTY deferred to 3.3 — this story targets **interactive B+C** baseline; if TTY detection is not yet wired, default to B+C table for `list` stdout).  
  - Use `**text/tabwriter`** or manual column padding — **must not** duplicate column width logic in `cmd`.  
  - Map columns: **ID**, **STATUS** (fixed `OPEN` per AC #4), **CREATED** / **DUE** via `FormatDisplayTime`, **SUMMARY** = description (truncation deferred to Story 3.5 unless trivial ellipsis is zero-cost).  
  - Extend `internal/format/doc.go` package comment: table ownership for default + future **completed** list.  
  - Tests: golden or string-contains for header labels and absence of `FormatDisplayTime` drift.
- **Task 3 — `cmd/list.go`** (AC: #1, #2, #6, #7)  
  - New Cobra command: `Use: "list"`, `Args: NoArgs`, `SilenceErrors`/`SilenceUsage` consistent with `add`.  
  - `RunE`: `resolveConfigPath` → `config.Load` → `store.Load` → `domain.IncompleteTasks` → `format.RenderDefaultList` → `cmd.OutOrStdout()`.  
  - Register in `init()` via `rootCmd.AddCommand(listCmd)` (same pattern as `add.go`).  
  - **Do not** add `done` or mark-complete behavior — Epic 3.4.
- **Task 4 — Integration tests** (AC: #7)  
  - `cmd/list_test.go`: build JSON store with completed + incomplete tasks; assert incomplete **ids** appear, completed **ids** do not, and headers present.
- **Task 5 — README**  
  - Document `todo list` — one short subsection: incomplete-only, table columns, points to `--help` for flags (if any added later).
- **Task 6 — Story + sprint hygiene**  
  - Fill **Dev Agent Record** when implementing; update `sprint-status.yaml` story line **ready-for-dev** → **in-progress** when dev starts.

## Dev Notes

### Epic / product context

- **Story 3.2** adds `**IsOverdue`** and **OVERDUE**/**OPEN** distinction — keep **STATUS** simple here.  
- **Story 3.3** adds **TTY / NO_COLOR / F-style** — this story establishes **B+C** on stdout; do not over-build TTY branching unless trivial.  
- **Story 3.6** replaces interim empty behavior with neutral messaging.

### Architecture compliance (must follow)


| Topic          | Rule                                                                                                                        |
| -------------- | --------------------------------------------------------------------------------------------------------------------------- |
| **Boundaries** | `cmd/list.go` thin: **no** business rules beyond orchestration. **Domain** filters; **format** renders. **Store** only I/O. |
| **Streams**    | Table → **stdout**; load/config errors → **stderr** via existing helpers [Source: `cmd/storeerr.go`].                       |
| **Naming**     | JSON on disk remains **snake_case**; CLI labels **UPPER** headers per UX [Source: `architecture.md`].                       |


### Library / framework requirements


| Dependency           | Note                                                                 |
| -------------------- | -------------------------------------------------------------------- |
| **Standard library** | `text/tabwriter`, `fmt`, `strings` — **prefer no** new deps for 3.1. |
| **Cobra**            | Same as rest of CLI.                                                 |


### File structure requirements


| Path                                 | Action                                         |
| ------------------------------------ | ---------------------------------------------- |
| `cmd/list.go`                        | **New** — list command.                        |
| `cmd/list_test.go`                   | **New** — integration tests.                   |
| `internal/domain/visibility.go`      | **New** — incomplete filter (+ optional sort). |
| `internal/domain/visibility_test.go` | **New** — unit tests.                          |
| `internal/format/table.go`           | **New** — `RenderDefaultList` (or equivalent). |
| `internal/format/*_test.go`          | **New/extend** — table tests.                  |
| `internal/format/doc.go`             | **Edit** — table ownership note.               |
| `README.md`                          | **Edit** — `list` subsection.                  |


### Testing requirements

- **Domain:** pure functions, table-driven.  
- **Format:** deterministic strings; include at least one task with known `CreatedAt`/`CompleteBy` to match `FormatDisplayTime` output.  
- **Cmd:** filesystem or temp store JSON matching `store` schema version **1**.

### Previous story intelligence

- **Story 2.2** (`2-2-add-output-shows-created-and-complete-by-for-the-new-task.md`): `**FormatDisplayTime`** in `internal/format/time.go`; `**add**` stdout labels **CREATED**/**DUE** — list **DUE** column must match.  
- **Patterns:** `resolveConfigPath`, `config.Load`, `store.Load`/`Save` error formatting — mirror `**add`** for load failures.  
- **Review note:** tests should cover **stdout** shape assertions (not regex-only) per 2.2 learnings.

### Git intelligence summary

- No git repository detected in workspace — no commit-level patterns available.

### Latest tech information

- **Go 1.26** module [Source: `go.mod`]. `**text/tabwriter`** — set `tabwriter.AlignRight` selectively if needed for numeric columns; pad **SUMMARY** last for readability.

### Project context reference

- Windows CLI; file storage; unit tests emphasize **business logic** and **observable output** [Source: `_bmad-output/project-context.md`].

### References

- `epics.md` — Epic 3, Story 3.1 (lines ~331–343).  
- `prd.md` — FR5, FR7.  
- `architecture.md` — Project structure (`cmd/list.go`, `internal/format/table.go`, `visibility.go`), enforcement guidelines, FR mapping.  
- `ux-design-specification.md` — default list, terminal design system, B+C.  
- `2-2-add-output-shows-created-and-complete-by-for-the-new-task.md` — format reuse contract.

## Dev Agent Record

### Agent Model Used

Composer (Cursor agent, DS / bmad-dev-story)

### Debug Log References

- `go test ./...` — pass (2026-04-20).
- `go vet ./...` — pass (2026-04-20).

### Completion Notes List

- `**internal/domain.IncompleteTasks`:** filters `!IsCompleted`, sorts by `CreatedAt` then `ID`.
- `**format.RenderDefaultList`:** `text/tabwriter` B+C header + separator; **STATUS** = `OPEN` (`DefaultListStatusOpen`); **CREATED**/**DUE** via `FormatDisplayTime`; summary sanitizes tabs/newlines.
- **Interim empty (AC #8):** zero incomplete tasks → header + separator only, **no** `OPEN` data rows, exit **0** (friendly copy deferred to Story 3.6).
- `**cmd/list`:** mirrors `add` config/load/`formatStoreLoadError` pattern.

### File List

- `internal/domain/visibility.go` (new)
- `internal/domain/visibility_test.go` (new)
- `internal/format/table.go` (new)
- `internal/format/table_test.go` (new)
- `internal/format/doc.go` (modified)
- `cmd/list.go` (new)
- `cmd/list_test.go` (new)
- `cmd/root_test.go` (modified — help lists `list`)
- `README.md` (modified)
- `_bmad-output/implementation-artifacts/sprint-status.yaml` (modified — `3-1-…` → **done**)
- `_bmad-output/implementation-artifacts/3-1-default-list-shows-incomplete-tasks-only-using-shared-table-formatter-b-c.md` (this file)

### Review Findings

- [Review][Patch] Add `list` integration test for store load failure routing through `formatStoreLoadError` — **Resolved:** `TestList_LoadFailure_BadSchema_RoutesThroughHelper` in `cmd/list_test.go` (mirrors add test; asserts `list:` + schema message, empty stdout).
- [Review][Patch] Replace fragile `OPEN` substring assertions — **Resolved:** `assertDefaultListStdoutHeaderOnlyLines` + two-line check in `TestRenderDefaultList_ZeroTasks_HeaderOnly` (header + separator only).

## Change Log

- **2026-04-19:** Story created (`bmad-create-story` / CS). Status **ready-for-dev**.
- **2026-04-20:** Implemented (`bmad-dev-story` / DS): visibility, `RenderDefaultList`, `todo list`, tests, README. `go test ./...` and `go vet ./...` clean. Sprint status **review**.
- **2026-04-20:** Code review (`bmad-code-review` / CR): added `TestList_LoadFailure_BadSchema_RoutesThroughHelper`; replaced `OPEN` substring checks with two-line header-only assertions. `go test ./...` and `go vet ./...` clean. Sprint status **done**.

---

**Completion note:** Ultimate context engine analysis completed — comprehensive developer guide created.