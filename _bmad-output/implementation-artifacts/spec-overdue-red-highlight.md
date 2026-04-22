---

## title: 'Overdue tasks red highlight (interactive default list)'

type: 'feature'
created: '2026-04-21'
status: 'done'
baseline_commit: 'NO_VCS'
context:

- '{project-root}/_bmad-output/project-context.md'

## Intent

**Problem:** The default list already shows `OVERDUE` in the STATUS column, but users want overdue tasks to stand out more clearly in the terminal.

**Approach:** On the interactive B+C table (TTY and `NO_COLOR` unset), wrap each overdue task row in standard red foreground ANSI so the full row reads as highlighted. Keep plain text semantics unchanged: the visible `OVERDUE` label remains the authoritative signal; color is additive only.

## Boundaries & Constraints

**Always:**

- Emit ANSI color codes **only** in `DefaultListLayoutInteractiveBC` when rendering at least one data row. Empty-state output must remain free of ANSI.
- Never emit ANSI for `DefaultListLayoutPlainF` (piped stdout, non-TTY, or `NO_COLOR` set) — behavior stays byte-identical to today for those paths.
- Preserve the literal `OVERDUE` and `OPEN` strings in output; do not rely on color alone for meaning (align with existing list help text).
- Use a single red foreground + reset sequence (e.g. `\x1b[31m` … `\x1b[0m`) unless a documented reason requires bold/dim — keep sequences minimal and documented in code.
- After coloring, table columns must remain aligned as today (apply color in a way that does not disturb `text/tabwriter` column width — e.g. wrap **entire data lines** after the tabwriter flush, not individual cells mid-tabwriter, so escape sequences are not measured as column width).

**Ask First:**

- Switching from full-row red to STATUS-column-only styling if product prefers a subtler look (would need escape-aware width handling or a different layout strategy).

**Never:**

- Add red highlighting to `RenderCompletedList` or other commands in this spec (scope is **default `list`** incomplete tasks only).
- Strip or hide `OVERDUE` text in favor of color.
- Introduce new environment variables or config flags for this behavior in the initial delivery (use existing TTY / `NO_COLOR` / layout selection only).

## I/O & Edge-Case Matrix


| Scenario                        | Input / State                                                          | Expected Output / Behavior                                                                                                           | Error Handling |
| ------------------------------- | ---------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ | -------------- |
| Interactive BC, one overdue row | `list` to TTY, `NO_COLOR` unset, incomplete task with `IsOverdue` true | Table includes `OVERDUE`; that task’s **data line** is wrapped in red ANSI; header/separator lines unchanged; no ANSI in empty state | N/A            |
| Plain F overdue                 | Piped stdout or `NO_COLOR` set, overdue task                           | Same as today: TSV lines, `OVERDUE` visible, **no** `\x1b` bytes                                                                     | N/A            |
| Interactive BC, only OPEN rows  | All incomplete tasks not overdue                                       | Output matches current behavior: **no** ANSI on any line                                                                             | N/A            |
| Interactive BC, empty list      | Zero incomplete tasks                                                  | Empty-state message; **no** ANSI                                                                                                     | N/A            |


## Code Map

- `internal/format/table.go` -- `RenderDefaultList`, `renderDefaultListInteractiveBC`; add post-render line coloring for overdue rows only in BC layout with tasks.
- `internal/format/table_test.go` -- Expect ANSI on overdue BC rows; keep F/empty assertions without ANSI; adjust any tests that currently forbid `\x1b` for BC non-empty overdue cases.
- `cmd/list.go` -- Optional: one-line doc tweak in `Long` if help should mention red on supported terminals (only if consistent with FR/UX; keep short).
- `cmd/list_test.go` -- Buffer-based tests use F-style; remain no ANSI. Add or adjust integration test if a real TTY file descriptor is required; otherwise rely on `format` tests for ANSI behavior.

## Tasks & Acceptance

**Execution:**

- `internal/format/table.go` -- After building the BC table string, prefix/suffix ANSI red+reset on each **data** line (skip header and `--` separator) where the corresponding task is overdue at `opts.Now`; leave plain F path untouched; export or document ANSI constants locally in `format`.
- `internal/format/table_test.go` -- Assert overdue BC output contains red ANSI and still contains `OVERDUE`; assert OPEN-only BC table has no ANSI; preserve F and empty-state no-ANSI tests.
- `cmd/list.go` -- If needed, extend `Long` to state that overdue rows may appear in red on color-capable terminals while `OVERDUE` remains the semantic label.

**Acceptance Criteria:**

- **Given** an interactive terminal (`DefaultListLayoutInteractiveBC`) and at least one incomplete overdue task, **when** the default list is rendered, **then** the overdue row’s line includes red highlighting via ANSI and still contains the substring `OVERDUE`.
- **Given** plain F output (pipe, non-TTY, or `NO_COLOR`), **when** the list is rendered with an overdue task, **then** output contains `OVERDUE` and contains **no** `\x1b` bytes.
- **Given** only non-overdue incomplete tasks in BC layout, **when** rendered, **then** output contains **no** `\x1b` bytes.
- **Given** zero incomplete tasks in BC layout, **when** rendered, **then** empty-state text contains **no** `\x1b` bytes.

## Spec Change Log

## Design Notes

Post-tabwriter **full-line** wrap keeps column alignment: `text/tabwriter` computes widths on plain cells; escapes are added only after the table string is finalized, so padding is unchanged on screen.

## Verification

**Commands:**

- `go test ./...` -- expected: all tests pass
- `go vet ./...` -- expected: no issues

**Manual checks (if no CLI):**

- On Windows Terminal or similar, run `todo list` with an overdue task and confirm the row appears red; run `NO_COLOR=1 todo list` (or equivalent) and confirm no color but `OVERDUE` still visible.

## Suggested Review Order

- Interactive list applies ANSI only after the tabwriter flush so columns stay aligned.
`[table.go:193](../../internal/format/table.go#L193)`
- Full-line wrap maps row index `2+i` to `tasks[i]` overdue checks via `domain.IsOverdue`.
`[table.go:198](../../internal/format/table.go#L198)`
- List help documents red as optional; `OVERDUE` remains the semantic label.
`[list.go:22](../../cmd/list.go#L22)`
- Mixed OPEN/OVERDUE BC test guards header purity and selective red on the late row only.
`[table_test.go:152](../../internal/format/table_test.go#L152)`
- Overdue BC test asserts `\x1b[31m` plus reset; OPEN and F paths stay ANSI-free.
`[table_test.go:176](../../internal/format/table_test.go#L176)`