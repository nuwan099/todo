# Story 3.3: TTY vs pipe and NO_COLOR: F-style output when non-interactive

Status: done

## Story

As a **solo user**,
I want **piped or `NO_COLOR` runs to avoid ANSI and keep columns stable**,
so that **scripts and logs stay clean (UX-DR3; UX-DR13)**.

[Source: `_bmad-output/planning-artifacts/epics.md` — Epic 3 / Story 3.3; `ux-design-specification.md` — UX-DR3, UX-DR13, Direction F; `architecture.md` — `internal/format`, TTY/`NO_COLOR`; `_bmad-output/project-context.md` — Windows CLI]

## Acceptance Criteria

1. **Given** the environment variable `**NO_COLOR`** is set to any non-empty value **or** **stdout** is **not** a TTY (e.g. redirected to a file or pipe)
  **When** the user runs `**list`**  
   **Then** **no ANSI** escape sequences are written to **stdout** (must hold even if a future story adds color for interactive mode)  
   **And** output uses **F-style** layout: **stable machine-friendly columns** — **tab-separated** fields per UX Direction **F** (same column order and semantics as the interactive table: **ID**, **STATUS**, **CREATED**, **DUE**, **SUMMARY**)  
   **And** **STATUS** still reflects `**OPEN`** vs `**OVERDUE`** via `**domain.IsOverdue**` (Story 3.2 semantics unchanged; UX-DR3 “non-ambiguous without color”).
2. **Given** **stdout** **is** a TTY **and** `**NO_COLOR`** is **unset** (empty)
  **When** the user runs `**list`**  
   **Then** output remains the **B+C** interactive table (**header** + `**--`** separator row + `**tabwriter`**-aligned rows) as implemented today  
   **And** behavior matches **UX-DR2** primary work surface.
3. **Given** the architecture boundary rules
  **When** TTY / `NO_COLOR` is evaluated  
   **Then** **detection** (environment + whether stdout is a terminal) lives in `**cmd`** or a small `**internal/format`** helper that does **not** embed domain rules — **overdue** logic stays in `**internal/domain`** only.
4. **Given** automated tests
  **When** `go test ./...` and `go vet ./...` run  
   **Then** **format** tests prove **F-style** vs **B+C** output for controlled inputs (fixed `**now`**, crafted `**[]domain.Task`**)**  
   **And tests cover `**NO_COLOR`** set vs unset (where feasible without a real TTY) **and/or** document that **non-terminal stdout** paths use F-style  
   **And** **cmd** tests updated so expectations match **non-TTY** stdout in the test harness (e.g. `bytes.Buffer` is **not** a TTY → **F-style** unless you inject a TTY fake — prefer updating assertions to F-style for buffer-based runs).

## Tasks / Subtasks

- **Task 1 — Layout mode API** (AC: #1–#3)  
  - Introduce an explicit **list layout** enum or options struct (e.g. `DefaultListOpts` with `Now time.Time` and `Layout` `InteractiveBC` vs `PlainF`) in `internal/format`.  
  - Implement `**RenderDefaultListPlain`** or `**RenderDefaultList(tasks, opts)`** so **B+C** and **F** share **one** place for column order and **STATUS** strings (`DefaultListStatusOpen` / `DefaultListStatusOverdue`); **no** duplicated row-building between commands.
- **Task 2 — F-style rendering** (AC: #1)  
  - **F-style** rows: **TSV** — literal **tab** between columns, **Unix `\n`** line endings; **sanitize** summary like today (no raw tabs/newlines in cells).  
  - Include a **single header line** `ID\tSTATUS\tCREATED\tDUE\tSUMMARY\n`; **omit** the decorative `--` separator row (Direction F: scripting-friendly).  
  - Reuse `**FormatDisplayTime`** (or the same display strings as B+C) for **CREATED**/**DUE** so times stay consistent across modes.
- **Task 3 — TTY + `NO_COLOR` gate** (AC: #1–#3)  
  - Add `**internal/format/tty.go`** (or equivalent name per repo) with a function such as `**UseInteractiveListLayout(stdout *os.File, noColor bool) bool`**: interactive iff **TTY** and **not** `NO_COLOR`.  
  - `**NO_COLOR`**: treat as enabled when `os.Getenv("NO_COLOR") != ""` ([no-color.org](https://no-color.org/) convention).  
  - **TTY**: use `**golang.org/x/term`** `**IsTerminal(int(fd))`** on **stdout**’s file descriptor when `**stdout` is `*os.File`**; if `**cmd`’s output** is not an `*os.File` (e.g. tests use `bytes.Buffer`), treat as **non-TTY** → **F-style** (matches “piped/scripted” behavior).  
  - Wire `**cmd/list.go`**: resolve layout → call `**format.Render...`** with `**opts**`.
- **Task 4 — Tests + cmd alignment** (AC: #4)  
  - Update `**internal/format/table_test.go`**: golden-style string compares for **both** layouts; assert **no** `\x1b` in plain mode.  
  - Update `**cmd/list_test.go`**: buffer stdout implies F-style — adjust `**assertDefaultListStdoutHeaderOnlyLines`** (and similar) to **F** header/row rules **or** call `**format.Render...`** directly where integration needs B+C.  
  - Add at least one test with `**t.Setenv("NO_COLOR", "1")`** if stdout is still non-TTY (redundant but documents policy).
- **Task 5 — Docs** (AC: #1–#2)  
  - `**README.md`** or `**--help`** text for `**list**`: one short note that **piped** / `**NO_COLOR`** output uses **tab-separated** columns (optional; keep brief).
- **Task 6 — Story + sprint hygiene**  
  - Fill **Dev Agent Record** during implementation; move sprint line **ready-for-dev** → **in-progress** when dev starts.

## Dev Notes

### Product / UX

- **UX-DR3:** Non-TTY or `NO_COLOR` → **no ANSI**; **F-style** stable columns for pipes/scripts.  
- **UX-DR13:** Consistent **terminal contract** — stdout remains the **result** stream; errors unchanged on stderr.  
- **Direction F** (`ux-design-specification.md`, `ux-design-directions.html`): **TSV-style**, same semantics as B+C, **not** the primary interactive view.  
- **Story 3.2** explicitly deferred **ANSI color** — this story establishes the **gate** so future color **only** applies in **interactive B+C** mode.

### Architecture compliance


| Topic            | Rule                                                                                                                                                                                             |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **Boundaries**   | `**internal/domain`:** `IsOverdue`, `IncompleteTasks` only. `**internal/format`:** all list column text and layout modes. `**cmd`:** config, store load, **stdout** kind + **env**, then render. |
| **Anti-pattern** | Duplicating row formatting in `**cmd`**; implementing F as a second copy-pasted loop outside `**format`**.                                                                                       |


### Library / framework requirements


| Dependency              | Note                                                                                              |
| ----------------------- | ------------------------------------------------------------------------------------------------- |
| `**golang.org/x/term**` | `**IsTerminal**` for stdout; `go get golang.org/x/term` (compatible with **Go 1.26** / `go.mod`). |
| **Standard library**    | `**os`**, `**os/exec` N/A** — use `**os.Getenv`** for `NO_COLOR`.                                 |


### File structure requirements


| Path                            | Action                                                                                                   |
| ------------------------------- | -------------------------------------------------------------------------------------------------------- |
| `internal/format/table.go`      | **Edit** — split or parameterize **B+C** vs **F** rendering.                                             |
| `internal/format/tty.go` (new)  | **New** — TTY + `NO_COLOR` helpers (or place helpers next to table if preferred — keep **one** package). |
| `internal/format/table_test.go` | **Edit** — dual-layout tests.                                                                            |
| `cmd/list.go`                   | **Edit** — choose layout, pass **opts**.                                                                 |
| `cmd/list_test.go`              | **Edit** — assertions for **F-style** under test stdout.                                                 |
| `go.mod` / `go.sum`             | **Edit** — add `**x/term`** if not already present.                                                      |


### Testing requirements

- **Format:** deterministic tests with fixed `**now`**; verify **F** output is **tab-delimited** and contains **OVERDUE** when domain says overdue.  
- **ANSI:** `strings.Contains(out, "\x1b")` must be **false** for plain mode tests (guardrail for future styling).  
- **Cmd:** existing tests use `**bytes.Buffer`** → expect **F-style** after implementation unless you add a dedicated TTY integration test (out of scope unless trivial).

### Previous story intelligence

- **Story 3.2** (`3-2-overdue-detection-and-non-color-only-status-emphasis.md`): `**RenderDefaultList(tasks, now)`**, `**IsOverdue`**, `**DefaultListStatusOpen`/`Overdue**`. **Do not** break overdue semantics; **add** layout selection around the same render pipeline.  
- **Story 3.1:** `**IncompleteTasks`**, column headers — **F** must keep the **same vocabulary**.

### Git intelligence summary

- **No git repository** in workspace — no commit-level patterns available.

### Latest tech information

- `**NO_COLOR`:** informal standard — any value disables color styling.  
- `**golang.org/x/term`:** `func IsTerminal(fd int) bool` — use with `**syscall.Stdout`** or `**os.Stdout.Fd()`** when `**OutOrStdout()**` is the real `**os.Stdout**`.

### Project context reference

- Windows CLI; **tests** focus on **logic** and **observable stdout** [`_bmad-output/project-context.md`].

### References

- `epics.md` — Epic 3, Story 3.3 (~lines 363–376).  
- `architecture.md` — `internal/format/table.go`, TTY/`NO_COLOR`, `cmd/list.go` calls `format.RenderDefaultList(tasks, opts)`.  
- `ux-design-specification.md` — UX-DR3, UX-DR13, Direction **F**, TTY/style gate table.  
- `3-2-overdue-detection-and-non-color-only-status-emphasis.md` — `**RenderDefaultList`**, `**IsOverdue`**.

## Dev Agent Record

### Agent Model Used

Composer (Cursor agent, DS / bmad-dev-story)

### Debug Log References

- `go test ./...` — pass  
- `go vet ./...` — pass

### Completion Notes List

- `**DefaultListOpts**` + `**DefaultListLayoutInteractiveBC**` / `**DefaultListLayoutPlainF**`; shared `**statusCell**` via `**domain.IsOverdue**`.  
- `**UseInteractiveListLayout**` + `**golang.org/x/term**`. `**cmd**`: non-`*os.File` stdout → F-style; `**NO_COLOR**` non-empty → F-style.  
- `**TestList_NO_COLOR_StillPlainFOnBuffer**` documents `**NO_COLOR**` policy with buffer stdout.

### File List

- `internal/format/table.go`  
- `internal/format/table_test.go`  
- `internal/format/tty.go`  
- `internal/format/tty_test.go`  
- `internal/format/doc.go`  
- `cmd/list.go`  
- `cmd/list_test.go`  
- `README.md`  
- `go.mod`  
- `go.sum`  
- `_bmad-output/implementation-artifacts/sprint-status.yaml`  
- `_bmad-output/implementation-artifacts/3-3-tty-vs-pipe-and-no-color-f-style-output-when-non-interactive.md` (this file)

## Change Log

- **2026-04-20:** Story created (`bmad-create-story` / CS). Status **ready-for-dev**.  
- **2026-04-20:** Implemented (`bmad-dev-story` / DS): `DefaultListOpts`, F-style TSV, TTY/`NO_COLOR` gate, tests, README + `list` long help. `go test ./...` and `go vet ./...` clean. Status **review**.  
- **2026-04-21:** Code review (`bmad-code-review` / CR): clean — ACs satisfied; no repo git diff (reviewed implementation vs story). Status **done**.

---

**Completion note:** Ultimate context engine analysis completed — comprehensive developer guide created.