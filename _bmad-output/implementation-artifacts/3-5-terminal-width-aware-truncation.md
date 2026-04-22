# Story 3.5: Terminal width-aware truncation

Status: done

## Story

As a **solo user**,
I want **long titles truncated safely before IDs and dates disappear**,
so that **narrow terminals remain usable (UX-DR11)**.

[Source: `_bmad-output/planning-artifacts/epics.md` — Epic 3 / Story 3.5; `ux-design-specification.md` — Responsive Strategy, Implementation Guidelines (COLUMNS), UX-DR1; `architecture.md` — `internal/format`; `_bmad-output/project-context.md`]

## Acceptance Criteria

1. **Given** a resolved **terminal width** (see Dev Notes — `COLUMNS`, Windows console size, or default)
  **When** a task **description** (rendered as **SUMMARY**) would exceed the space left after **fixed-priority** columns  
   **Then** **SUMMARY** is **truncated** with a clear **ellipsis** suffix (e.g. `…` or `...` — pick **one** and use consistently)  
   **And** **ID**, **STATUS**, **CREATED**, **DUE** (and any **affordance** column added by Story 3.4, if present in the tree) remain **fully visible** on the row — **never** dropped or truncated before **SUMMARY**  
   **And** truncation applies in `**internal/format`** (single pipeline for **B+C** and **F-style** per existing `RenderDefaultList` / layout split).
2. **Given** width cannot be determined reliably
  **When** the user runs `**list`** on an interactive terminal  
   **Then** behavior uses a **documented default floor** (align with UX spec: **~80 columns** as common baseline)  
   **And** the implementation **does not** silently shrink **ID**/**STATUS**/**dates** to make room for an unbounded summary.
3. **Given** `**list --help`** (and `**Long`** text as needed)
  **When** the user reads help  
   **Then** **truncation rules** are described plainly: priority order (**SUMMARY** last to shrink), **ellipsis**, reliance on `**COLUMNS`** / console width where applicable, and default when unknown.
4. **Given** automated checks
  **When** `**go test ./...`** and `**go vet ./...`** run  
   **Then** they **pass**  
   **And** tests cover **width math** and **truncation** deterministically (fixed `DefaultListOpts` / injected width — **no** flaky real terminal dependency in CI).

## Tasks / Subtasks

- **Task 1 — Width resolution API** (AC: #1–#2, #4)  
  - Add a small `**internal/format`** (or `**internal/termutil`** only if you must avoid cycles — prefer keeping everything under `**format`**) helper: effective width = `COLUMNS` env (positive integer) else `golang.org/x/term` `**GetSize`** on **stdout** when it is an `*os.File` and **TTY** **else** default **80**.  
  - Document **precedence** in code comment (env overrides probe; probe skipped when not TTY).  
  - Unit tests: env-only, invalid env ignored, default path.
- **Task 2 — Truncate SUMMARY only** (AC: #1, #4)  
  - Extend `**DefaultListOpts`** (or equivalent) with `**TerminalWidth int`** (or `**MaxLineWidth`**) passed from `**cmd/list.go`** using the helper.  
  - For **both** `renderDefaultListInteractiveBC` and `renderDefaultListPlainF`: compute **minimum** display widths for **leading** columns (after `tabwriter` / TSV field boundaries — see Dev Notes) so **SUMMARY** receives a **computed max rune width**; apply `**sanitizeSummaryCell`** first, then **truncate** to max with ellipsis.  
  - If Story **3.4** column order is present in code (**affordance** between **STATUS** and dates per 3.4 story), include that column in the **fixed** set; if not yet merged, implement against **current** headers in `table.go` and leave a **short** comment where 3.4 will extend the budget.  
  - Table tests in `**internal/format/table_test.go`**: wide vs narrow width, long description, ellipsis, assert **ID** and **STATUS** substrings unchanged.
- **Task 3 — Wire `list` command** (AC: #1–#3)  
  - `**cmd/list.go`**: resolve width once per run; pass into `**RenderDefaultList`**.  
  - Update `**list` Long** help with truncation behavior (**AC #3**).  
  - `**cmd/list_test.go`**: adjust golden strings for controlled width (set `**COLUMNS`** in test `t.Setenv` where needed).
- **Task 4 — Hygiene** (process)  
  - Mark tasks `**[x]`** when done; keep **File List** accurate; move `**sprint-status.yaml`** `**3-5-...`** → `**review`** when implementation is ready for CR (per team process).

## Dev Notes

### Product / UX

- **UX-DR11** (epics): **SUMMARY** shrinks before **ID**, **STATUS**, **timestamps**.  
- **UX spec § Responsive / Implementation Guidelines:** read `**COLUMNS`** / console width; **centralize** in table formatter; default **~80**; **degrade** description first.  
- **F-style (pipe / `NO_COLOR`):** still machine-friendly; apply **same** truncation policy when width is known so logs do not wrap unpredictably — **do not** move column logic into `**cmd`**.

### Architecture compliance


| Topic            | Rule                                                                                                           |
| ---------------- | -------------------------------------------------------------------------------------------------------------- |
| **Boundaries**   | `**cmd`:** discover stdout file + env, call `**format`**; `**format`:** all column text, ellipsis, width math. |
| **Anti-pattern** | Truncating **ID**/**dates** in `**cmd`**; per-row ad hoc `fmt.Printf` width without shared helper.             |


### Library / framework requirements


| Dependency              | Note                                                                                            |
| ----------------------- | ----------------------------------------------------------------------------------------------- |
| `**golang.org/x/term`** | Already in module graph (`go.mod` indirect); promote to **direct** if needed for `**GetSize`**. |
| **Go stdlib**           | `strconv.Atoi` for `COLUMNS`; `text/tabwriter` unchanged for B+C alignment.                     |


### File structure requirements


| Path                            | Action                                                                    |
| ------------------------------- | ------------------------------------------------------------------------- |
| `internal/format/table.go`      | **Edit** — opts, truncation, possibly extract `**truncateWithEllipsis`**. |
| `internal/format/table_test.go` | **Edit** — width/truncation cases.                                        |
| `internal/format/*_test.go`     | **New** only if splitting width helper tests keeps files small.           |
| `cmd/list.go`                   | **Edit** — width resolution + help.                                       |
| `cmd/list_test.go`              | **Edit** — env + output assertions.                                       |


### Testing requirements

- **Pure functions:** table-driven tests for `**COLUMNS` parsing** and **ellipsis truncation** edge cases (empty string, shorter than max, exactly max, Unicode — use simple multibyte case if you document rune vs byte behavior).  
- **Golden / substring:** list output must show **ellipsis** and preserved **ID** for long titles.  
- **No network**; **no** reliance on real console size in unit tests (inject width).

### Previous story intelligence

- **Story 3.4** (`3-4-mark-task-done-by-id-with-clear-affordance-hint-in-list-output.md`): if implemented, **column order** includes **affordance** — **fixed columns** for width budget **before** **SUMMARY**; do not regress **F-style** sixth field rules or `**sanitizeSummaryCell`**.  
- **Story 3.3:** `**UseInteractiveListLayout`** gates B+C vs F — truncation must apply to **both** layouts with one internal representation of “max summary width”.  
- **Stories 3.1–3.2:** **IncompleteTasks**, **STATUS** / **OVERDUE** — unchanged; truncation must **not** alter **STATUS** strings.

### Git intelligence summary

- **No git metadata** in this workspace — follow file patterns above.

### Latest tech information

- `**golang.org/x/term`**: `GetSize(fd int) (width, height, err)` — use **stdout** fd when interactive; width is **columns** for monospace layout.

### Project context reference

- Windows CLI; **tests** focus on **logic** and **observable output** [`_bmad-output/project-context.md`].

### References

- `epics.md` — Epic 3, Story 3.5 (~lines 394–407).  
- `ux-design-specification.md` — Responsive Design (bands), Implementation Guidelines (`COLUMNS`, centralize in formatter).  
- `architecture.md` — CLI boundaries, formatter ownership.  
- `internal/format/table.go` — current **B+C** / **F-style** renderers.

## Dev Agent Record

### Agent Model Used

Composer (DS / `bmad-dev-story`)

### Debug Log References

### Completion Notes List

- Implemented `**ResolveListWidthFrom`**: `**COLUMNS`** → `**term.GetSize**` on TTY `***os.File**` → **80** default (`internal/format/terminal_width.go`).
- `**DefaultListOpts.TerminalWidth`** drives `**truncateSummaryWithEllipsis`** for **B+C** (tabwriter column maxima + padding) and **F-style** (per-row prefix + tabs).
- `**cmd/list.go`** passes resolved width; `**list` Long** documents rules; `**resetRootCmdForTest`** sets `**COLUMNS=200`** so existing cmd list tests stay stable.

### File List

- `go.mod`
- `internal/format/table.go`
- `internal/format/terminal_width.go`
- `internal/format/table_test.go`
- `internal/format/terminal_width_test.go`
- `cmd/list.go`
- `cmd/root_test.go`

### Review Findings

- [Review][Patch] **B+C budget vs SUMMARY column minimum** — `maxSummaryRunesBC` (`internal/format/table.go`, `maxSummaryRunesBC`) sets the post-prefix budget to `terminalWidth - sum(col1–5) - 10`. Tabwriter’s sixth column is still at least as wide as the `SUMMARY` / `-------` header cells (7 runes). When that budget falls **below 7**, the rendered row can still be wider than `TerminalWidth` even after truncation. Consider treating `R < 7` as “no summary text” (or document unavoidable overflow for pathological widths) and add a regression test that locks the intent.
**Resolved (2026-04-20):** `maxSummaryRunesBC` returns **0** when `R < minSummaryColumnRunes` (7); `TestMaxSummaryRunesBC_ReservesMinimumSummaryColumn` added.
- [Review][Defer] **F-style width math** — `maxSummaryRunesPlainF` counts each `\t` as one rune toward the budget; many hosts render tab stops wider than one column. Acceptable for stable TSV/logs; revisit if a future story mandates visual-width–aware layout for piped output. [`internal/format/table.go` `maxSummaryRunesPlainF`] — deferred, pre-existing design tradeoff

## Change Log

- **2026-04-20:** Story created (`bmad-create-story` / CS). Status **ready-for-dev**.
- **2026-04-20:** Implementation complete (`bmad-dev-story` / DS). Status **review**.
- **2026-04-20:** Code-review patch applied (`bmad-code-review` / CR): `maxSummaryRunesBC` minimum column width + test. Status **done**.

---

**Completion note:** Ultimate context engine analysis completed — comprehensive developer guide created.