# Story 4.1: Completed-only list command

Status: done

## Story

As a **solo user**,
I want **a dedicated command that lists only completed tasks**,
so that **I can review what I finished without polluting my active list (FR6)**.

[Source: `_bmad-output/planning-artifacts/epics.md` — Epic 4 / Story 4.1; `prd.md` — FR5–FR6; `ux-design-specification.md` — UX-DR1, UX-DR10, Journey 3; `_bmad-output/project-context.md`]

## Acceptance Criteria

1. **Given** the store contains **both** completed and incomplete tasks
  **When** the user runs `**todo completed`** (command name fixed in this story — see Dev Notes)  
   **Then** **stdout** lists **only** tasks with `is_completed == true`  
   **And** output uses the **shared** `internal/format` pipeline with the **same table shape** as default `list`: columns **ID**, **STATUS**, third column (header `**[ ]`** in `list`), **CREATED**, **DUE**, **SUMMARY** (UX-DR1: change **filter**, not column vocabulary)  
   **And** **CREATED** and **DUE** (`complete_by`) use **[FormatDisplayTime]** like `list` (FR4 / PRD “visible timestamps”).
2. **Given** a completed-only row
  **When** it is rendered  
   **Then** **STATUS** shows a **completed** label (e.g. `**DONE`**) — not OPEN/OVERDUE (completed tasks are never overdue in domain rules; do not reuse `statusCell` for incomplete-only semantics without branching the view)**  
   **And the third column is visually distinct from the default-list affordance (`[ ] todo done <id>`): use a checked metaphor consistent with the same header slot (e.g. `**[x]`** or documented equivalent — pick **one** and use in both B+C and F-style).
3. **Given** **zero** completed tasks (store empty of completed rows, or all tasks open)
  **When** the user runs `**todo completed`** successfully  
   **Then** **stdout** prints a **neutral** empty state (**UX-DR10** completed-only path) — **wording MUST differ** from the default `list` empty message (see Story 3.6 / `empty_default_list.go`; do **not** copy “No open tasks” / add-example block)  
   **And** exit code is **0** (not stderr; not framed as error).
4. **Given** **layout selection** (TTY + no `NO_COLOR` vs pipe / `NO_COLOR`)
  **When** `completed` runs  
   **Then** **B+C** vs **F-style** follows the **same rules** as `cmd/list.go` via `**UseInteractiveListLayout`** and `**ResolveListWidthFrom`** (Story 3.3 / 3.5) — width/truncation applies when `**len(completed) > 0`**; empty path skips width math like default list.
5. **Given** automated checks
  **When** `**go test ./...`** and `**go vet ./...`** run  
   **Then** they **pass**  
   **And** tests cover: **mixed store** (only completed ids on stdout), **empty completed** (distinct message), **layout** (substring/golden patterns mirroring `cmd/list_test.go`), and **domain** `**CompletedTasks`** ordering.

## Tasks / Subtasks

- **Task 1 — Domain: completed slice** (AC: #1, #5)  
  - Add `**CompletedTasks(tasks []Task) []Task`** in `**internal/domain/visibility.go`**: keep only `IsCompleted`, sort stable and predictable — default: same tie-break as `**IncompleteTasks`** (**CreatedAt** ascending, then **ID** ascending). Document in a short comment.  
  - Unit tests in `**internal/domain/visibility_test.go`** (or extend existing).
- **Task 2 — Format: completed table** (AC: #1–#4)  
  - Implement `**RenderCompletedList(tasks []domain.Task, opts DefaultListOpts) string`** in `**internal/format`** (new file e.g. `**completed_list.go`** or extend `**table.go`** if cleaner): **reuse** truncation (`TerminalWidth`, `**truncateSummaryWithEllipsis`**), tabwriter / TSV structure parallel to `**renderDefaultListInteractiveBC`** / `**renderDefaultListPlainF**`, with **DONE** + completed affordance column.  
  - `**renderCompletedListEmpty(layout)`**: neutral copy for “no completed tasks” — distinct strings from `**renderDefaultListEmpty`**; optional small `**const`**s in `**empty_completed_list.go`** for reuse.  
  - Table tests: non-empty rows, narrow width, empty completed.
- **Task 3 — Command: `completed`** (AC: #1–#5)  
  - Add `**cmd/completed.go**`: mirror `**runList**`: `**resolveConfigPath**`, `**config.Load**`, `**store.Load**`, `**format.ResolveListWidthFrom**`, `**UseInteractiveListLayout**`, then `**domain.CompletedTasks**`, then `**format.RenderCompletedList**`.  
  - `**init**`: `**rootCmd.AddCommand(completedCmd)**` (ensure `**root.go**` picks it up via shared `init` in `**cmd**` package).  
  - `**Use:**` `**completed**`, **Short/Long** describing purpose; Long should mention **filter vs list**, **stdout empty state**, **column parity** with `**list`**, **layout** rules — **full** hierarchical help is Epic **5.1**; keep Long honest and non-duplicative.
- **Task 4 — Tests** (AC: #5)  
  - `**cmd/completed_test.go`**: patterns from `**cmd/list_test.go`** (`resetRootCmdForTest` if used, temp store, `**COLUMNS**`, F-style vs B+C assertions).
- **Task 5 — Hygiene** (process)  
  - Mark tasks `**[x]`** when done; keep **File List** accurate; move `**sprint-status.yaml`** story key → `**review`** when implementation ready for CR.

## Dev Notes

### Product / UX

- **UX-DR1:** one formatter owns columns — **no** ad hoc `fmt.Printf` rows in `**cmd`**.  
- **UX-DR10:** completed-only empty ≠ default list empty (Story **3.6** explicitly reserved **4.1** wording).  
- **PRD FR6 / FR5:** default `**list`** hides completed; `**completed`** shows **only** completed — verify with mixed-store test.

### Architecture compliance


| Topic            | Rule                                                                                                                         |
| ---------------- | ---------------------------------------------------------------------------------------------------------------------------- |
| **Boundaries**   | `**cmd/completed.go`:** orchestration only; `**internal/format`:** all table/empty text; `**internal/domain`:** filter/sort. |
| **Anti-pattern** | Duplicating column/truncation logic in `**cmd`**; reusing **“No open tasks”** copy for completed empty state.                |


### Library / framework requirements


| Dependency                   | Note                                                                                                                                                     |
| ---------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Stdlib + existing module** | Same as `**list`** — `**text/tabwriter`**, existing `**golang.org/x/term`** path via `**ResolveListWidthFrom**`. No new third-party deps for this story. |


### File structure requirements


| Path                                                                  | Action                                                    |
| --------------------------------------------------------------------- | --------------------------------------------------------- |
| `internal/domain/visibility.go`                                       | **Edit** — `**CompletedTasks`**.                          |
| `internal/domain/visibility_test.go`                                  | **Edit** — tests for `**CompletedTasks`**.                |
| `internal/format/table.go` or new `internal/format/completed_list.go` | **Add/Edit** — `**RenderCompletedList`**, shared helpers. |
| `internal/format/*_test.go`                                           | **Edit** — completed render + empty.                      |
| `cmd/completed.go`                                                    | **New** — Cobra command + `**RunE`**.                     |
| `cmd/completed_test.go`                                               | **New** — integration tests.                              |


### Testing requirements

- **Deterministic:** fixed `**DefaultListOpts`**, `**t.Setenv("COLUMNS", ...)`** where needed; no real TTY dependency.  
- **Domain:** ordering and filter **without** I/O.  
- **Cmd:** stdout/stderr separation on errors (load failures → same **stderr** discipline as `**list`** via existing `**formatStoreLoadError`** pattern).

### Previous story intelligence

- **Story 3.6** (`3-6-empty-default-list-state.md`): centralized empty copy; `**completed`** empty must be **separate** strings — consider `**empty_completed_list.go`** mirroring `**empty_default_list.go`**.  
- **Story 3.5:** `**TerminalWidth`** / ellipsis — apply to **non-empty** completed table only.  
- **Story 3.3 / 3.4:** layout and affordance columns — **completed** third column is **not** `**[ ] todo done id`**.  
- **Story 3.1–3.2:** **STATUS** vocabulary — extend with **DONE** for this view only.

### Git intelligence summary

- **No useful git history** in workspace — follow file patterns above.

### Latest tech information

- N/A — composition of existing `**internal/format`** and `**cmd/list`** patterns.

### Project context reference

- Windows CLI; tests focus on **logic** and **observable output** [`_bmad-output/project-context.md`].

### References

- `epics.md` — Epic 4, Story 4.1 (~lines 425–444).  
- `prd.md` — FR5–FR6, completed visibility.  
- `architecture.md` — `**cmd/completed.go`**, `**visibility.go`**, shared formatter (FR5–FR7 mapping).  
- `ux-design-specification.md` — UX-DR1, UX-DR10, “same columns / change filter”.  
- `cmd/list.go`, `internal/format/table.go`, `internal/format/empty_default_list.go` — patterns to mirror.

## Dev Agent Record

### Agent Model Used

Composer (DS / `bmad-dev-story`)

### Debug Log References

### Completion Notes List

- `**domain.CompletedTasks`:** same sort as incomplete filter; tests for empty, none completed, mixed, tie-break by ID.
- `**format.RenderCompletedList`:** `DONE` + `[x]`, shared truncation/width; `**empty_completed_list.go`** distinct from default list empty copy.
- `**cmd/completed`:** mirrors `**list`** store/config/layout wiring; `**cmd/completed_test.go`** mixed store, empty, `NO_COLOR`, bad schema.

### File List

- `internal/domain/visibility.go`
- `internal/domain/visibility_test.go`
- `internal/format/completed_list.go`
- `internal/format/completed_list_test.go`
- `internal/format/empty_completed_list.go`
- `internal/format/doc.go`
- `cmd/completed.go`
- `cmd/completed_test.go`
- `_bmad-output/implementation-artifacts/sprint-status.yaml`
- `_bmad-output/implementation-artifacts/4-1-completed-only-list-command.md`

### Review Findings

- [Review][Patch] Add PlainF narrow-width truncation test for `RenderCompletedList` [`internal/format/completed_list_test.go`] — AC4 requires width/truncation when `len(completed) > 0` for both B+C and F-style; `TestRenderCompletedList_NarrowWidth_TruncatesSummary_BC` exists; add a `DefaultListLayoutPlainF` test that asserts ellipsis (or bounded summary width) for a long summary at a fixed `TerminalWidth`, mirroring the BC case.

## Change Log

- **2026-04-20:** Implementation (`bmad-dev-story` / DS): completed command, domain filter, format render + tests; story and sprint → **review**.
- **2026-04-20:** Code review: added `TestRenderCompletedList_NarrowWidth_TruncatesSummary_PlainF`; story and sprint → **done**.

---

**Completion note:** Ultimate context engine analysis completed — comprehensive developer guide created.