# Story 2.2: Add output shows created and complete-by for the new task

Status: done



## Story

As a **solo user**,
I want **to see created and complete-by times immediately after adding a task**,
so that **I can verify I typed the right deadline (FR4 on the add path)**.

[Source: `_bmad-output/planning-artifacts/epics.md` — Epic 2 / Story 2.2; `_bmad-output/planning-artifacts/prd.md` — FR3, FR4; `_bmad-output/planning-artifacts/architecture.md` — `internal/format`; `_bmad-output/planning-artifacts/ux-design-specification.md` — Task row (CREATED, complete-by), Mutation result line; `_bmad-output/project-context.md` — Windows CLI]

## Acceptance Criteria

1. **Given** a successful `add` invocation (same preconditions as Story 2.1 AC #1 — valid config, `store.Load` + `domain.NewTask` + `store.Save` all succeed)
  **When** the command prints the success feedback to **stdout**
   **Then** the output **includes** the new task’s `**id`**, `**created_at**` (as stored on the task after `NewTask`), and `**complete_by**`, each in **human-readable** form, using **labels** `**CREATED`** and `**DUE**` (same vocabulary as Epic 3 default list columns) [Source: `epics.md` Story 2.2; `ux-design-specification.md` — Task row fields; `epics.md` Story 3.1 column list; FR4].
2. **Given** AC #1
  **When** a user reads the success output
   **Then** displayed times are **consistent with the canonical display helpers** in `internal/format` (see Tasks) so Epic 3’s list table can **import the same functions** without re-deriving layouts — **no** ad-hoc `time.Format` calls scattered in `cmd/add.go` beyond calling into `format` [Source: `architecture.md` — Implementation Patterns (“shared formatter”); `ux-design-specification.md` — “Single formatter package”].
3. **Given** AC #1
  **When** the JSON on disk is loaded immediately after success (`store.Load` in a test or manual check)
   **Then** `**created_at`** and `**complete_by**` round-trip **losslessly** to the same instants as before display formatting (Additional Requirements / PRD “Timestamp fidelity”) — display formatting must not alter stored values; only **presentation** changes [Source: `epics.md` Story 2.2 “round-trip”; `prd.md` — success measures; `internal/domain/task.go` marshalling].
4. **Given** Story 2.1’s stderr/stdout contracts for **failure** paths (validation, load, save, lock) remain unchanged
  **When** any failure path runs
   **Then** behavior matches Story 2.1 — **no** new success-style timestamps on stderr; **no** regression in `formatStoreLoadError` / `formatStoreSaveError` routing [Source: Story `2-1-add-command-creates-a-task-with-description-and-complete-by.md` AC #3–#6].
5. **Given** `cmd/add_test.go` integration tests from Story 2.1
  **When** tests run after this story
   **Then** happy-path and round-trip tests **assert** the new stdout shape (not only `^Added task [a-z2-7]{8}\.\n$`) and still verify **one** task on disk with correct `CreatedAt` / `CompleteBy` instants relative to inputs — use **deterministic** `time` values where the constructor allows (domain already uses injected `now` in tests; cmd tests may continue to use wall clock but must assert **parseable** displayed times and **Load** equality within tolerance **or** refactor test to inject clock if you introduce one — **prefer** keeping tests stable: e.g. assert **substrings** `CREATED`, `DUE`, task id, and RFC3339-like timestamps parsed back to UTC) [Source: `project-context.md` — tests focus on business logic; Story 2.1 Task 5].
6. **Given** `README.md` “Add a task” subsection
  **When** a user follows the docs
   **Then** the README states that a successful `add` shows **created** and **deadline** (or **DUE**) on stdout — **one** short sentence, no duplicate of full help [Source: Story 2.1 Task 6 pattern].

## Tasks / Subtasks

- **Task 1 — Canonical display time API in `internal/format`** (AC: #1, #2)
  - Add `internal/format/time.go` (or `display.go`) exporting **one** primary function for formatting an instant for user-visible CLI output, e.g. `FormatDisplayTime(t time.Time) string`, documented as the **default human-readable layout** for MVP until config-driven display lands.
  - Contract: input times may be non-UTC; **display** must be **unambiguous** (include offset or `Z` for UTC). Recommended: format in **UTC** with a fixed layout (e.g. RFC 3339) so output matches JSON semantics and is easy to grep in tests.
  - Add **thin** helpers if useful for labels, e.g. `FormatAddSuccessLine(task domain.Task) string` **or** keep `cmd` composing `fmt.Fprintf` with `CREATED` / `DUE` + `FormatDisplayTime` — **do not** move domain rules into `format`; `format` only receives `time.Time` / strings.
  - Extend `internal/format/doc.go` package comment to state: **Epic 3** list rendering **must reuse** these helpers for CREATED/DUE columns.
- **Task 2 — Extend `cmd/add.go` success path** (AC: #1, #2, #4)
  - After successful `store.Save`, replace the single line `Added task %s.\n` with output that includes **id**, **CREATED**, and **DUE** per AC #1.
  - Prefer **one or two** stdout lines (UX: “Mutation result line”; avoid flooding the terminal). Example shape (illustrative — final copy is yours):  
  `Added task <id>. CREATED: <...> DUE: <...>`  
  or two lines: first confirmation, second indented key/value — **keep** past-tense lead (“Added task …”) per UX-DR8.
  - Import `internal/format` only; **no** duplicate timestamp formatting in `cmd`.
- **Task 3 — Tests** (AC: #3, #4, #5)
  - `internal/format/*_test.go`: unit tests for `FormatDisplayTime` — UTC normalization, known instant → fixed string.
  - `cmd/add_test.go`: update `TestAdd_HappyPath_AppendsAndConfirms` (and any regex-based test) to expect **CREATED**/**DUE** (or chosen labels) and parseable times; keep assertions that **stderr** is empty on success.
  - Add or extend a test that `**store.Load`** after add returns `CreatedAt` and `CompleteBy` equal to the intended instants (Story 2.1 already checks `CompleteBy`; extend to also assert `**CreatedAt` is non-zero** and **reasonable** if not already).
  - Run `**go test ./...`** and `**go vet ./...**` — all green before marking tasks complete.
- **Task 4 — README** (AC: #6)
  - Under `### Add a task`, add one sentence describing that successful output echoes **created** and **deadline** times using the shared display format.
- **Task 5 — Story + sprint hygiene** (Principles)
  - Fill **Dev Agent Record** (File List, Completion Notes) when implementing via `bmad-dev-story`.
  - Update `sprint-status.yaml`: this story **ready-for-dev** → **in-progress** when dev starts; **done** only after review workflow if your team uses it.

## Dev Notes

### Epic / product context

- **Story 2.1** deliberately kept success output id-only so this story could extend it. **Do not** remove the **task id** from success output — scripts and users anchor on it for future `done <id>` (Epic 3).
- **Epic 3 Story 3.1** introduces the full **B+C table** with headers **CREATED**, **DUE** — the functions introduced here are the **seed** of that column formatting.

### Architecture compliance (must follow)


| Topic          | Rule                                                                                                                                                                                                                                                                    |
| -------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Boundaries** | `cmd/add.go` stays thin: **no** overdue logic, **no** JSON marshalling. `internal/format` has **no** `store` import; may import `domain` only if you add a small DTO helper — **prefer** passing `time.Time` primitives to keep `format` dependency-free except stdlib. |
| **Streams**    | Success → **stdout** only; errors unchanged from Story 2.1 → **stderr** [Source: `architecture.md`].                                                                                                                                                                    |
| **Time**       | Stored times remain **UTC** in JSON via existing `domain`/`store` path; display uses `format` helpers [Source: `architecture.md` — Format Patterns].                                                                                                                    |


### Library / framework requirements


| Dependency           | Note                                                                            |
| -------------------- | ------------------------------------------------------------------------------- |
| **Standard library** | `time`, `fmt`, `strings` as needed. **No** new third-party deps for formatting. |


### File structure requirements


| Path                                        | Action                                         |
| ------------------------------------------- | ---------------------------------------------- |
| `internal/format/time.go` (or `display.go`) | **New** — canonical display time(s).           |
| `internal/format/*_test.go`                 | **New** — unit tests.                          |
| `internal/format/doc.go`                    | **Edit** — document reuse contract for Epic 3. |
| `cmd/add.go`                                | **Edit** — success output only.                |
| `cmd/add_test.go`                           | **Edit** — stdout assertions.                  |
| `README.md`                                 | **Edit** — one sentence on success output.     |


### Testing requirements

- **Unit tests** for `format` cover the layout deterministically.
- **Cmd tests** prove **observable** stdout and on-disk **round-trip** of timestamps (AC #3).

### Previous story intelligence

- **Story 2.1** (`2-1-add-command-creates-a-task-with-description-and-complete-by.md`): Success line today is `Added task %s.\n`; tests match regex `^Added task [a-z2-7]{8}\.\n$`. **All** of that file’s Dev Notes on **store helpers**, **validation order**, and **lock** behavior still apply; this story **only** extends the success branch after `store.Save`.
- **Story 2.1 File List** references: `cmd/add.go`, `cmd/add_test.go`, `internal/domain/task.go`, `internal/store/json_store.go`, `cmd/storeerr.go`.

### Git intelligence summary

- Recent work clusters in `cmd/`, `internal/domain/`, `internal/store/` — this story adds the first real code under `internal/format/` beyond `doc.go`.

### Latest tech information

- Go `**time.Time`** formatting: use a **fixed** layout string in one place (`FormatDisplayTime`) to avoid drift; `time.RFC3339` is acceptable for sub-second precision consistency with JSON encoding [Source: Go `encoding/json` + `time` docs].

### Project context reference

- Windows CLI; file storage; tests emphasize **business logic** and **observable CLI contract** [Source: `_bmad-output/project-context.md`].

### UX note

- **Mutation result line** — keep success **scannable**; labels **CREATED** / **DUE** match the **Task row** vocabulary [Source: `ux-design-specification.md` — Custom Components / Task row].

### References

- `epics.md` — Epic 2, Story 2.2 (lines ~310–322).
- `prd.md` — FR3, FR4, timestamp fidelity success measure.
- `architecture.md` — `internal/format`, Implementation Patterns, Format Patterns.
- `ux-design-specification.md` — Task row; Mutation result line; single formatter package.
- `2-1-add-command-creates-a-task-with-description-and-complete-by.md` — prior implementation contract.

## Dev Agent Record

### Agent Model Used

Composer (Cursor agent, DS / bmad-dev-story)

### Debug Log References

- `go vet ./...` — clean (2026-04-20).
- `go test ./...` — all packages pass.

### Completion Notes List

- Implemented `format.FormatDisplayTime` in `internal/format/time.go` (UTC, `time.RFC3339`); extended package `doc.go` for Epic 3 reuse contract.
- `cmd/add.go` success line: `Added task <id>. CREATED: <t> DUE: <t>` using only `format` for times — no `time.Format` in cmd.
- `internal/format/time_test.go`: zero time, UTC, non-UTC→UTC normalization.
- `cmd/add_test.go`: happy path asserts labels, line shape, and `CREATED`/`DUE` strings matching `FormatDisplayTime` applied to loaded task (stable vs wall-clock).
- `README.md`: one sentence on CREATED/DUE on success.

### File List

- `internal/format/time.go` (new)
- `internal/format/time_test.go` (new)
- `internal/format/doc.go` (modified)
- `cmd/add.go` (modified)
- `cmd/add_test.go` (modified)
- `README.md` (modified)
- `_bmad-output/implementation-artifacts/sprint-status.yaml` (modified — `2-2-…` → **done** after CR)
- `_bmad-output/implementation-artifacts/2-2-add-output-shows-created-and-complete-by-for-the-new-task.md` (modified — tasks, status, Dev Agent Record, Change Log)
- `cmd/add_test.go` (CR: `TestAdd_AppendsToExistingStore` asserts CREATED/DUE + empty stderr)
- `_bmad-output/implementation-artifacts/deferred-work.md` (CR defer note — Windows temp rename)

### Review Findings

- [Review][Patch] `TestAdd_AppendsToExistingStore` did not assert CREATED/DUE on stdout — AC #5 expects success-path tests to cover the new shape [`cmd/add_test.go` (append test block)] — fixed: empty stderr + CREATED/DUE label assertions.
- [Review][Defer] Intermittent Windows `rename … Access is denied` during `store.Save` atomic replace in temp dir — pre-existing store/test environment interaction; observed once on `go test`, passed on retry — deferred.

## Change Log

- **2026-04-20:** Story created (`bmad-create-story` / CS). Target: first backlog story `2-2-add-output-shows-created-and-complete-by-for-the-new-task`; status **ready-for-dev**. Ultimate context engine analysis completed — comprehensive developer guide created.
- **2026-04-20:** Story implemented (`bmad-dev-story` / DS). Added canonical `FormatDisplayTime`, extended `add` stdout with CREATED/DUE, tests + README. `go vet ./...` and `go test ./...` clean. Status **review**.
- **2026-04-20:** Code review (`bmad-code-review` / CR): Blind + Edge + Acceptance layers (inline; no git baseline). 0 `decision-needed`, 1 `patch` (applied), 1 `defer`, noise dismissed. `go vet ./...` clean; `go test ./...` pass after patch. Status **done**.