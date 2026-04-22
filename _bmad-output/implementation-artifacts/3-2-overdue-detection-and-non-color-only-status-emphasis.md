# Story 3.2: Overdue detection and non-color-only STATUS emphasis

Status: done



## Story

As a **solo user**,
I want **overdue open tasks to be obvious and labeled in text**,
so that **I never rely on color alone (FR8, FR9, FR10; NFR-A2; UX-DR4)**.

[Source: `_bmad-output/planning-artifacts/epics.md` — Epic 3 / Story 3.2; `prd.md` — FR8–FR10; `architecture.md` — `internal/domain/overdue.go`, `internal/format/table.go`; `ux-design-specification.md` — STATUS vocabulary; `_bmad-output/project-context.md` — Windows CLI]

## Acceptance Criteria

1. **Given** **incomplete** tasks whose `**complete_by`** instant is **strictly before** the reference **“now”** (and `**complete_by`** is **not** zero)
  **When** the default `**list`** command renders the B+C table  
   **Then** each such row’s **STATUS** column contains the plain text `**OVERDUE`** (spelling fixed; case matches UX vocabulary)  
   **And** meaning does **not** depend on ANSI color (text alone is sufficient; NFR-A2, UX-DR4).
2. **Given** **incomplete** tasks whose `**complete_by`** is **zero** (no deadline) **or** `**complete_by`** is **not** before **now**
  **When** the default `**list`** renders  
   **Then** **STATUS** shows `**OPEN`** (same label family as Story 3.1’s not-yet-overdue baseline)  
   **And** overdue vs not-yet-due is **distinguishable** from **STATUS** text alone.
3. **Given** the architecture boundary rules
  **When** overdue is determined  
   **Then** comparison logic lives in `**internal/domain`** as `**func IsOverdue(t Task, now time.Time) bool**` (per `architecture.md` Pattern Examples)  
   **And** `**cmd`** and `**format**` do **not** reimplement deadline comparison (anti-pattern: “Computing overdue inside **format** or **cmd** only”).
4. **Given** `**format.RenderDefaultList`** today hard-codes `**OPEN**` for every row (`internal/format/table.go`)
  **When** this story completes  
   **Then** the renderer takes a **reference time** (e.g. `**now time.Time`**) so STATUS reflects `**IsOverdue**`  
   **And** `**cmd/list.go`** supplies `**now**` (typically `**time.Now().UTC()**` — align with stored UTC instants in `Task`).
5. **Given** automated tests
  **When** `go test ./...` and `go vet ./...` run  
   **Then** **domain** tests cover `**IsOverdue`** boundaries: completed task (defensive), zero `**complete_by**`, past vs future deadline, same-instant edge policy **as documented in Dev Notes**  
   **And** **format** tests prove **OVERDUE** vs **OPEN** strings appear in the **STATUS** column for controlled `**now`**  
   **And** **cmd** tests (or integration tests) prove at least one **OVERDUE** row when the store fixture uses a past `**complete_by`** and a fixed `**now**`.

## Tasks / Subtasks

- **Task 1 — Domain overdue rules** (AC: #1–#3, #5)  
  - Add `internal/domain/overdue.go`: `**IsOverdue(t Task, now time.Time) bool`** with documented semantics (see Dev Notes).  
  - Unit tests in `internal/domain/overdue_test.go` (table-driven).
- **Task 2 — Format: STATUS from domain** (AC: #1, #2, #4, #5)  
  - Add exported constant e.g. `**DefaultListStatusOverdue = "OVERDUE"`** next to existing `**DefaultListStatusOpen**` in `internal/format` (or domain-exported labels — pick **one** place for UX strings; prefer **format** for stdout vocabulary).  
  - Change `**RenderDefaultList`** to `**RenderDefaultList(tasks []domain.Task, now time.Time) string**` (or `**DefaultListOpts{Now time.Time}**` if you need forward-compat for Story 3.3 — keep **cmd** thin).  
  - Replace per-row `**DefaultListStatusOpen`** with `**OPEN**` vs `**OVERDUE**` using `**domain.IsOverdue**` only (no duplicated comparison).  
  - Update `**internal/format/table_test.go**` and any `**RenderDefaultList**` callers/tests.
- **Task 3 — `cmd/list.go` wire-up** (AC: #4, #5)  
  - Pass `**time.Now().UTC()`** (or document why local wall clock) into `**RenderDefaultList**`.  
  - Keep **store load / stderr** behavior unchanged from Story 3.1.
- **Task 4 — Integration / cmd tests** (AC: #5)  
  - Extend `**cmd/list_test.go`** (or format tests) so an incomplete task with `**complete_by**` in the past yields `**OVERDUE**` in stdout when `**now**` is controlled (inject clock via test helper or `**RenderDefaultList**`-level tests if `**list**` does not accept `--now` — **do not** add user-facing `--now` unless PM asks; tests may call `**RenderDefaultList`** directly with fixed `**now**` plus domain fixtures).
- **Task 5 — Docs**  
  - `**README.md`**: one line that **STATUS** can be `**OPEN`** or `**OVERDUE**` from deadlines (optional; keep short).
- **Task 6 — Story + sprint hygiene**  
  - Fill **Dev Agent Record** during implementation; move sprint line **ready-for-dev** → **in-progress** when dev starts.

## Dev Notes

### Semantic policy (must document in code comments + tests)

- `**IsOverdue`** applies to **open** tasks: if `**t.IsCompleted`**, return `**false**` (defensive; default list should not include completed tasks).  
- If `**t.CompleteBy.IsZero()**` (no deadline), return `**false**` — STATUS stays `**OPEN**` (cannot be overdue without a deadline; aligns with “complete-by before now” in FR8).  
- **Past deadline:** recommend `**now.After(t.CompleteBy)`** in **UTC** — document whether `**complete_by` equal to `now`** counts as overdue; default **not overdue** at the exact instant (`After`, not `!Before`). Adjust only if product says otherwise.

### Epic / product context

- **Story 3.1** established `**RenderDefaultList`**, `**IncompleteTasks**`, fixed `**OPEN**` — this story **only** replaces uniform `**OPEN`** with `**OPEN`/`OVERDUE**` using domain rules.  
- **Story 3.3** will add **TTY / NO_COLOR / F-style** — do **not** implement ANSI color for overdue here; text `**OVERDUE`** satisfies UX-DR4 for this story.

### Architecture compliance


| Topic            | Rule                                                                                                        |
| ---------------- | ----------------------------------------------------------------------------------------------------------- |
| **Boundaries**   | **Time rules** in `**internal/domain`**; **table layout** in `**internal/format`**; `**cmd**` orchestrates. |
| **Anti-pattern** | No copy-paste of deadline arithmetic outside `**overdue.go`**.                                              |


### Library / framework requirements


| Dependency           | Note                                                              |
| -------------------- | ----------------------------------------------------------------- |
| **Standard library** | `**time`** — use **UTC** consistently with `**Task`** timestamps. |


### File structure requirements


| Path                              | Action                                                        |
| --------------------------------- | ------------------------------------------------------------- |
| `internal/domain/overdue.go`      | **New** — `**IsOverdue`**.                                    |
| `internal/domain/overdue_test.go` | **New** — unit tests.                                         |
| `internal/format/table.go`        | **Edit** — `**RenderDefaultList`** signature + STATUS column. |
| `internal/format/table_test.go`   | **Edit** — overdue + OPEN cases.                              |
| `cmd/list.go`                     | **Edit** — pass `**now`**.                                    |
| `cmd/list_test.go`                | **Edit** — observable `**OVERDUE`** where feasible.           |
| `README.md`                       | **Optional** one-liner.                                       |


### Testing requirements

- **Domain:** boundary table for `**IsOverdue`**.  
- **Format:** deterministic output with fixed `**now`** and crafted `**[]Task**`.  
- **Cmd:** follow Story 3.1 pattern (temp store JSON, `**todo list`**, assert stdout contains `**OVERDUE**` for past deadline).

### Previous story intelligence

- **Story 3.1** (`3-1-default-list-shows-incomplete-tasks-only-using-shared-table-formatter-b-c.md`): `**RenderDefaultList`**, `**DefaultListStatusOpen**`, `**domain.IncompleteTasks**`, interim empty = header-only. **Do not** regress filtering or load-error paths.  
- **Completion notes:** sort order `**CreatedAt`** then `**ID**`; `**FormatDisplayTime**` for dates.

### Git intelligence summary

- **No git repository** in workspace — no commit-level patterns available.

### Latest tech information

- **Go 1.26** (`go.mod`). Prefer **UTC** instants when comparing stored task times. No new third-party deps required.

### Project context reference

- Windows CLI; tests focus on **business logic** and **observable stdout** [`_bmad-output/project-context.md`].

### References

- `epics.md` — Epic 3, Story 3.2 (~lines 347–360).  
- `architecture.md` — Pattern Examples (`IsOverdue`), FR8–FR10 mapping, anti-patterns.  
- `ux-design-specification.md` — UX-DR4 non-color-only overdue.  
- `3-1-default-list-shows-incomplete-tasks-only-using-shared-table-formatter-b-c.md` — baseline table and `**OPEN`** placeholder.

## Dev Agent Record

### Agent Model Used

Composer (Cursor agent, DS / bmad-dev-story)

### Debug Log References

- `go test ./...` — pass  
- `go vet ./...` — pass

### Completion Notes List

- `**domain.IsOverdue`:** completed → false; zero `**CompleteBy`** → false; overdue iff `**now.After(CompleteBy)**` (deadline equal to `**now**` → not overdue).  
- `**format.RenderDefaultList(tasks, now)`:** `**DefaultListStatusOverdue`** + `**domain.IsOverdue**`; `**cmd/list**` passes `**time.Now().UTC()**`.  
- `**TestList_OverdueTask_ShowsOVERDUE`:** store with past `**complete_by`**; `**TestRenderDefaultList_Overdue_UsesOVERDUEStatus**` for formatter.  
- `**TestList_MixedStore_ShowsOnlyIncomplete`:** open task uses **2099** deadline so STATUS stays **OPEN** under real wall clock.

### File List

- `internal/domain/overdue.go` (new)  
- `internal/domain/overdue_test.go` (new)  
- `internal/format/table.go` (modified)  
- `internal/format/table_test.go` (modified)  
- `cmd/list.go` (modified)  
- `cmd/list_test.go` (modified)  
- `README.md` (modified)  
- `_bmad-output/implementation-artifacts/sprint-status.yaml` (modified — **in-progress** → **review**)  
- `_bmad-output/implementation-artifacts/3-2-overdue-detection-and-non-color-only-status-emphasis.md` (this file)

## Change Log

- **2026-04-19:** Story created (`bmad-create-story` / CS). Status **ready-for-dev**.  
- **2026-04-20:** Implemented (`bmad-dev-story` / DS): `IsOverdue`, `RenderDefaultList(..., now)`, list wiring, tests, README. `go test ./...` and `go vet ./...` clean. Status **review**.

---

**Completion note:** Ultimate context engine analysis completed — comprehensive developer guide created.