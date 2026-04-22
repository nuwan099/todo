# Story 5.2: Consistent exit codes and stream routing across all commands

Status: done



## Story

As a **solo user**,
I want **exit 0 only on success and errors only on stderr**,
so that **scripts and habits from other CLIs apply (FR22; UX-DR5)**.

[Source: `_bmad-output/planning-artifacts/epics.md` — Epic 5 / Story 5.2; `prd.md` — FR22; `ux-design-specification.md` — UX-DR5; `_bmad-output/project-context.md`]

## Acceptance Criteria

1. **Given** each command’s success and failure paths
  **When** a user-visible error occurs (bad flag, IO, validation, lock, corrupt store, etc.)  
   **Then** **stderr** contains the error (or diagnostic), **stdout** is **not** used for that error, and the process exits **non-zero**.
2. **Given** success paths for read and mutating commands
  **When** the operation completes successfully from the user’s perspective  
   **Then** exit code is **0** and normal output appears on **stdout** only (tables, confirmations, neutral empty states — not errors).
3. **Given** Cobra integration
  **When** commands return errors from `RunE`  
   **Then** `**SilenceErrors`** / `**SilenceUsage**` (or equivalent root wiring) are set so **usage spam** does not replace clear stderr messages on runtime failures, and **the app controls** user-facing text (print via `cmd.ErrOrStderr()` / `cmd.OutOrStdout()` — already the dominant pattern).
4. **Given** discoverability (UX-DR5 “document once”)
  **When** the user reads `**todo --help`** (root)  
   **Then** a short **CLI contract** paragraph states: **stdout** = normal results; **stderr** = errors/diagnostics; **exit 0** = success, **non-zero** = user-visible failure (aligned with `architecture.md` API & Communication Patterns).
5. **Given** automated checks
  **When** `**go test ./...`** and `**go vet ./...**` run  
   **Then** they **pass**  
   **And** tests cover **stream routing** and **non-zero exit** behavior where not already fully asserted (extend existing buffer-based patterns in `cmd/*_test.go`; add cases for **root/flag/parser** failures if gaps exist).

## Tasks / Subtasks

- **Task 1 — Inventory and gap matrix** (AC: #1–#3)  
  - Build a **command × streams × exit** matrix for: `**add`**, `**list**`, `**done**`, `**completed**`, `**config**` (with and without `--check-store`), `**watch**`, `**version**`, **root** (no args → usage on stdout per current `Run`), `**--help`**, invalid flag / unknown subcommand.  
  - Confirm every failure path either prints to `**cmd.ErrOrStderr()**` before returning, or relies on **documented Cobra default** (e.g. unknown subcommand) that still writes to **stderr** — **no silent `Execute()` failure** from `main` (`cmd/root.go` `**Execute`**: today `**os.Exit(1)**` on error without printing — verify whether any returned error lacks a prior stderr line).  
  - Confirm `**config --check-store**` ordering: **no stdout before stderr** on failure (already explicitly guarded in `cmd/config.go` — preserve).
- **Task 2 — Root help: document CLI contract once** (AC: #4)  
  - Edit `**cmd/root.go`** root `**Long**`: add a concise **Streams and exit codes** (or similarly titled) subsection: **stdout** vs **stderr**, **0** vs **non-zero**, matching `**ux-design-specification.md`** stream router and `**architecture.md**` § API & Communication Patterns.  
  - Keep consistent with `**version**` help (`cmd/version.go`) which already mentions **stdout** — no contradictory wording.
- **Task 3 — Cobra wiring consistency** (AC: #3)  
  - Reconcile **per-command** `SilenceErrors` / `SilenceUsage` with `**main`**: `github.com/spf13/cobra` **v1.10.2** (`go.mod`). If `**Execute()`** must print `**err**` for rare paths, do so **once** and avoid **duplicate** lines with handlers (handlers already print user text — see `cmd/add.go` `runAdd`).  
  - Evaluate `**version`** (`Run` vs `RunE`): success-only path; ensure invalid usage still fails correctly.  
  - Optional: `**SetFlagErrorFunc**` on root if flag error messages need a consistent stderr shape (only if current behavior fails AC #1 in tests).
- **Task 4 — Tests** (AC: #5)  
  - Extend `**cmd/root_test.go`** (and/or focused files): assert root **Long** mentions **stdout** / **stderr** / **exit** contract substrings after Task 2.  
  - Add tests for **unknown subcommand** / **bad root flag** if not already covered: **stderr** non-empty, **stdout** does not carry error text, `**Execute()` returns non-nil** (proxy for non-zero exit in process).  
  - Spot-check `**version`** success: **stdout** only, empty **stderr** (pattern from existing tests).  
  - Use `**resetRootCmdForTest`** / `**resetAllHelpFlagsForTest**` patterns; do not break global Cobra state across tests.
- **Task 5 — Hygiene**  
  - `**go test ./...`**, `**go vet ./...**` green.  
  - Update **Dev Agent Record** (File List, completion notes).

## Dev Notes

### Product / UX

- **UX-DR5:** Stream router — success and read-only tables on **stdout**; errors/diagnostics on **stderr**; **exit 0** only when the user-visible outcome succeeded; **document once** in help.  
- **FR22:** Zero exit on success; **non-zero** on user-visible error.  
- **FR16:** Cross-cutting mutation feedback polish lands in **5.5**; this story is **streams + exits + Cobra control**, not copy tone.

### Architecture compliance


| Topic               | Rule                                                                                                                                                                                  |
| ------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Boundaries**      | `**cmd/*`**: route `OutOrStdout` / `ErrOrStderr`; `**internal/***` returns `error`, no user I/O except via autosave `**ErrorLogger**` callback wired to stderr in `**cmd/watch.go**`. |
| **Store errors**    | Reuse `**formatStoreLoadError`** / `**formatStoreSaveError**` (`cmd/storeerr.go`) — single wording for load/save failures.                                                            |
| **No fake success** | On load failure, **no** table on **stdout** (existing tests in `**list`**, `**completed**`, `**add**` — keep).                                                                        |


### Library / framework requirements


| Dependency      | Version / note                                                                                                                                                  |
| --------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **spf13/cobra** | **v1.10.2** — `RunE` + returned `error` ⇒ `Execute()` fails; pair with `**SilenceErrors`** so **you** own stderr text.                                          |
| **Main**        | `main.go` delegates to `**cmd.Execute()`** — only place `os.Exit` should run for CLI (besides intentional `**rootCmd.Run**` usage error path in `**root.go**`). |


### File structure requirements


| Path                                                                                      | Action                                                                                                   |
| ----------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| `cmd/root.go`                                                                             | **Edit** — root `**Long`** (CLI contract); optionally `**Execute()**` / flag error behavior after audit. |
| `cmd/add.go`, `list.go`, `done.go`, `completed.go`, `config.go`, `watch.go`, `version.go` | **Audit** — ensure no regression vs AC; minimal edits only if gaps found.                                |
| `cmd/root_test.go`, other `cmd/*_test.go`                                                 | **Edit** — new assertions for contract + parser failures.                                                |


### Testing requirements

- Prefer **buffer capture** (`SetOut` / `SetErr`) + `**rootCmd.Execute()`** error assertion — matches `**cmd/add_test.go**`, `**cmd/root_test.go**`.  
- Where **exit code** must be observed literally, document if `**os/exec`** subprocess tests are added (heavier; only if buffer tests are insufficient).

### Previous story intelligence

- **5.1** (`5-1-hierarchical-help-with-examples-and-file-locations.md`): Help text and examples are in place; **5.1 Dev Notes** explicitly deferred **exit-code/stream hardening** to **5.2**.  
- Do **not** move `**--help`** to stderr — Cobra prints help to **stdout**; this story does not change that.  
- `**resetAllHelpFlagsForTest`** must remain correct when adding root-level tests.

### Git intelligence summary

- Git history unavailable in workspace — rely on `**cmd/*_test.go**` and current source only.

### Latest tech information

- **Cobra v1.10.2:** Returning an error from `**RunE`** propagates to `**Execute()**`; with `**SilenceErrors: true**`, Cobra does **not** auto-print the error — handlers must print (current pattern). Root `**Execute()`** currently exits **1** without printing — validate no error path returns **without** a stderr line.  
- **Go 1.26** (`go.mod`) — no change required for this story.

### Project context reference

- Windows CLI; scripting expects predictable **stdout** for pipes — errors must not corrupt piped **stdout** (`[_bmad-output/project-context.md](../project-context.md)`).

### References

- `epics.md` — Epic 5, Story 5.2 (lines ~469–481).  
- `ux-design-specification.md` — UX-DR5, terminal contract, error block / stream router.  
- `architecture.md` — § API & Communication Patterns; § Error Handling Patterns; § Enforcement Guidelines (stdout/stderr/exit).  
- `prd.md` — FR22.  
- `cmd/storeerr.go` — shared store error formatting.

## Dev Agent Record

### Agent Model Used

Composer (Cursor agent)

### Debug Log References

### Completion Notes List

- **Task 1 audit:** All `**RunE`** handlers (`add`, `list`, `done`, `completed`, `config`, `watch`) print to `**ErrOrStderr()**` before returning on failure; `**watch**` prints save failures via `**formatStoreSaveError**`. Root-level Cobra failures (unknown subcommand, unknown flag) emit on **stderr** via default Cobra behavior (root does not set `**SilenceErrors`**). `**Execute()**` does not double-print handler errors — no change required beyond documenting the contract. `**config --check-store**` ordering unchanged.  
- **Task 2:** Root `**Long`** adds **Streams and exit codes** bullets (stdout / stderr / exit 0 vs non-zero).  
- **Task 4:** `**TestRootHelp_PrintsUsageToStdout`** asserts `**stdout**`, `**stderr**`, `**Exit code 0**`; `**TestRoot_UnknownSubcommand_StderrNonEmpty**`, `**TestRoot_UnknownPersistentFlag_StderrNonEmpty**`; `**TestVersionCommand_PrintsVersionToStdout**` asserts empty stderr on success.  
- `**go test ./...**` and `**go vet ./...**` passed.  
- **Code review (2026-04-20):** `**TestRoot_UnknownSubcommand_StderrNonEmpty`** extended to assert **empty stdout** on unknown subcommand; unknown-flag test documents Cobra printing **usage to stdout** while diagnostics stay on **stderr**.

### File List

- `cmd/root.go` — CLI contract in root `**Long`**; `**Execute**` comment  
- `cmd/root_test.go` — contract + unknown subcommand/flag + version stderr assertions; CR tightened unknown-subcommand stdout check  
- `_bmad-output/implementation-artifacts/5-2-consistent-exit-codes-and-stream-routing-across-all-commands.md` — this file  
- `_bmad-output/implementation-artifacts/sprint-status.yaml` — story → **done**

## Senior Developer Review (AI)

- **Outcome:** Approve  
- **Date:** 2026-04-20  
- **Scope:** Story `5-2` — `cmd/root.go`, `cmd/root_test.go` vs story AC (inline adversarial + AC audit; subagent skills not invoked).  
- **Notes:** No git diff available in workspace — review by file + spec. `**rootCmd.PersistentPreRunE`** remains a no-op (pre-existing). Cobra unknown **flag** errors emit **usage on stdout** — acceptable framework behavior; error text on **stderr** (`TestRoot_UnknownPersistentFlag_StderrNonEmpty` + comment). Unknown **subcommand** keeps **stdout** empty in tests.

### Review Findings

*No unresolved items — optional nit dismissed: Unicode bullets (`•`) in root `Long` (modern Windows terminals UTF-8 OK).*

## Change Log

- 2026-04-20: Story 5.2 implemented — root help documents streams/exits; tests for contract, unknown subcommand/flag, version stderr.  
- 2026-04-20: Code review complete — story **done**; `cmd/root_test.go` unknown-subcommand stdout guard.