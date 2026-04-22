# Story 3.6: Empty default list state

Status: done

## Story

As a **solo user**,
I want **a friendly message when there are no open tasks**,
so that **I know the tool works and what to run next (UX-DR10)**.

[Source: `_bmad-output/planning-artifacts/epics.md` — Epic 3 / Story 3.6; `ux-design-specification.md` — UX-DR10; `_bmad-output/project-context.md`]

## Acceptance Criteria

1. **Given** **zero** incomplete tasks (store empty, missing file treated as empty after load, or all tasks completed)
  **When** the user runs the default `**list`** command successfully  
   **Then** **stdout** prints a **neutral** empty-state message (not stderr; **not** framed as an error)  
   **And** the message **suggests** creating work with `**add`**, including a copy-pastable example that matches real CLI usage (positional description + `**--complete-by`** per `cmd/add.go`)  
   **And** the process exits **0**.
2. **Given** the empty state
  **When** output is **interactive B+C** (TTY + no `NO_COLOR`) vs **F-style** (non-TTY or `NO_COLOR`)  
   **Then** both paths show the **same user-facing intent** (neutral guidance + example); formatting may differ (e.g. plain lines vs one line) but **must not** print only the table **header + separator** with **no** guidance — replace the current “header-only” empty behavior documented in `internal/format/table.go` and tests.
3. **Given** `**list --help`**
  **When** the user reads help  
   **Then** **Long** text states that an **empty incomplete list** prints this **guidance** on **stdout** (one short clause; avoid duplicating the full example if it lives in `add` help).
4. **Given** automated checks
  **When** `**go test ./...`** and `**go vet ./...`** run  
   **Then** they **pass**  
   **And** tests cover **empty incomplete** explicitly (`internal/format` + `**cmd/list_test.go`** — update `**TestList_AllCompleted_HeaderOnly`** and any helper that currently asserts “header only”; add cases for **missing store file** if stdout expectations should be pinned).

## Tasks / Subtasks

- **Task 1 — Empty state in `internal/format`** (AC: #1–#2, #4)  
  - When `**len(tasks)==0**`, `**RenderDefaultList**` returns **only** the empty-state content (no table header/separator/TSV header), unless product explicitly chooses header + message — **epics AC implies guidance-first**; implement **message-only** for zero tasks for both `**DefaultListLayoutInteractiveBC`** and `**DefaultListLayoutPlainF`**.  
  - Centralize copy in **one place** (e.g. `const` or small helper in `internal/format`) so `**list`** / `**completed`** (Epic 4) can reuse later — keep strings **consistent** with `**add`** vocabulary (`todo`, `add`, `--complete-by`).  
  - **F-style:** single-line or minimal lines **without ANSI**; safe for logs/scripts (no misleading “table” with zero rows).  
  - Update `**table_test.go`**: replace `**TestRenderDefaultList_ZeroTasks_HeaderOnly_*`** with assertions on **empty-state** text + **no** accidental table headers.
- **Task 2 — Wire & docs** (AC: #1–#3, #4)  
  - `**cmd/list.go`**: no extra branching beyond calling `**RenderDefaultList`** — behavior lives in `**format**` per architecture.  
  - Extend `**list` Long** help (**AC #3**).  
  - `**cmd/list_test.go`**: fix `**TestList_AllCompleted_HeaderOnly`** (rename if needed); assert substrings (e.g. `add`, `--complete-by`, example snippet) and exit 0; align `**assertFStyleListStdoutHeaderOnly**` / remove if obsolete.
- **Task 3 — Hygiene** (process)  
  - Mark tasks `**[x]`** when done; keep **File List** accurate; after CR-ready, move `**sprint-status.yaml`** `**3-6-...`** → `**review`** per team process.

## Dev Notes

### Product / UX

- **UX-DR10** (epics): default list empty → **stdout** message suggesting `**add`** with example — **not an error**.  
- **UX-DR10** (completed-only empty) is **Story 4.1** — keep **wording distinct** later; for **3.6**, scope is **default `list`** only.  
- **Tone:** **neutral**, reassuring (“nothing to do” / “no open tasks”), not alarming.

### Architecture compliance


| Topic            | Rule                                                                                                                |
| ---------------- | ------------------------------------------------------------------------------------------------------------------- |
| **Boundaries**   | `**internal/format`:** all list **layout** and **empty** copy for default list; `**cmd/list`:** orchestration only. |
| **Anti-pattern** | **Empty-state strings** duplicated ad hoc in `**cmd`**; **stderr** for this success path.                           |


### Library / framework requirements


| Dependency      | Note                                                                                                                                        |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| **Stdlib only** | No new deps for copy; reuse existing `**RenderDefaultList`** signature unless a narrow opt is needed — prefer **no API break** for callers. |


### File structure requirements


| Path                            | Action                                                                                                                                                           |
| ------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `internal/format/table.go`      | **Edit** — `**RenderDefaultList`** / `renderDefaultListInteractiveBC` / `renderDefaultListPlainF`: **early return** for `len(tasks)==0` with empty-state helper. |
| `internal/format/table_test.go` | **Edit** — zero-task tests → empty-state expectations.                                                                                                           |
| `cmd/list.go`                   | **Edit** — `**Long`** help clause for empty list.                                                                                                                |
| `cmd/list_test.go`              | **Edit** — all-completed + any empty-store assertions.                                                                                                           |


### Testing requirements

- **Deterministic:** no TTY dependency; table-driven `**format`** tests with fixed `**DefaultListOpts`**.  
- `**cmd` tests:** `resetRootCmdForTest` / `**COLUMNS`** as in existing list tests.  
- **Regression:** `**TestList_MixedStore_ShowsOnlyIncomplete`** unchanged behavior when tasks exist.

### Previous story intelligence

- **Story 3.5** (`3-5-terminal-width-aware-truncation.md`): **truncation** applies when `**len(tasks) > 0`**; empty list skips width/truncation math — do not require `**TerminalWidth`** for empty-state rendering.  
- **Story 3.4:** affordance column exists in table rows; **empty list** does not show per-row `**[ ] todo done`** — that is **expected**; do not resurrect header-only table for empty.  
- **Stories 3.1–3.3:** **B+C** vs **F** split unchanged for **non-empty** paths.

### Git intelligence summary

- **No git metadata** in this workspace — follow file patterns above.

### Latest tech information

- N/A — copy-only UX change.

### Project context reference

- Windows CLI; tests focus on **logic** and **observable output** [`_bmad-output/project-context.md`].

### References

- `epics.md` — Epic 3, Story 3.6 (~lines 410–422).  
- `epics.md` — UX-DR10 (Additional Requirements / UX).  
- `ux-design-specification.md` — empty-state principles if expanded beyond epics.  
- `architecture.md` — formatter ownership, `**cmd`** thin.  
- `internal/format/table.go` — current zero-task comment to replace.

## Dev Agent Record

### Agent Model Used

Composer (DS / `bmad-dev-story`)

### Debug Log References

### Completion Notes List

- `**RenderDefaultList`:** early `len(tasks)==0` → `renderDefaultListEmpty` (`internal/format/empty_default_list.go`): B+C multi-line vs F one-line; shared `**DefaultListEmptyAddExample`**.
- `**list` Long** documents empty incomplete behavior; `**cmd/list_test`:** `assertDefaultListEmptyStdoutF`, `**TestList_AllCompleted_EmptyStateMessage`**, `**TestList_MissingStoreFile_ExitZero`** stdout pin, `**TestList_Help_MentionsEmptyIncompleteList**`.

### File List

- `internal/format/empty_default_list.go`
- `internal/format/table.go`
- `internal/format/table_test.go`
- `cmd/list.go`
- `cmd/list_test.go`

## Change Log

- **2026-04-20:** Story created (`bmad-create-story` / CS). Status **ready-for-dev**.
- **2026-04-20:** Implementation complete (`bmad-dev-story` / DS). Status **review**; sprint `**3-6-empty-default-list-state`** → **review**.

---

**Completion note:** Ultimate context engine analysis completed — comprehensive developer guide created.