# Story 1.7: Recoverable load/save errors without silent total loss

Status: done



## Story

As a **solo user**,
I want **honest, actionable errors when the store cannot be read or written**,
so that **I never believe I have no tasks when the real problem is IO, permissions, or corruption (FR15)**.

[Source: `_bmad-output/planning-artifacts/epics.md` — Story 1.7; `_bmad-output/planning-artifacts/architecture.md` — Process Patterns / Error Handling, Cross-Cutting Concerns; `_bmad-output/project-context.md` — Windows CLI, file-backed storage]

## Acceptance Criteria

1. **Given** any todo command that loads the task store (today: `config --check-store`, `watch`; future commands inherit the same helper)
  **When** `internal/store.Load` returns an error other than `os.IsNotExist` (i.e. invalid JSON, missing/empty `schema_version`, unsupported `schema_version`, empty file, IO error, permission error, lock contention)
   **Then** the command writes a single user-facing line to **stderr** that includes the **store path** and a **next-step hint** (e.g. `inspect or restore <path>`, `close the other process`, `re-run after fixing config`), exits **non-zero**, and **does not** print a normal/empty success line on **stdout** for that invocation [Source: `epics.md` — Story 1.7 AC; `architecture.md` — Error Handling Patterns].
2. **Given** the store file is **legitimately absent** (`os.IsNotExist`) or **legitimately empty of tasks** (valid `{"schema_version":"1","tasks":[]}`)
  **When** a command loads the store
   **Then** load returns success with zero tasks **and** exit code is **0** — empty-state output (when applicable) clearly indicates "no tasks yet" rather than masking an error [Source: `internal/store/json_store.go` — current `Load` semantics; FR15 wording in `epics.md`].
3. **Given** the long-running `watch` process is running and an autosave tick attempts `store.Save`
  **When** that save fails with a **recoverable** error (transient IO error, lock contention via `store.ErrStoreLocked`)
   **Then** the runner emits a **stderr** diagnostic with **path** + **what failed**, **keeps `dirty == true`** so the same change is retried on the next tick, **does not** silently drop the unsaved state, and **does not** falsely report success on stdout [Source: `internal/autosave/runner.go` — current `tick()` returns and exits the loop; `epics.md` — FR15 + NFR-P2; Story 1.6 Review Findings — "no best-effort Save on Ctrl+C when dirty" deferral].
4. **Given** the same autosave tick fails with a **non-recoverable** error (path validation failure, marshal error, repeated failures exceeding a documented threshold)
  **When** the runner can no longer guarantee further progress
   **Then** `Run` returns the wrapped error, `cmd/watch` prints the error + path on **stderr**, and the process exits **non-zero** — no "watch: stopped." success line is written for that path [Source: `cmd/watch.go` — current success-path "stopped." line; `epics.md` — Story 1.7].
5. **Given** `watch` is stopped via Ctrl+C (`signal.NotifyContext`) **and** the runner has `dirty == true`
  **When** the context cancels
   **Then** the runner performs **one** best-effort final `store.Save` before returning; on success it returns `ctx.Err()` as today; on failure it emits **stderr** with **path** + reason and the command exits **non-zero** [Source: Story 1.6 Review Findings — deferred "best-effort Save on Ctrl+C when dirty"; FR15 — avoid silent total loss].
6. **Given** all current success paths (`version`, `config` without `--check-store`, `config --check-store` against valid store, `watch` clean shutdown after a clean save)
  **When** they complete normally
   **Then** they continue to exit **0** with their current stdout output preserved (baseline FR22 — full hardening lands in Epic 5) [Source: `epics.md` — Story 1.7 AC final clause; FR22].
7. **Given** a developer reading source or contributing a future command (Epic 2/3)
  **When** they need to surface a store load/save error to the user
   **Then** they call a **single shared helper** in `cmd` (e.g. `cmd/storeerr.go` `formatStoreLoadError` / `formatStoreSaveError`) so wording, stream choice, and hint structure stay identical across commands — duplicated `errors.Is(err, store.ErrStoreLocked)` blocks in `cmd/config.go` and `cmd/watch.go` collapse to one call site [Source: `architecture.md` — "Use shared helpers to avoid drift"; `epics.md` — Story 5.5 mutation feedback consistency, foreshadowed here].

## Tasks / Subtasks

- **Task 1 — Centralize store-error messaging helper** (AC: #1, #7)
  - Add `cmd/storeerr.go` exposing `formatStoreLoadError(w io.Writer, op, path string, err error)` and `formatStoreSaveError(w io.Writer, op, path string, err error)`.
    - Map `errors.Is(err, store.ErrStoreLocked)` → "another instance holds the task store lock (`<path>`); close the other process or retry."
    - Map `store.SchemaVersionError` (use `errors.As`) → "task store schema is unsupported (`<path>`): `<got>`; back up the file and migrate or restore from `.bak` if available."
    - Map permission/IO errors (`errors.Is(err, fs.ErrPermission)`, generic IO) → "cannot access task store (`<path>`): `<err>`; check file permissions and that the path is reachable."
    - Default → `"<op>: <err> (path=<path>); inspect or restore the task store before retrying."`
    - All messages: single line, prefixed with `op` (e.g. `watch:`, `config:`), trailing newline, written to provided writer (commands pass `cmd.ErrOrStderr()`).
  - **Replace** the current ad-hoc `if errors.Is(err, store.ErrStoreLocked) { ... } else { ... }` blocks in `cmd/config.go` (`runConfig`, `--check-store` branch) and `cmd/watch.go` (`runWatch`, both `config.Load` and `store.Load` failure branches stay generic; the **store** branch routes through the helper) with one call to `formatStoreLoadError`.
  - **Do not** alter the `os.IsNotExist` short-circuit in `cmd/config.go --check-store` (Story 1.4 deferred semantic — preserve).
- **Task 2 — Recoverable-vs-terminal classification in autosave** (AC: #3, #4)
  - In `internal/autosave/runner.go`, introduce an unexported `classifySaveErr(err error) (recoverable bool)`:
    - Recoverable: `errors.Is(err, store.ErrStoreLocked)`, transient IO (`errors.Is(err, fs.ErrPermission)` is recoverable — user may fix; document choice), `errors.Is(err, syscall.EBUSY)` if available.
    - Terminal: `store.ErrEmptyStorePath`, `store.SchemaVersionError`, marshal failures (errors from `domain.MarshalTaskJSON` returned by `store.Save`), or **N consecutive recoverable failures** where `N` is a small documented constant (default `5`).
  - `Runner.tick()` on recoverable failure: keep `r.dirty = true`, increment `r.consecutiveFailures`, emit a single line via an injected `errLogger func(format string, args ...any)` (default no-op; `cmd/watch` passes a stderr writer) including `r.path`, return **nil** so the loop continues.
  - `Runner.tick()` on terminal failure (or `consecutiveFailures > threshold`): return the wrapped error so `Run` exits.
  - Reset `consecutiveFailures` to `0` on successful save (already where `dirty = false`).
  - Add `Runner` constructor option (e.g. `WithErrorLogger(func(string, ...any))`) — keep zero-value runner usable for existing tests.
- **Task 3 — Best-effort flush on Ctrl+C when dirty** (AC: #5)
  - In `Runner.Run`, when `ctx.Done()` fires, **before** returning `ctx.Err()`, lock `r.mu`, check `r.dirty`; if dirty, call `store.Save(r.path, cloneTasks(r.tasks))` once.
    - On success: clear `dirty`, return `ctx.Err()` (preserve current contract that `cmd/watch` treats `context.Canceled` as clean exit).
    - On failure: emit via `errLogger` (path + error), return a wrapped error `fmt.Errorf("flush on shutdown: %w", err)` — `cmd/watch` will surface to stderr and exit non-zero.
  - **Do not** introduce a second goroutine; the flush runs on the same goroutine as `Run`.
- **Task 4 — Wire `cmd/watch` to the new contract** (AC: #1, #3, #4, #5, #6)
  - Pass `func(format string, args ...any) { fmt.Fprintf(cmd.ErrOrStderr(), "watch: "+format+"\n", args...) }` into `autosave.NewRunner` (or via option).
  - On `runner.Run` returning a non-`context.Canceled` error: route through `formatStoreSaveError` when the underlying error is a save error; otherwise the existing generic `watch: %v` line.
  - Keep `watch: stopped.` only when `errors.Is(err, context.Canceled)` **and** no flush failure was reported.
- **Task 5 — Validate "legitimate empty" remains success** (AC: #2, #6)
  - Add tests proving `store.Load` returns `(nil, nil)` when the file is missing **and** when the file contains `{"schema_version":"1","tasks":[]}` (the second case is already supported — codify it).
  - Add an integration-style test in `cmd/` that runs `config --check-store` against an empty-tasks store and asserts exit `nil` (success), zero stderr writes from the helper.
- **Task 6 — Tests for the helper and runner classification** (AC: #1, #3, #4, #5, #7)
  - `cmd/storeerr_test.go`: table-driven coverage for each branch of `formatStoreLoadError` / `formatStoreSaveError` (lock, schema, permission/IO, default), asserting exact prefix (`<op>:`), presence of path, and trailing newline.
  - `internal/autosave/runner_test.go` additions:
    - Recoverable failure (use a fake `Save` injected via existing test seam, **or** point `path` at a directory whose lock is pre-acquired by `store.TryExclusiveLock` to force `ErrStoreLocked`): assert `tick` returns nil, `dirty` stays true, logger captured the message; next successful tick clears dirty and resets the counter.
    - `N+1` consecutive recoverable failures: assert `Run` returns a non-nil terminal error.
    - Ctrl+C with dirty + writable path: assert one extra `Save` happened (file mtime / content) and `Run` returned `context.Canceled`.
    - Ctrl+C with dirty + flush failure (lock held by another `flock`): assert `Run` returns a wrapped flush error and the logger captured the failure.
  - **All tests** use `t.TempDir()`, real `store.Save` where possible, short intervals, and `context.WithCancel` — no real terminal needed [Source: `_bmad-output/project-context.md`].
- **Task 7 — Documentation** (AC: #1, #3, #4, #5)
  - `README.md`: add a short subsection under the `watch` section titled "Errors and recovery" that documents:
    - Stream contract: errors → stderr, success → stdout, exit non-zero on user-visible failure (FR22 baseline).
    - Recoverable vs terminal autosave behavior (retry on lock/transient IO; bail after `N` consecutive failures).
    - Best-effort flush on Ctrl+C when dirty.
    - Reminder that "no tasks" empty output requires the file to be **legitimately** empty/missing — any other failure aborts with stderr + non-zero.
  - Update `cmd/watch.go` `Long` help to mention the same recovery semantics in one paragraph (concise — the README is canonical).
  - Update `cmd/config.go` `Short`/`Long` (if needed) so `--check-store` failure semantics are discoverable.
- **Task 8 — Lint + tests + story file maintenance** (Principles)
  - `go vet ./...` and `go test ./...` pass before marking done.
  - Fill **Dev Agent Record** (File List, Completion Notes) when implementing via `bmad-dev-story`.

## Dev Notes

### Epic / product context

- **FR15** — never present a silent total loss when an error is recoverable. Currently, three surfaces touch the store: `cmd/config.go --check-store` (read), `cmd/watch.go` (read on startup), and `internal/autosave/runner.go` (periodic write). Story 1.7 hardens **all three** and provides a reusable helper so Epic 2/3 commands inherit the contract by construction.
- **Downstream:** Epic 2 (`add`) and Epic 3 (`list`, `done`) **must** reuse the helper from Task 1 — flag any deviation in their PRs.

### Architecture compliance (must follow)


| Topic           | Rule                                                                                                                                                                                                                                                                         |
| --------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Boundaries**  | `internal/store` returns typed errors; no `fmt.Print` to users. `internal/autosave` returns errors + uses an injected logger; no direct `os.Stderr`. `cmd` owns user messaging via the new helper [Source: `architecture.md` — Structure Patterns, Error Handling Patterns]. |
| **Streams**     | Errors → **stderr**, success → **stdout**, never mix [Source: `architecture.md` — API & Communication Patterns; UX-DR5].                                                                                                                                                     |
| **Exit codes**  | Non-zero on user-visible failure; **0** only when the user-visible outcome succeeded (baseline FR22 until Epic 5) [Source: `architecture.md` — Error Handling Patterns].                                                                                                     |
| **Atomic save** | Reuse `store.Save` only — do not re-implement temp/rename in autosave or new helpers [Source: Story 1.4 + 1.5].                                                                                                                                                              |
| **Locks**       | Per-call exclusive lock for save; do not hold across ticks; the recoverable branch must not double-acquire [Source: Story 1.5; `internal/store/lock.go`].                                                                                                                    |


### Library / framework requirements


| Dependency           | Note                                                                                                                                                                                                  |
| -------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Standard library** | `errors`, `errors.Is`/`errors.As`, `io/fs`, `fmt`, `time`, `context`, `sync`. No new third-party deps.                                                                                                |
| **Existing**         | `github.com/spf13/cobra` (Cobra `RunE` controls exit), `internal/store` (`ErrStoreLocked`, `SchemaVersionError`, `ErrEmptyStorePath`, `Save`, `Load`), `internal/autosave/Runner`, `internal/config`. |


### File structure requirements


| Path                                       | Purpose                                                                                             |
| ------------------------------------------ | --------------------------------------------------------------------------------------------------- |
| `cmd/storeerr.go` (new)                    | `formatStoreLoadError`, `formatStoreSaveError` — single source of truth for store error wording.    |
| `cmd/storeerr_test.go` (new)               | Table-driven coverage of every branch.                                                              |
| `cmd/watch.go` (edit)                      | Inject error logger into runner, route `Run` errors through helper, preserve clean-shutdown line.   |
| `cmd/config.go` (edit)                     | Replace `--check-store` ad-hoc lock branch with helper call.                                        |
| `internal/autosave/runner.go` (edit)       | Add classification, consecutive-failure counter, optional error logger, best-effort shutdown flush. |
| `internal/autosave/runner_test.go` (edit)  | New tests per Task 6.                                                                               |
| `internal/store/json_store_test.go` (edit) | Add explicit "valid empty tasks list" load test (Task 5).                                           |
| `README.md` (edit)                         | "Errors and recovery" subsection under `watch`.                                                     |


### Testing requirements

- Table-driven where the input shape is enumerable (helper branches, classification table).
- No real terminal required — use `bytes.Buffer` for stderr capture; `t.TempDir()` for store paths.
- Use `store.TryExclusiveLock` from a sibling goroutine/test helper to deterministically produce `ErrStoreLocked` rather than mocking — same approach already used in `lock_test.go` patterns [Source: `internal/store/lock_test.go`; `_bmad-output/project-context.md` — tests focus on business logic].
- For "best-effort flush on Ctrl+C": call `cancel()` then assert `Run` returned, then read the file with `store.Load` to verify the post-cancel content matches the dirty in-memory state.

### Previous story intelligence

- Story 1.4 established `Load` error semantics: missing file → `(nil, nil)`; empty/whitespace file → error; invalid JSON → error; missing/unsupported `schema_version` → error. **Preserve all of these** — Story 1.7 only hardens **how commands surface them**, not the store contract itself [Source: `internal/store/json_store.go`; `internal/store/json_store_test.go`].
- Story 1.5 added `ErrStoreLocked` + `LockFilePath`; the `cmd/config.go --check-store` lock-error branch is the template for the new helper [Source: `1-5-exclusive-store-lock-and-documented-multi-instance-behavior.md`].
- Story 1.6 explicitly **deferred** "best-effort `Save` on Ctrl+C when dirty" — Story 1.7 closes that deferral (AC #5). Also deferred "wire `ReplaceTasks` from production code" — that remains Epic 2's job; tests here can drive `ReplaceTasks` directly to simulate dirty state [Source: `_bmad-output/implementation-artifacts/deferred-work.md`; `1-6-periodic-autosave-loop.md` Review Findings].
- Story 1.4 deferred: `cmd/config.go --check-store` short-circuits on `os.Stat IsNotExist` before the lock probe — keep that behavior; do **not** start surfacing "missing file" as an error in this story [Source: `deferred-work.md`].

### Git intelligence summary

- Workspace lacks meaningful git history for this module; rely on Story 1.5 / 1.6 file lists and the current tree (already loaded above).

### Latest tech information

- `errors.Is` / `errors.As` are the idiomatic classification primitives — prefer over string matching on `err.Error()` (brittle, breaks on wrapping) [Source: Go `errors` package docs].
- `io/fs.ErrPermission` is the cross-platform sentinel for permission errors and is wrapped by `os.PathError` returned from `os.ReadFile` / `os.OpenFile` on Windows and POSIX — match against it with `errors.Is` [Source: Go `io/fs` package docs].
- `signal.NotifyContext` (already used in `cmd/watch.go`) cancels the context on SIGINT; the cancellation is observable via `<-ctx.Done()` and `ctx.Err() == context.Canceled` — the flush in AC #5 must run **before** returning so it is not racing process teardown [Source: Go `os/signal` package docs].

### Project context reference

- **Windows** CLI; **file-backed** storage; tests focus on **business/persistence** semantics, not terminal rendering [Source: `_bmad-output/project-context.md`].

### UX note

- **UX-DR5 / UX-DR8 foreshadowed:** error lines should follow the "what failed, path, hint" pattern that Epic 5 will formalize across all mutating commands. Story 1.7 establishes that pattern in one helper now so Epic 2/3 inherit it free [Source: `epics.md` — UX-DR8, Story 5.5].
- Autosave **must remain silent on success** (Story 1.6 UX note); only failures emit on stderr.

## Dev Agent Record

### Agent Model Used

Cursor agent (Composer)

### Debug Log References

- `go vet ./...` → clean.
- `go test -count=1 ./...` → all packages PASS (cmd, internal/autosave, internal/config, internal/domain, internal/store).
- `go build ./...` → clean.
- `-race` not run (local toolchain has `CGO_ENABLED=0`); concurrency around `Runner.mu` is exercised by the new logger/flush tests.

### Completion Notes List

- **AC #1, #7 — central helper:** `cmd/storeerr.go` introduces `formatStoreLoadError` / `formatStoreSaveError` + private `classifyStoreError`. Branches: `store.ErrStoreLocked`, `store.ErrEmptyStorePath`, `store.ErrInvalidStorePath`, `store.SchemaVersionError` (via `errors.As`), `fs.ErrPermission`, default IO. `cmd/config.go --check-store` and `cmd/watch.go` (load + save sites) now call the helper instead of ad-hoc `errors.Is` blocks. `os.IsNotExist` short-circuit in `--check-store` preserved per Story 1.4 deferral.
- **AC #2, #6 — legitimate empty stays success:** added `TestLoad_LegitimatelyEmptyTasks_Success` (`internal/store/json_store_test.go`) and `TestConfigCommand_CheckStore_LegitimatelyEmpty_Success` (`cmd/root_test.go`) — valid `{"schema_version":"1","tasks":[]}` returns success with empty stderr. Existing success paths (`version`, plain `config`, `watch` clean shutdown) continue to exit 0; covered by pre-existing tests.
- **AC #3, #4 — recoverable vs terminal:** `internal/autosave/runner.go` adds `isTerminalSaveErr` (terminal: `ErrEmptyStorePath`, `ErrInvalidStorePath`, `SchemaVersionError`) and treats everything else as recoverable. Recoverable failures keep `dirty=true`, increment `consecutiveFailures`, log via injected `ErrorLogger`, and return `nil` from `tick` so the loop continues. Terminal failures (or `consecutiveFailures > DefaultMaxConsecutiveFailures` (5)) return a wrapped error that exits `Run`. Added `store.ErrInvalidStorePath` sentinel to keep classification clean (previously a bare-string error).
- **AC #5 — best-effort flush on Ctrl+C:** new `Runner.flushOnShutdown(ctxErr)` runs once on context cancel: clean state returns `ctxErr` unchanged; dirty state attempts one `store.Save` and either returns `ctxErr` on success or a wrapped `flush on shutdown` error on failure (also logged). Closes the deferred item from Story 1.6 review.
- **AC #4 — `cmd/watch` exit reporting:** `runner.Run` returning a non-`context.Canceled` error is now routed through `formatStoreSaveError` so users see consistent path + hint wording. The "watch: stopped." stdout line is emitted only on `context.Canceled` (clean shutdown including a successful flush).
- **Tests added/changed:**
  - `cmd/storeerr_test.go` — table-driven coverage of every helper branch + cross-op wording stability for lock errors.
  - `cmd/root_test.go` — added `TestConfigCommand_CheckStore_LegitimatelyEmpty_Success` and `TestConfigCommand_CheckStore_BadSchema_HelperWording`.
  - `internal/store/json_store_test.go` — added `TestLoad_LegitimatelyEmptyTasks_Success` and `TestSave_PathWithoutDirectory_ReturnsErrInvalidStorePath`.
  - `internal/autosave/runner_test.go` — added `TestIsTerminalSaveErr_Classification`, `TestRunner_RecoverableLockContention_KeepsDirtyAndLogs`, `TestRunner_TerminalError_ExitsRun`, `TestRunner_ExceedsMaxConsecutiveFailures_ExitsRun`, `TestRunner_FlushOnCancel_DirtyWritesBeforeReturn`, `TestRunner_FlushOnCancel_FailureSurfacesAsWrappedError`, `TestRunner_IntervalZero_FlushesOnCancelWhenDirty`. Updated existing `TestRunner_IntervalZero_NoPeriodicSave` to keep state CLEAN so it isolates the "no periodic tick" property (the new shutdown-flush behavior is covered by the new dirty-state test).
- **Docs:** `cmd/watch.go` `Long` help gained an "Errors and recovery" paragraph; `README.md` gained an `### Errors and recovery` subsection under `watch` documenting the stream contract, recoverable vs terminal autosave behavior, threshold, and Ctrl+C flush.
- **Backwards compatibility:** `autosave.NewRunner` gained variadic `Option`s; the existing 3-arg call sites and tests compile unchanged. `store.ErrInvalidStorePath` replaces a bare-string error; existing `TestSave_InvalidPathNoDir_Error` still passes (it only checks `err == nil`).

### File List

- `cmd/storeerr.go` (new)
- `cmd/storeerr_test.go` (new)
- `cmd/config.go` (refactor `--check-store` to use helper; drop `errors` import)
- `cmd/watch.go` (inject error logger into runner; route `Run` error through helper; expand `Long` help)
- `cmd/root_test.go` (added legitimate-empty + helper-wording tests)
- `internal/autosave/runner.go` (Option pattern, `ErrorLogger`, `WithErrorLogger`, `WithMaxConsecutiveFailures`, `DefaultMaxConsecutiveFailures`, `consecutiveFailures` counter, `isTerminalSaveErr` / `isRecoverableSaveErr`, `flushOnShutdown`)
- `internal/autosave/runner_test.go` (new classification + flush + threshold tests; updated interval-0 test)
- `internal/store/lock.go` (added `ErrInvalidStorePath` sentinel)
- `internal/store/json_store.go` (use `ErrInvalidStorePath` instead of bare string)
- `internal/store/json_store_test.go` (added legitimate-empty + ErrInvalidStorePath tests)
- `README.md` (added "Errors and recovery" subsection under `watch`)
- `_bmad-output/implementation-artifacts/sprint-status.yaml` (status transitions)
- `_bmad-output/implementation-artifacts/1-7-recoverable-load-save-errors-without-silent-total-loss.md` (this file)

---

## Change Log

- **2026-04-20:** Story created (`bmad-create-story` / CS); target first backlog story in `sprint-status.yaml` (`1-7-recoverable-load-save-errors-without-silent-total-loss`); status **ready-for-dev**.
- **2026-04-20:** Implemented (`bmad-dev-story` / DS): centralized store-error helper (`cmd/storeerr.go`), recoverable-vs-terminal classification + consecutive-failure circuit breaker + best-effort Ctrl+C flush in `internal/autosave`, new `store.ErrInvalidStorePath` sentinel, README + `watch` help docs, and full test coverage (`go vet` + `go test -count=1` clean); status **review**.
- **2026-04-20:** Code review (`bmad-code-review` / CR) — 3 layers (Blind Hunter, Edge Case Hunter, Acceptance Auditor) all returned findings. Triage: 3 decision-needed, 6 patch, 5 defer, 11 dismissed as noise.
- **2026-04-20:** Review patches batch-applied (CR follow-up). All 3 decision-needed items resolved as patches (`patch_strict` AC #1 ordering; `patch_sentinel` `store.ErrMarshalTask`; `patch_match_spec` Task 1 default helper template). Code changes: `cmd/config.go` (strict ordering + `op="config"` + empty-path guard), `cmd/storeerr.go` (literal default template + nil guards), `internal/store/lock.go` (+`ErrMarshalTask`), `internal/store/json_store.go` (wrap marshal errors with sentinel), `internal/autosave/runner.go` (terminal classification of `ErrMarshalTask`, `>=` threshold, simplified `isRecoverableSaveErr`, removed unused `io/fs` import). Test updates: `cmd/storeerr_test.go` (default branch wording + nil-err regression test + verb test rebased to permission branch), `cmd/root_test.go` (`store:` → `config:` assertions + AC #1 stdout-empty assertion), `internal/autosave/runner_test.go` (`reached threshold` + `TestClassification_MarshalFailure_IsTerminal`). `go vet ./...` and `go test ./...` both clean.
- **2026-04-20:** Marked **done** in `sprint-status.yaml`; `epic-1` set to **done** (all Epic 1 stories complete). Story file status updated to **done**.

## Tasks / Subtasks (continued)

### Review Findings

- [Review][Decision→Patch] `**config` prints stdout before `--check-store` may fail** — Resolved `patch_strict`: `runConfig` now runs the `--check-store` branch BEFORE any stdout `Fprintf`, so a failed check produces zero stdout. Regression assertion added in `TestConfigCommand_CheckStore_BadSchema_StderrNonZero` (`out.Len() != 0` ⇒ fatal "AC #1: failed --check-store must NOT emit stdout").
- [Review][Decision→Patch] **Marshal failures are NOT classified as terminal** — Resolved `patch_sentinel`: introduced `store.ErrMarshalTask` (`internal/store/lock.go`), wrapped both marshal sites in `store.Save` with `fmt.Errorf("%w: ...", store.ErrMarshalTask, ...)`, and added it to `isTerminalSaveErr`. New unit test `TestClassification_MarshalFailure_IsTerminal` locks both classifiers (terminal=true, recoverable=false).
- [Review][Decision→Patch] **Default helper-line phrasing diverges from Task 1 template** — Resolved `patch_match_spec`: default branch in `classifyStoreError` now emits the literal Task 1 template `"%s: %v (path=%q); inspect or restore the task store before retrying."` (no read/write verb — the wrapped err already conveys the action). The `fs.ErrPermission` branch keeps verb-awareness for the "cannot read/write task store at %q" sub-message. `default_io` test case updated to assert `(path=` and the literal hint suffix; `TestFormatStoreSaveError_UsesWriteVerb` rewritten to exercise the permission branch (the only branch that still differentiates verbs).
- [Review][Patch] **Off-by-one: threshold trips on the (N+1)th failure, not the Nth** [`internal/autosave/runner.go`] — Changed `>` to `>=` in `Runner.tick`; message updated from "exceeded threshold" to "reached threshold". `TestRunner_ExceedsMaxConsecutiveFailures_ExitsRun` updated to expect "reached threshold". Now matches README "After 5 consecutive recoverable failures the loop bails out" exactly.
- [Review][Patch] `**formatStore*Error` emits a blank newline when `err == nil`** [`cmd/storeerr.go`] — Added early-return guards at the top of both helpers when `err == nil`. New regression test `TestFormatStoreErrors_NilErr_NoOutput` asserts `buf.Len() == 0` for both helpers.
- [Review][Patch] `**isRecoverableSaveErr` has dead branches before unconditional `return true**` [`internal/autosave/runner.go`] — Collapsed body to `return err != nil && !isTerminalSaveErr(err)`. Removed redundant `errors.Is(err, store.ErrStoreLocked) || errors.Is(err, fs.ErrPermission)` branch and the now-unused `io/fs` import. Doc comment expanded to explain the circuit-breaker delegation.
- [Review][Patch] `**config --check-store` passes `op="store"` instead of the calling command name** [`cmd/config.go`] — Changed both call sites to pass `"config"`. Updated `TestConfigCommand_CheckStore_BadSchema_StderrNonZero`, `TestConfigCommand_CheckStore_BadSchema_HelperWording`, and `TestConfigCommand_CheckStore_ExclusiveLockHeld_StderrNonZero` to assert `"config:"` instead of `"store:"`.
- [Review][Patch] **Tests discard `store.TryExclusiveLock` errors with `_`** [`internal/autosave/runner_test.go`] — Verified all three call sites (`TestRunner_RecoverableLockContention_KeepsDirtyAndLogs`, `TestRunner_ExceedsMaxConsecutiveFailures_ExitsRun`, `TestRunner_FlushOnCancel_FailureSurfacesAsWrappedError`) already use `holder, err := …` with `t.Fatalf("seed lock: %v", err)` on non-nil. The `holder, _ :=` pattern flagged by the bundle had been corrected before patch application; no further change needed.
- [Review][Patch] `**config --check-store` silently no-ops when `[storage] path` is empty** [`cmd/config.go`] — Added explicit `storePath == ""` guard inside the `checkStore` branch that routes through `formatStoreLoadError(cmd.ErrOrStderr(), "config", "", store.ErrEmptyStorePath)` and returns the sentinel as the command error. Defense-in-depth on top of `config.Load`'s validation.
- [Review][Defer] `**internal/autosave` formats its own stderr lines instead of routing through `formatStoreSaveError`** [`internal/autosave/runner.go tick`/`flushOnShutdown`] — deferred, architectural. The `cmd → cmd` "single source of truth" wording in `cmd/storeerr.go` is honored at the cmd boundary, but the runner-injected logger receives different phrasing ("cannot write task store at %q: ...; will retry on next tick (N consecutive failures)" vs the cmd helper's wording). Foreshadowed in Story 5.5 (mutation feedback consistency pass) — defer until then.
- [Review][Defer] **Sleep-based synchronization in autosave concurrency tests** [`internal/autosave/runner_test.go` multiple tests] — deferred, test-quality. `TestRunner_RecoverableLockContention_KeepsDirtyAndLogs`, `TestRunner_FlushOnCancel_*`, `TestRunner_IntervalZero_*` rely on `time.Sleep(50ms..120ms)` to assume the runner has reached a stable state before `cancel()` / assertion. Tests pass today; would benefit from a deterministic hook (e.g. an internal `func tickHook()` or a "first save attempt completed" channel) when test flakiness becomes observable.
- [Review][Defer] `**autosave_interval_seconds` overflow on `time.Duration(int) * time.Second`** [`cmd/watch.go:69`] — deferred, out-of-scope. Story 1.2 (config validation) owns bounds checking on the integer. If a future story needs to defend at the watch boundary, add a clamp+error before constructing the runner.
- [Review][Defer] `**store.Save` is not context-aware; flush-on-shutdown blocks until completion** [`internal/autosave/runner.go flushOnShutdown`] — deferred, architectural. A cancel during a slow save (NFR-P2 "<500ms" target should hold but is not enforced) extends the shutdown window. Architecture explicitly scopes save atomicity over context-awareness; revisit only if a real shutdown-latency complaint surfaces.
- [Review][Defer] `**os.Remove(tmpPath)` failure on aborted `Save` leaks the temp file** [`internal/store/json_store.go:140-143`] — deferred, pre-existing. Story 1.4 owns `Save` atomicity. The `defer` swallows the remove error with `_`. Cleanup-failure path is rare and not visible to the user; revisit if temp-file accumulation is reported.