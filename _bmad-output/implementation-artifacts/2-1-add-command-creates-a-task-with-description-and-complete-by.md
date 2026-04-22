# Story 2.1: Add command creates a task with description and complete-by

Status: done



## Story

As a **solo user**,
I want **to add a task with a description and a complete-by deadline from the CLI**,
so that **I can capture work and deadlines without leaving the terminal (FR1, FR2, FR3, FR16 — add path)**.

[Source: `_bmad-output/planning-artifacts/epics.md` — Epic 2 / Story 2.1; `_bmad-output/planning-artifacts/prd.md` — FR1–FR4, FR16; `_bmad-output/planning-artifacts/architecture.md` — Project Structure & Boundaries; `_bmad-output/project-context.md` — Windows CLI, file-backed storage]

## Acceptance Criteria

1. **Given** a valid TOML config (resolved per `--config` or default) whose `[storage] path` points at a writable directory
  **When** the user runs `todo add "<description>" --complete-by <RFC 3339 timestamp>` (description as a positional arg) and the exclusive store lock is acquired
   **Then** a new `domain.Task` is appended to the existing task collection with:
  - a **stable, unique** non-empty string `id` distinct from every existing id in the loaded store,
  - `created_at` set to the current time at command start (stored as UTC), independent of any user input (FR3),
  - `complete_by` set to the parsed `--complete-by` value (stored as UTC; original instant preserved for round-trip per Story 2.2),
  - `description` set to the trimmed positional argument (leading/trailing whitespace removed; inner whitespace preserved),
  - `is_completed = false`,
   the updated collection is persisted via `store.Save` (atomic temp → sync → rename, exclusive flock), and the command exits **0** [Source: `epics.md` Story 2.1 AC; `architecture.md` — Data Architecture, Project Structure & Boundaries; `internal/store/json_store.go` `Save`].
2. **Given** AC #1 succeeds
  **When** the command finishes
   **Then** **stdout** contains a single short past-tense confirmation line that **at minimum includes the new task `id`** (e.g. `Added task <id>.`) and **stderr is empty** for that invocation (FR16; UX-DR8 success-line pattern). Richer per-row display of `created` / `complete-by` is **explicitly out of scope here** and lands in Story 2.2 — keep the line short and id-anchored so Story 2.2 can extend it without breaking parsers [Source: `epics.md` — Story 2.2 ("Add output shows created and complete-by"); `ux-design-specification.md` — Feedback Patterns ("Short, past tense: `Marked task 3 done.`")].
3. **Given** invalid user input — empty/whitespace-only description, missing `--complete-by`, or `--complete-by` value that fails RFC 3339 parsing
  **When** the user runs `add`
   **Then** the command writes a **single line to stderr** prefixed `add:` describing **what failed** and **how to fix it** (e.g. `add: --complete-by is required (RFC 3339, e.g. 2026-04-25T17:00:00Z)`), exits **non-zero**, **does not** print a confirmation on stdout, and **does not** call `store.Save` (no on-disk side effects) [Source: `epics.md` Story 2.1 AC final clause (FR16); `ux-design-specification.md` — Feedback Patterns table ("User error … stderr … What + fix"); `architecture.md` — Error Handling Patterns].
4. **Given** the `[storage] path` resolves but the store cannot be loaded (corrupt JSON, missing/unsupported `schema_version`, lock contention via `store.ErrStoreLocked`, permission error, IO error)
  **When** `add` calls `store.Load`
   **Then** the command surfaces the failure via the **shared** `cmd/storeerr.go` `formatStoreLoadError(cmd.ErrOrStderr(), "add", storePath, err)` helper (no ad-hoc `errors.Is(err, store.ErrStoreLocked)` block in `cmd/add.go`), exits non-zero, and **does not** call `store.Save` [Source: Story 1.7 AC #1, #7 — single-helper requirement; `cmd/storeerr.go` `formatStoreLoadError`; `internal/store/lock.go` `ErrStoreLocked`].
5. **Given** load succeeds (including the **legitimate empty** case: missing file → `(nil, nil)`, or `{"schema_version":"1","tasks":[]}` → `([], nil)`) and the new task is appended
  **When** `store.Save` returns an error (lock contention, permission error, `ErrEmptyStorePath`, `ErrInvalidStorePath`, `ErrMarshalTask`, `SchemaVersionError`, generic IO)
   **Then** the command surfaces the failure via the **shared** `formatStoreSaveError(cmd.ErrOrStderr(), "add", storePath, err)` helper, exits non-zero, and **stdout remains empty for that invocation** (no premature confirmation line) [Source: Story 1.7 AC #1, #7; `cmd/storeerr.go` `formatStoreSaveError`; `internal/store/lock.go` typed errors].
6. **Given** `add` is invoked while a long-running `todo watch` process holds (or is in the middle of acquiring) the exclusive lock on the same store
  **When** `store.Save` from `add` cannot acquire the exclusive flock (`store.ErrStoreLocked`)
   **Then** `add` exits non-zero with the standard helper line (`add: another instance holds the task store lock (<path>); close the other process or retry.`) — `add` **never** retries internally, **never** waits, and **never** writes a partial file (FR23, Story 1.5 contract) [Source: `architecture.md` — API & Communication Patterns; `cmd/root.go` `Long` (concurrency policy); Story 1.5 AC; `cmd/storeerr.go` lock branch].
7. **Given** AC #1 succeeds and a subsequent `add` runs with a different description and complete-by
  **When** the second `add` completes
   **Then** the on-disk store contains **both** tasks in append order (existing tasks are preserved; nothing is dropped), each with **distinct** `id` values, and a `store.Load` round-trip returns the same slice with both tasks intact [Source: `epics.md` — Story 2.2 round-trip clause; `architecture.md` — Data Architecture; `internal/store/json_store_test.go` `TestLoad_RoundTrip`].
8. **Given** a developer reads `--help` for the `add` command
  **When** they run `todo add --help`
   **Then** the output (on stdout) shows: a short purpose line, the positional `<description>` argument, the **required** `--complete-by` flag with the **expected RFC 3339 format and a copy-pastable example**, and a one-sentence pointer that successful invocations write to the store at `[storage] path` (FR20 baseline; full hierarchical-help polish lands in Story 5.1) [Source: `ux-design-specification.md` — UX-DR6 / Help surface; `epics.md` — Story 5.1].

## Tasks / Subtasks

- **Task 1 — Domain constructor and id generator** (AC: #1, #7)
  - Add `internal/domain/id.go` exposing:
    - `IDGenerator func() string` type alias.
    - `NewIDGenerator() IDGenerator` returning a function that produces an **8-character lowercase base32** id (5 random bytes from `crypto/rand`, encoded with `base32.StdEncoding.WithPadding(base32.NoPadding)` then `strings.ToLower`). Document collision probability as negligible at MVP scale (~500 tasks per `_bmad-output/planning-artifacts/prd.md` NFR-P1).
    - On `crypto/rand.Read` error (extremely rare): return the wrapped error from a sibling helper `func newID(gen IDGenerator) (string, error)`; the public generator returned by `NewIDGenerator()` panics only if it cannot produce randomness (document — `crypto/rand` failure is treated as fatal per Go stdlib convention, but commands should call the error-returning seam below in production paths).
  - Add `internal/domain/task.go` constructor:
    - `func NewTask(gen IDGenerator, description string, completeBy time.Time, now time.Time, existing []Task) (Task, error)`.
    - Trims `description`; returns `ErrEmptyDescription` (new exported sentinel in `internal/domain`) when empty/whitespace-only.
    - Returns `ErrZeroCompleteBy` (new exported sentinel) when `completeBy.IsZero()` — Story 2.1 requires a deadline; optional/no-deadline tasks are out of scope and re-enabled by a later story by simply not calling this validation.
    - Generates `id` via `gen()`; if the generated id collides with any `existing[i].ID`, calls `gen()` up to **8 times**; after that, returns a wrapped error `domain: id collision after retries` (defensive — must not loop unbounded).
    - Sets `CreatedAt = now.UTC()`, `CompleteBy = completeBy.UTC()`, `IsCompleted = false`, `Description = strings.TrimSpace(description)`.
  - **Do NOT** add JSON tags or change marshalling — the existing `MarshalTaskJSON` already handles snake_case + RFC 3339 + omitempty `complete_by`.
- **Task 2 — `cmd/add.go` command wiring** (AC: #1, #2, #3, #4, #5, #6, #8)
  - New file `cmd/add.go` exposing `addCmd *cobra.Command` with:
    - `Use:           "add <description>"`
    - `Short:         "Add a new task with a complete-by deadline"`
    - `Long:` — see AC #8: include the RFC 3339 example `2026-04-25T17:00:00Z`, the policy that `[storage] path` from the resolved config receives the write, and a one-line concurrency note pointing at root help.
    - `Args:          cobra.ExactArgs(1)` — positional description.
    - `SilenceErrors: true`, `SilenceUsage:  true` (mirror `cmd/watch.go`/`cmd/config.go`).
    - `RunE:          runAdd`.
  - File-scope flag var `var addCompleteBy string`.
  - `init()` — register `--complete-by` (`StringVar`, no short flag, default `""`, usage line includes the RFC 3339 example) and `rootCmd.AddCommand(addCmd)`.
  - `runAdd(cmd *cobra.Command, args []string) error` order of operations:
    1. **Validate flag presence** (`addCompleteBy == ""`): emit `fmt.Fprintln(cmd.ErrOrStderr(), "add: --complete-by is required (RFC 3339, e.g. 2026-04-25T17:00:00Z)")` and return a sentinel error (e.g. `errMissingCompleteBy`). **Do not** call config load.
    2. **Parse complete-by** with `time.Parse(time.RFC3339, addCompleteBy)`; on error emit `add: invalid --complete-by %q: %v (expected RFC 3339, e.g. 2026-04-25T17:00:00Z)` and return the parse error wrapped.
    3. **Validate description** with `strings.TrimSpace(args[0]) == ""` → emit `add: description must not be empty` and return `domain.ErrEmptyDescription` (wrapped).
    4. **Resolve config** via the existing `resolveConfigPath(cmd)` helper, then `config.Load`. On failure: `fmt.Fprintf(cmd.ErrOrStderr(), "add: %v\n", err)` and return — same shape as `runWatch` (do **not** route through `formatStoreLoadError` for **config** errors; it is for **store** errors only).
    5. **Storage path:** `storePath := strings.TrimSpace(cfg.Storage.Path)`. (`config.Load` already validates non-empty + absolute via `ValidateStoragePath`; no extra check needed but a defensive empty-guard is acceptable.)
    6. **Load existing tasks:** `tasks, err := store.Load(storePath)`. On error: `formatStoreLoadError(cmd.ErrOrStderr(), "add", storePath, err); return err`.
    7. **Build task:** `gen := domain.NewIDGenerator(); task, err := domain.NewTask(gen, args[0], parsedDeadline, time.Now(), tasks)`. On `err`: `fmt.Fprintf(cmd.ErrOrStderr(), "add: %v\n", err); return err`.
    8. **Append + save:** `tasks = append(tasks, task); if err := store.Save(storePath, tasks); err != nil { formatStoreSaveError(cmd.ErrOrStderr(), "add", storePath, err); return err }`.
    9. **Confirmation:** `fmt.Fprintf(cmd.OutOrStdout(), "Added task %s.\n", task.ID)` and return `nil`.
  - **CRITICAL:** validation steps 1–3 must run **BEFORE** any store I/O so a bad invocation never touches the disk and never holds a lock (AC #3 — "no on-disk side effects").
- **Task 3 — Register `add` and update root help** (AC: #1, #8)
  - In `cmd/root.go`, register the new command (`rootCmd.AddCommand(addCmd)`) — but prefer keeping the registration in `cmd/add.go init()` to match how `watch` registers itself. Verify the existing `TestRootHelp_PrintsUsageToStdout` still passes (it asserts `watch` appears in help; add an analogous assertion for `add` in the test update below).
- **Task 4 — Domain tests** (AC: #1, #3, #7)
  - `internal/domain/id_test.go` (new):
    - Generator returns a non-empty string of the documented length (8 chars).
    - 1000 sequential calls produce zero duplicates within the run (sanity-check uniqueness; not a cryptographic guarantee).
  - `internal/domain/task_test.go` (extend):
    - `TestNewTask_HappyPath` — given a fixed `now` and a non-colliding generator (`func() string { return "id1" }`), result has `ID=="id1"`, `Description=="hello"` (trimmed from `"  hello  "`), `CreatedAt == now.UTC()`, `CompleteBy == deadline.UTC()`, `IsCompleted == false`. Uses `time.Date(...)` only — **no `time.Now`** in tests.
    - `TestNewTask_EmptyDescription_Error` — empty and whitespace-only inputs both return `domain.ErrEmptyDescription`.
    - `TestNewTask_ZeroCompleteBy_Error` — `time.Time{}` returns `domain.ErrZeroCompleteBy`.
    - `TestNewTask_IDCollisionRetries` — generator returns `"dup"` for the first 3 calls then `"new"`; existing tasks contain `{ID: "dup"}`. Result has `ID == "new"`. Use a counter closure as the generator.
    - `TestNewTask_IDCollisionExhausted_Error` — generator always returns `"dup"`; existing contains `{ID: "dup"}`; expect a non-nil error whose message contains `id collision`.
    - `TestNewTask_TimestampsForcedToUTC` — pass `now` and `deadline` in `time.FixedZone("EST", -5*3600)`; result fields are `.Equal()` to the inputs but `Location()` is `time.UTC`.
- **Task 5 — `cmd/add` integration tests** (AC: #1, #2, #3, #4, #5, #6, #8)
  - New `cmd/add_test.go`. Pattern after `cmd/root_test.go` `TestConfigCommand_*`: build a temp dir + temp config TOML pointing `storage.path` at `<tempdir>\tasks.json`, set `rootCmd.SetOut`/`SetErr`/`SetArgs`, call `rootCmd.Execute()`, assert outputs.
  - Add a helper `resetAddCmdForTest(t)` that resets `addCompleteBy` between subtests (mirror `resetRootCmdForTest` flag-reset pattern; the persistent `--config` reset already happens there — call it from each subtest).
  - Tests:
    - `TestAdd_HappyPath_AppendsAndConfirms` — fresh dir (no store file). Run `add "buy milk" --complete-by 2026-04-25T17:00:00Z`. Assert exit `nil`, stderr empty, stdout matches `^Added task [a-z2-7]{8}\.\n$` (the id format from Task 1). Then `store.Load(storePath)` returns 1 task with `Description=="buy milk"` and `CompleteBy.Equal(time.Date(2026,4,25,17,0,0,0,time.UTC))`.
    - `TestAdd_AppendsToExistingStore` — pre-write `{"schema_version":"1","tasks":[{"id":"seed","description":"old","created_at":"2026-04-19T10:00:00Z","is_completed":false}]}`. Run `add` with new description. Assert the loaded store contains BOTH tasks in order, distinct ids (AC #7).
    - `TestAdd_MissingCompleteBy_Stderr` — run `add "x"` with no `--complete-by`. Assert non-nil error, stderr contains `add:` and `--complete-by is required`, stdout empty, store file does NOT exist on disk (AC #3 "no on-disk side effects").
    - `TestAdd_BadCompleteBy_Stderr` — `--complete-by "tomorrow"`. Assert non-nil error, stderr contains `add:` and `invalid --complete-by` and `RFC 3339`, stdout empty, no file written.
    - `TestAdd_EmptyDescription_Stderr` — `add "   "` with valid `--complete-by`. Assert non-nil error, stderr contains `add:` and `description must not be empty`, stdout empty, no file written.
    - `TestAdd_LoadFailure_BadSchema_RoutesThroughHelper` — pre-write `{"schema_version":"99","tasks":[]}`. Run `add ...`. Assert stderr contains `add:` AND `task store schema is unsupported` (the Story 1.7 helper wording — proves the helper is called rather than ad-hoc text). Stdout empty.
    - `TestAdd_SaveFailure_LockHeld_RoutesThroughHelper` — call `store.TryExclusiveLock(storePath)` from the test before running `add`. Assert stderr contains `add:` AND `another instance holds the task store lock` AND `close the other process or retry`. Release the lock in `defer`.
    - `TestAdd_AppearsInRootHelp` — augment or sit alongside `TestRootHelp_PrintsUsageToStdout`: assert `add` appears in the root usage output (AC #8).
    - `TestAdd_HelpFlag_ShowsRFC3339Example` — `rootCmd.SetArgs([]string{"add", "--help"})`. Assert stdout contains `--complete-by`, `RFC 3339`, and the literal example `2026-04-25T17:00:00Z`.
  - **All tests** use `t.TempDir()`, real `store.Save`/`store.Load` where reachable, and `bytes.Buffer` capture — no real terminal needed [Source: `_bmad-output/project-context.md`].
- **Task 6 — Documentation** (AC: #8)
  - `README.md` — under "Run", add a short subsection `### Add a task` documenting:
    - Usage: `.\todo.exe add "<description>" --complete-by <RFC 3339>`
    - Example: `.\todo.exe add "buy milk" --complete-by 2026-04-25T17:00:00Z`
    - Note: description is the positional argument (quote multi-word descriptions in PowerShell), `--complete-by` is required and must be RFC 3339 (UTC `Z` suffix or explicit offset such as `-04:00`), the task is appended to `[storage] path` from the resolved config, and lock-conflict semantics are inherited from the root help (point at the existing concurrency paragraph instead of duplicating it).
  - **Do NOT** introduce a separate user-docs file — keep README canonical for MVP per existing pattern.
- **Task 7 — Lint, tests, and story file maintenance** (Principles)
  - `go vet ./...` and `go test ./...` clean before marking done.
  - Fill **Dev Agent Record** (File List, Completion Notes) when implementing via `bmad-dev-story`.

### Review Findings

- [Review][Patch] Reject empty ids from `IDGenerator` in `NewTask` — [internal/domain/task.go:77] — fixed during review: return explicit error when `gen()` yields `""`; added `TestNewTask_EmptyGeneratorID_Error`.
- [Review][Defer] Story Task 1 mentioned a sibling `newID(gen IDGenerator) (string, error)` for `crypto/rand` errors — [internal/domain/id.go] — deferred: production path uses `NewIDGenerator()` with panic on `rand.Read` failure (idiomatic for fatal entropy loss); optional error-returning API can be added if a future story forbids panic in `cmd`.
- [Review][Defer] AC #1 “`created_at` at command start” vs `time.Now()` after config/load — [cmd/add.go:76] — deferred: sub-millisecond skew acceptable for MVP single-user CLI; revisit if audit requires `now := time.Now()` at top of `runAdd`.
- [Review][Defer] AC #3 “single line stderr” vs Cobra `ExactArgs(1)` pre-`RunE` for wrong arity — [cmd/add.go] — deferred: framework emits its own stderr line(s); same pattern as other Cobra verbs.

## Senior Developer Review (AI)

**Outcome:** Approve  
**Date:** 2026-04-20  
**Summary:** Implementation matches acceptance criteria; store helpers reused correctly; tests are strong. One defensive fix applied (empty id from generator). Remaining items are explicitly deferred with rationale.

**Action items**

- Guard `NewTask` against empty generator output — resolved in review (see Review Findings).
- Document / defer optional `newID` error seam — captured under Review Findings [Defer].

## Dev Notes

### Epic / product context

- **Epic 2 is the first user-visible mutating epic** — Epic 1 delivered the trustworthy foundation (config, store, atomic save, locks, autosave loop, error helpers). Story 2.1 is the first command that actually writes a task. Everything wired in Epic 1 (`store.Save`, `store.Load`, `cmd/storeerr.go`, `config.Load`) **must be reused, not re-invented**.
- **Story 2.2 is the immediate follow-up** in the same epic — it extends the AC #2 confirmation line to also display `created` and `complete-by` in human-readable form. **Keep Story 2.1's stdout line short and id-anchored** (`Added task <id>.`) so 2.2 can append to it without breaking parsers; do not pre-implement timestamp display here.
- **Epic 3** introduces the shared formatter (`internal/format`) for list output. **Do not** add ad-hoc table formatting in `cmd/add.go` — list-style display belongs to Epic 3.

### Architecture compliance (must follow)


| Topic                    | Rule                                                                                                                                                                                                                                                                                                                                                                                                                     |
| ------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **Boundaries**           | `cmd/add.go` parses flags + orchestrates; **no** business rules beyond trivial input validation. Domain constructor lives in `internal/domain`. Persistence routes through `internal/store` only — `cmd` never opens or fsyncs files itself [Source: `architecture.md` — Implementation Patterns / Enforcement Guidelines].                                                                                              |
| **Streams**              | Confirmation → **stdout**; all errors (validation, config, load, save) → **stderr**, never mixed [Source: `architecture.md` — API & Communication Patterns; UX-DR5].                                                                                                                                                                                                                                                     |
| **Exit codes**           | Non-zero on **any** user-visible failure; **0** only when the task is durably persisted and confirmed. Cobra `RunE` with `SilenceErrors: true` + `SilenceUsage: true` already routes the returned error through the process exit path without double-printing [Source: `architecture.md` — Error Handling Patterns; existing `cmd/watch.go` / `cmd/config.go`].                                                          |
| **Atomic save**          | Reuse `store.Save` only — temp → sync → rename + flock are already implemented; do **not** add a second write path [Source: Story 1.4; `internal/store/json_store.go`].                                                                                                                                                                                                                                                  |
| **Locks**                | One exclusive lock per `store.Save` invocation; do not pre-acquire from `cmd/add` (Story 1.5 deferred a `SaveLocked` API; `add` is single-shot so the per-call lock is sufficient) [Source: `_bmad-output/implementation-artifacts/deferred-work.md` — story-1-5 deferral].                                                                                                                                              |
| **Error helpers**        | Store **load** errors → `formatStoreLoadError(cmd.ErrOrStderr(), "add", storePath, err)`. Store **save** errors → `formatStoreSaveError(cmd.ErrOrStderr(), "add", storePath, err)`. Validation and config errors are **not** store errors; emit them directly with `fmt.Fprintf(cmd.ErrOrStderr(), "add: %v\n", err)` (matches `runWatch`'s config branch) [Source: Story 1.7 AC #7; `cmd/storeerr.go`; `cmd/watch.go`]. |
| **Time / serialization** | All timestamps stored as **UTC** RFC 3339; `domain.NewTask` must call `.UTC()` on both `CreatedAt` and `CompleteBy` before storing. The existing `MarshalTaskJSON` already produces RFC 3339 strings for `time.Time` via `encoding/json` [Source: `architecture.md` — Format Patterns; `internal/domain/task.go`].                                                                                                       |
| **Naming**               | Cobra command verb `add` (lowercase). Flag `--complete-by` (kebab-case long, no short). JSON keys already snake_case in domain; do not redefine them in `cmd` [Source: `architecture.md` — Naming Patterns].                                                                                                                                                                                                             |


### Library / framework requirements


| Dependency           | Note                                                                                                                                                                                                                                                                                                                                                                           |
| -------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **Standard library** | `crypto/rand`, `encoding/base32`, `errors`, `fmt`, `strings`, `time`, `context` (already in module). **No new third-party deps.**                                                                                                                                                                                                                                              |
| **Existing**         | `github.com/spf13/cobra` (Cobra `RunE` controls exit), `internal/store` (`Save`, `Load`, `ErrStoreLocked`, `ErrEmptyStorePath`, `ErrInvalidStorePath`, `ErrMarshalTask`, `SchemaVersionError`), `internal/domain` (`Task`, `MarshalTaskJSON`, `ParseTaskJSON`), `internal/config` (`Load`, `LoadOptions`), `cmd/storeerr.go` (`formatStoreLoadError`, `formatStoreSaveError`). |


### File structure requirements


| Path                                                                                                                                                                                  | Purpose                                                                                                                    |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| `cmd/add.go` (new)                                                                                                                                                                    | `addCmd`, `runAdd`, `--complete-by` flag, registration via `init()`. Thin command per `architecture.md` Project Structure. |
| `cmd/add_test.go` (new)                                                                                                                                                               | Integration tests for happy path, validation, load failure, save failure, lock contention, help output.                    |
| `internal/domain/id.go` (new)                                                                                                                                                         | `IDGenerator` type, `NewIDGenerator` (crypto/rand → base32 lower, 8 chars).                                                |
| `internal/domain/id_test.go` (new)                                                                                                                                                    | Length, non-empty, in-run uniqueness sanity check.                                                                         |
| `internal/domain/task.go` (edit)                                                                                                                                                      | Add `NewTask` constructor; add exported sentinels `ErrEmptyDescription` and `ErrZeroCompleteBy`.                           |
| `internal/domain/task_test.go` (edit)                                                                                                                                                 | Constructor coverage per Task 4 (happy path, validation, collision retry, UTC normalization).                              |
| `cmd/root.go` (no edit needed if `add.go` self-registers via `init()`; if `Long` text is updated to mention `add` explicitly, update `TestRootHelp_PrintsUsageToStdout` accordingly). |                                                                                                                            |
| `README.md` (edit)                                                                                                                                                                    | New `### Add a task` subsection under "Run".                                                                               |
| `_bmad-output/implementation-artifacts/sprint-status.yaml` (edit at end)                                                                                                              | `2-1-…` backlog → ready-for-dev (this story); `epic-2` backlog → in-progress (first story in epic).                        |


### Testing requirements

- **Domain tests are the canonical source of truth** for business rules per `_bmad-output/project-context.md` ("Unit tests focus on business logic, not implementation details") — `NewTask` must be table-driven where input shapes are enumerable.
- **Cmd tests** assert the **observable contract**: stdout/stderr content, exit (non-)nil error, on-disk store state. They MUST use `t.TempDir()` + `bytes.Buffer` and run real `store.Load` / `store.Save` (no mocks of the store) — same pattern as `cmd/root_test.go`.
- **Time injection:** `domain.NewTask` accepts `now time.Time` so tests pass `time.Date(...)` deterministically; the `cmd/add.go` caller passes `time.Now()`. Do **not** introduce a `clock` interface — the parameter is sufficient at this scope.
- **ID injection:** the constructor accepts an `IDGenerator` so tests pass a counter closure. `cmd/add.go` calls `domain.NewIDGenerator()`. Do **not** add a global `var nowFunc = time.Now` or `var idGen = …` — pass values directly to keep packages pure (matches the existing zero-state of `internal/domain`).
- **Lock contention** in tests must use `store.TryExclusiveLock(storePath)` from the test goroutine and release in `defer` — same pattern as `cmd/root_test.go` `TestConfigCommand_CheckStore_ExclusiveLockHeld_StderrNonZero` and `internal/autosave/runner_test.go`.
- **No race detector required** for these tests (the existing toolchain runs without `-race` per Story 1.7 Debug Log). `add` is single-threaded; `Runner` concurrency is unaffected.

### Previous story intelligence

- **Story 1.4** established `store.Save` / `store.Load` semantics and the **legitimate empty** rule: missing file → `(nil, nil)` is success. `**add` MUST treat `tasks == nil` from a successful load as the empty starting set** and append to it — not error out. Test `TestAdd_HappyPath_AppendsAndConfirms` (no pre-existing store file) covers this [Source: `1-4-json-task-store-with-atomic-save-and-schema-validation.md`; `internal/store/json_store.go` `Load`].
- **Story 1.5** added per-call exclusive lock on `Save` and **deferred** a `SaveLocked` / `WithExclusiveLock` API. Story 2.1 does NOT need it: `add` does load → modify → save in a single goroutine, and the ~ms-scale TOCTOU window between `Load` and `Save` is acceptable for a single-user CLI (matches the `cmd/config.go --check-store` precedent) [Source: `_bmad-output/implementation-artifacts/deferred-work.md` — story-1-5; `1-5-exclusive-store-lock-and-documented-multi-instance-behavior.md`].
- **Story 1.6** wired `autosave.Runner` but explicitly **deferred** "wire `ReplaceTasks` from production code". Story 2.1 also does NOT integrate with the long-running `watch` runner — `add` is its own process and exits after `store.Save`. If two `todo` processes run simultaneously (e.g. `watch` mid-tick + `add`), the flock mediates and the second one fails fast with `ErrStoreLocked` (AC #6) [Source: `_bmad-output/implementation-artifacts/deferred-work.md` — Story 1.6 deferral].
- **Story 1.7** centralized store-error wording in `cmd/storeerr.go` (`formatStoreLoadError` / `formatStoreSaveError`) and **explicitly stated** that "Epic 2 (`add`) and Epic 3 (`list`, `done`) MUST reuse the helper from Task 1 — flag any deviation in their PRs" [Source: `1-7-recoverable-load-save-errors-without-silent-total-loss.md` — Dev Notes / Epic context]. AC #4, #5, #6 above lock that requirement into Story 2.1's contract.
- **Existing `domain.Task`** already has all fields needed (`ID`, `Description`, `CreatedAt`, `CompleteBy`, `IsCompleted`) plus working `MarshalTaskJSON`/`ParseTaskJSON` round-trip (snake_case keys, RFC 3339, omitempty `complete_by`). **Do NOT** redefine these — the round-trip is locked by `TestMarshalTaskJSON_roundTrip` [Source: `internal/domain/task.go`; `internal/domain/task_test.go`].
- **Existing `cmd/config.go`** provides `resolveConfigPath(cmd)` that handles `--config` override vs `config.DefaultConfigPath()`. **Reuse it** in `runAdd` — do NOT duplicate the resolution logic [Source: `cmd/config.go` `resolveConfigPath`].

### Git intelligence summary

- Recent meaningful changes (Stories 1.6 / 1.7) all landed under `cmd/`, `internal/autosave/`, `internal/store/`, and `README.md`. `cmd/add.go` does not yet exist; `cmd/storeerr.go` is the most recent template for "thin cmd file delegating to internal helpers" — **mimic its file shape** (small, focused, no unused imports). The cmd layer convention is: imports grouped stdlib / third-party / `github.com/simple-demo-app-for-bmad/todo/internal/...` separated by blank lines.
- The Story 1.7 Change Log shows the team is comfortable with table-driven branch tests in `cmd/` (see `cmd/storeerr_test.go`) — apply the same shape for the input-validation matrix (Task 5 missing/bad/empty cases).

### Latest tech information

- **Cobra `cobra.ExactArgs(1)`** rejects 0 or ≥2 positional args BEFORE `RunE` runs and prints the standard "accepts 1 arg(s), received N" message via the usage path. With `SilenceUsage: true` we skip the long usage block; with `SilenceErrors: true` we control the stderr message. The combination matches `cmd/config.go`/`cmd/watch.go` (which use `cobra.NoArgs`) — Cobra still routes the `accepts 1 arg(s)` line through stderr [Source: `github.com/spf13/cobra` v1.10.2 docs; existing `cmd/watch.go`].
- `**time.Parse(time.RFC3339, s)**` accepts both `2026-04-25T17:00:00Z` (UTC) and `2026-04-25T17:00:00-04:00` (explicit offset). It rejects naked dates (`2026-04-25`) and locale strings (`tomorrow`) — matches AC #3 / AC #8 expectations [Source: Go `time` package docs]. For richer formats (e.g. `--complete-by "in 2 days"`), defer to a future story; do not introduce a date-parsing dependency.
- `**crypto/rand.Read**` is the cross-platform CSPRNG; `encoding/base32` is stdlib. The combination yields URL-safe, copy-pastable ids without a UUID dependency. Lowercased base32 (without padding) of 5 bytes = exactly 8 chars; collision probability for 500 ids ≈ `500² / (2 × 32⁸)` ≈ `1 / 8.6e9` — well under "never happens at MVP scale". Document the math in `id.go` doc comment [Source: Go `crypto/rand` and `encoding/base32` docs; PRD NFR-P1 ~500 tasks].
- `**encoding/json` Marshal of `time.Time**` uses RFC 3339 with nanosecond precision (`2026-04-25T17:00:00Z` round-trips exactly when input has no sub-second). The existing `TestMarshalTaskJSON_roundTrip` already locks this — Story 2.1 piggybacks on it and adds an end-to-end `add` → `store.Load` round-trip in Task 5 [Source: Go `encoding/json` docs; `internal/domain/task_test.go`].

### Project context reference

- **Windows** CLI; **file-backed** storage; **standard Go project structure**; tests focus on **business logic**, not implementation details — all four constraints satisfied by the file plan in "File structure requirements" above and the test plan in Task 4 / Task 5 [Source: `_bmad-output/project-context.md`].

### UX note

- **UX-DR8 success-line pattern:** "Short, past tense: `Marked task 3 done.`" — Story 2.1 mirrors this with `Added task <id>.` (id is the addressable handle a future `done <id>` command in Story 3.4 will accept). Resist the temptation to print extra detail; Story 2.2 is the place for the deadline echo [Source: `ux-design-specification.md` — Feedback Patterns table; `epics.md` — Story 2.2, Story 3.4].
- **UX-DR5 stream contract:** all error wording lives in either the cmd-local `add: …` lines (validation/config) or the shared store-error helpers (load/save). **Never** print errors on stdout, even for "nice" failures like missing flags [Source: `ux-design-specification.md` — UX Consistency Patterns / Feedback Patterns; `architecture.md` — Error Handling Patterns].

### Project Structure Notes

- All new files land in directories already present in the repo tree (`cmd/`, `internal/domain/`); no new package boundaries are introduced. Matches the Project Structure & Boundaries section of `architecture.md` exactly — `cmd/add.go` is a thin verb file, business logic lives in `internal/domain`, and persistence is delegated to `internal/store` (no edits there in this story).
- No conflicts with the unified project structure detected. The only judgment call is **where to put `IDGenerator`** — `internal/domain/id.go` was chosen over a new `internal/idgen` package because (a) ids are a domain concern (every task has one), (b) Story 1.4's domain layer already owns id-bearing types, and (c) avoiding an extra package keeps the cmd-side import list short.

### References

- Epics + AC source: `_bmad-output/planning-artifacts/epics.md` — Epic 2 / Story 2.1 (lines ~289–308), FR Coverage Map (FR1, FR2, FR3, FR16), Story 2.2 (round-trip).
- Architecture rules: `_bmad-output/planning-artifacts/architecture.md` — Project Structure & Boundaries; Implementation Patterns / Enforcement Guidelines; Error Handling Patterns; Naming Patterns; Format Patterns.
- UX rules: `_bmad-output/planning-artifacts/ux-design-specification.md` — Feedback Patterns table (mutation success line); UX-DR5 (streams); UX-DR8 (mutation feedback); UX-DR6 (help surface foreshadowed in Story 5.1).
- PRD: `_bmad-output/planning-artifacts/prd.md` — FR1–FR4, FR16, FR22 baseline; CLI Tool Specific Requirements / Output formats (plain text v1).
- Project context: `_bmad-output/project-context.md` — Go latest stable, Windows CLI, file storage, business-logic test focus.
- Code reuse: `internal/domain/task.go`, `internal/store/json_store.go`, `internal/store/lock.go`, `cmd/storeerr.go`, `cmd/config.go` (`resolveConfigPath`), `cmd/watch.go` (RunE / Silence pattern), `cmd/root_test.go` (test pattern + `resetRootCmdForTest`).
- Previous-story intelligence: `_bmad-output/implementation-artifacts/1-4-…md`, `1-5-…md`, `1-6-…md`, `1-7-…md`; `_bmad-output/implementation-artifacts/deferred-work.md`.

## Dev Agent Record

### Agent Model Used

Claude Opus 4.7 (Cursor agent, Amelia persona)

### Debug Log References

- `go vet ./...` — clean.
- `go test ./...` — all packages pass (`cmd`, `internal/autosave`, `internal/config`, `internal/domain`, `internal/store`).
- Initial test run surfaced one Cobra state bug: after running `add --help` the persistent `-h, --help` flag retained `Changed=true` on `addCmd`, so any subsequent `rootCmd.Execute()` call in the same process re-printed help instead of running `RunE`. Fixed in `resetAddCmdForTest` by also resetting the `help` flag on both `addCmd` and `rootCmd` between subtests.

### Completion Notes List

- AC #1: `add <description> --complete-by <RFC 3339>` constructs a `domain.Task` with stable 8-char lowercase base32 id (5 random bytes from `crypto/rand`), `created_at = time.Now().UTC()`, `complete_by = parsed.UTC()`, trimmed `description`, `is_completed=false`; persisted via `store.Save`.
- AC #2: success line is exactly `Added task <id>.\n` to stdout, stderr empty. Deliberately id-anchored so Story 2.2 can extend it.
- AC #3: validation order in `runAdd` is **flag presence → flag parse → description trim**, all BEFORE `config.Load`/`store.Load`. No on-disk side effects on validation failure (verified by `os.Stat` checks in three negative tests).
- AC #4 + AC #6: store-load failures (including `ErrStoreLocked`, `SchemaVersionError`, permission, IO) routed exclusively through `formatStoreLoadError(..., "add", storePath, err)` — no ad-hoc `errors.Is` branches in `cmd/add.go`.
- AC #5: store-save failures routed exclusively through `formatStoreSaveError`. Save runs only after `domain.NewTask` succeeds, so the confirmation line is gated behind a successful `Save`.
- AC #7: round-trip test runs `add` twice and reloads — both tasks present in append order with distinct ids.
- AC #8: `add --help` displays the `--complete-by` flag with the RFC 3339 example `2026-04-25T17:00:00Z`; root `--help` lists `add`.
- ID generator: 8-char lowercase base32 (5 bytes / 32^8 keyspace) with bounded `idCollisionRetries=8` defensive retry inside `domain.NewTask`. Generator never panics on input; only `crypto/rand` failure (treated as fatal per stdlib convention).
- All store interaction reuses existing `internal/store` and `cmd/storeerr.go` helpers — no new write path, no new error wording introduced.
- No new third-party dependencies.

### File List

- `cmd/add.go` (new)
- `cmd/add_test.go` (new)
- `cmd/root_test.go` (modified — added `add` assertion in root help test)
- `internal/domain/id.go` (new)
- `internal/domain/id_test.go` (new)
- `internal/domain/task.go` (modified — added `ErrEmptyDescription`, `ErrZeroCompleteBy`, `idCollisionRetries`, `NewTask`)
- `internal/domain/task_test.go` (modified — added `TestNewTask_`* coverage)
- `README.md` (modified — added `### Add a task` subsection under Run)
- `_bmad-output/implementation-artifacts/sprint-status.yaml` (modified — `2-1-…` ready-for-dev → in-progress → review)

---

## Change Log

- **2026-04-20:** Story created (`bmad-create-story` / CS); first backlog story in `sprint-status.yaml` for Epic 2 (`2-1-add-command-creates-a-task-with-description-and-complete-by`); epic-2 transitions backlog → in-progress; status **ready-for-dev**.
- **2026-04-20:** Story implemented (`bmad-dev-story` / DS). Added `add` Cobra command, `domain.NewTask` constructor with bounded id-collision retries, `domain.NewIDGenerator` (crypto/rand → 8-char lowercase base32), README "Add a task" docs, and full unit + integration coverage. `go vet ./...` and `go test ./...` clean. Status **review**.
- **2026-04-20:** Code review (`bmad-code-review` / CR): adversarial + edge-case + AC audit; applied defensive empty-id guard in `domain.NewTask` + test; deferred non-blocking story/process items to `deferred-work.md`. Status **done**.