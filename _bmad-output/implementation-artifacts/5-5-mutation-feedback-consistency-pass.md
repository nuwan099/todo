# Story 5.5: Mutation feedback consistency pass

Status: done

## Story

As a **solo user**,
I want **the same tone and structure for success lines across add, done, and destructive ops**,
so that **I always know what happened (FR16; UX-DR8)**.

[Source: `_bmad-output/planning-artifacts/epics.md` — Epic 5 / Story 5.5; `prd.md` — FR16; `ux-design-specification.md` — UX-DR8; `_bmad-output/project-context.md`]

## Acceptance Criteria

1. **Given** mutating commands that change persisted tasks (`**add`**, `**done`**, `**purge**`)
  **When** each command **succeeds** with a user-visible outcome on **stdout**  
   **Then** success lines use **one agreed pattern**: **short**, **past-tense**, **scannable**, and **aligned vocabulary** (e.g. “task”, “marked”, “purged”) — **no** one-off marketing tone on one command and CLI-debug tone on another  
   **And** **secondary detail** (e.g. created/due times after `add`, task id after `done`) fits the same structural rules (order, punctuation, line count) documented in **Dev Notes**.
2. **Given** the same commands
  **When** a mutation **fails** (validation, domain rule, **store load/save**, lock, non-interactive purge policy, etc.)  
   **Then** **stderr** messages follow a **consistent error block**: `**verb:`** prefix (e.g. `add:`, `done:`, `purge:`), **what failed**, `**path=`** or explicit path when the store/config path matters, and a **concrete next step** (reuse or extend existing `**formatStoreLoadError` / `formatStoreSaveError`** / `classifyStoreError` in `cmd/storeerr.go` — do not fork divergent wording)  
   **And** **stdout** is not used for failure text (Story 5.2).
3. **Given** implementation hygiene
  **When** a developer adds or changes mutation messaging  
   **Then** user-facing strings for **shared concepts** (success line skeleton, shared stderr tails) come from **shared helpers** in `**cmd/`** (new file e.g. `cmd/mutation_feedback.go` or extend an existing shared module) — **not** copy-pasted `fmt.Fprintf` variants in three places  
   **And** unit tests lock the **contract** (table-driven string tests or golden expectations) so drift is caught by CI.
4. **Given** edge outcomes already implemented
  **When** `**purge`** finds **zero** tasks, or the user **declines** confirmation, or `**done`** hits “already completed” / “not found”  
   **Then** behavior stays **correct** per existing stories: exit codes and **which stream** each message uses **do not regress** — this story **only** normalizes **wording/tone** and **shared helpers**, unless a clear bug is found and called out in the Dev Agent Record.
5. **Given** quality bar
  **When** `go test ./...` and `go vet ./...` run  
   **Then** they pass  
   **And** new/updated tests cover **success strings** for `**add`**, `**done`**, `**purge**` (and declined purge / empty purge if those lines change), plus at least one store error path proving `**formatStoreLoadError**` output shape still matches expectations where touched.

## Tasks / Subtasks

- **Task 1 — Inventory and target pattern** (AC: #1, #4)  
  - Document current stdout lines in `**cmd/add.go`**, `**cmd/done.go`**, `**cmd/purge.go**` (`Added…`, `Marked…`, `Purged…`, `No tasks to remove.`) and agree **one** canonical pattern in comments + Dev Notes.  
  - Cross-check `**cmd/add_test.go`**, `**cmd/done_test.go`**, `**cmd/purge_test.go**` (and any snapshot/asserted substrings) for updates.
- **Task 2 — Shared helpers** (AC: #3)  
  - Add `**cmd/`** helpers for **mutation success** (and optional **info** lines) so `**add`/`done`/`purge`** call into them; keep `**internal/format`** for **time display** only — **no** new user-facing strings in `**internal/domain`**.  
  - Optionally factor **repeated stderr prefixes** only where it reduces duplication **without** obscuring `classifyStoreError` (`cmd/storeerr.go` remains the authority for load/save classification).
- **Task 3 — Apply to commands** (AC: #1–#2)  
  - Update `**runAdd`**, `**runDone`**, `**runPurge**` to use helpers; preserve **Cobra** `SilenceErrors` / `SilenceUsage` and **stream routing** (Story 5.2).  
  - Ensure **purge** prompt line (`This will permanently delete…`) stays **discoverable** and **stderr-appropriate**; only harmonize if Dev Notes define a single convention for “risk preamble” vs “success line”.
- **Task 4 — Tests + docs** (AC: #3, #5)  
  - Extend `**cmd/*_test.go`** with **explicit expected substrings** or small golden outputs for success paths.  
  - If **README** or `**--help`** examples embed sample output lines, update them to match normalized wording.  
  - Update **Dev Agent Record** (File List, decisions).

## Dev Notes

### Product / UX

- **FR16:** Clear success/failure after mutating operations — **finalized** for `**add` / `done` / `purge`** in this story (epics: “consistent messaging finalized with Epic 5”).  
- **UX-DR8:** Mutation feedback — **short past-tense** success on **stdout**; failures with **what / path / hint**.  
- **Non-goals:** Changing **list** / **completed** table formatting (read-only views); changing **exit-code matrix** except to fix an accidental regression.

### Architecture compliance


| Topic          | Rule                                                                                                                                                                      |
| -------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Boundaries** | `**cmd/`** owns CLI user strings; `**internal/format`** owns display time / table — success **templates** live next to other `**cmd`** orchestration.                     |
| **Streams**    | Success → **stdout**; errors + prompts → **stderr** (existing `**purge`** prompt pattern).                                                                                |
| **Reuse**      | `**formatStoreLoadError` / `formatStoreSaveError`** remain the **single** load/save error surface unless this story introduces a thin wrapper that **delegates** to them. |


### Library / framework requirements


| Dependency                 | Version / note                                                          |
| -------------------------- | ----------------------------------------------------------------------- |
| **github.com/spf13/cobra** | **v1.10.2** (`go.mod`) — unchanged.                                     |
| **Standard library**       | `**fmt`**, `**strings`** — prefer small pure functions for testability. |


### File structure requirements


| Path                                        | Action                                                                                             |
| ------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `cmd/add.go`, `cmd/done.go`, `cmd/purge.go` | **Edit** — route success/error text through shared helpers where applicable.                       |
| `cmd/mutation_feedback.go` (or chosen name) | **Add** — shared success (and optional stderr prefix) helpers.                                     |
| `cmd/storeerr.go`                           | **Edit only if** consolidating duplicate tails **without** breaking `classifyStoreError` behavior. |
| `cmd/*_test.go`                             | **Edit** — asserted output strings.                                                                |
| `README.md`                                 | **Edit** only if examples show outdated lines.                                                     |


### Testing requirements

- Prefer **table-driven** tests for helper functions; integration tests in `**cmd`** continue to use `**resetRootCmdForTest`** / temp config+store patterns.  
- Run `**go test ./...`** after each task; **no** reliance on real `**UserConfigDir`**.

### Previous story intelligence

- **5.4** (`5-4-destructive-bulk-operation-with-confirmation.md`): `**purge`** exists — **stdout** `Purged all tasks.` / `No tasks to remove.`; align with `**add`/`done`** per this story. Story 5.4 explicitly deferred deeper prose unity to **5.5**.  
- **5.2** (`5-2-consistent-exit-codes-and-stream-routing-across-all-commands.md`): do **not** break **SilenceErrors** / stderr-only failure semantics.  
- **5.1**: Help **examples** must stay copy-pastable — if success samples appear in `**Long`/`Example`**, update to match normalized output.

### Git intelligence summary

- Git metadata unavailable in this workspace session — rely on files above.

### Latest tech information

- **Go 1.26** (`go.mod`).  
- No new third-party deps expected for string helpers.

### Project context reference

- Windows CLI; stdin/stdout/stderr semantics for scripts remain predictable `[_bmad-output/project-context.md](../project-context.md)`.

### References

- `epics.md` — Epic 5, Story 5.5 (~lines 517–529).  
- `prd.md` — FR16.  
- `ux-design-specification.md` — UX-DR8.  
- `architecture.md` — cross-cutting **stdout/stderr**, **trust & errors**.  
- `cmd/storeerr.go` — `**formatStoreLoadError`**, `**formatStoreSaveError`**, `**classifyStoreError**`.  
- `cmd/add.go`, `cmd/done.go`, `cmd/purge.go` — current mutation outputs.

## Dev Agent Record

### Agent Model Used

Composer (Cursor agent)

### Debug Log References

### Completion Notes List

- Implemented `**cmd/mutation_feedback.go**`: `WriteAddSuccess`, `WriteDoneSuccess`, `WritePurgeSuccess`, `WritePurgeEmpty` with documented canonical stdout pattern; `**add`/`done`/`purge**` call these helpers.
- **Add** success line normalized to `**Added task <id>. Created: <t>. Due: <t>.`** (sentence-style labels, clause periods); `**purge`** empty store message `**No tasks to purge.`** (aligned with verb). `**storeerr.go`** unchanged; existing `**formatStoreLoadError**` tests still apply.
- `**cmd/mutation_feedback_test.go**`: table-driven contract tests for all four writers. Integration tests updated in `**add_test.go**`, `**purge_test.go**`.
- **README**: no sample lines required updates (no embedded add/purge success strings).

### File List

- `cmd/mutation_feedback.go`
- `cmd/mutation_feedback_test.go`
- `cmd/add.go`
- `cmd/done.go`
- `cmd/purge.go`
- `cmd/add_test.go`
- `cmd/purge_test.go`
- `_bmad-output/implementation-artifacts/sprint-status.yaml`
- `_bmad-output/implementation-artifacts/5-5-mutation-feedback-consistency-pass.md`

### Review Findings

- [x] [Review][Patch] `WriteDeleteSuccess` is dead exported code — no delete command exists; remove the function and its block-comment entry [`cmd/mutation_feedback.go:29-31`, `cmd/mutation_feedback.go:13`]
- [x] [Review][Defer] `done_test.go` absent from story File List / Completion Notes despite holding the only exact-match assertion for `done` success string [`cmd/done_test.go:58`] — deferred, pre-existing (audit trail gap only; assertion is correct, no regression)
- [x] [Review][Defer] `store.Save(nil)` nil-safety assumption in purge [`cmd/purge.go:120`] — deferred, pre-existing from story 5-4
- [x] [Review][Defer] Trailing period in parenthetical on purge cancel message [`cmd/purge.go:115`] — deferred, pre-existing from story 5-4

## Change Log

- 2026-04-20: Story created (ready-for-dev) — mutation feedback consistency across add/done/purge; shared helpers; tests — Ultimate context engine analysis completed - comprehensive developer guide created
- 2026-04-20: Implementation complete — `cmd/mutation_feedback.go` + tests; add/done/purge wired; stdout strings unified; sprint status → **review**
- 2026-04-21: Code review complete — removed `WriteDeleteSuccess` dead code and related comment/test case; 3 items deferred; sprint status → **done**