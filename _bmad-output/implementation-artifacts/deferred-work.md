# Deferred Work

## Deferred from: code review of 5-3-powershell-tab-completion-for-subcommands-and-key-flags.md (2026-04-21)

- **Binary/command-name skew vs `Register-ArgumentCompleter` target** — Cobra generates completion registered under the name `todo`; renaming the binary or PATH shadowing silently breaks tab completion. Inherent Cobra PowerShell completion behavior; revisit if a story addresses binary aliasing or renamed distribution artifacts.
- `**shellCompleteLines` parser tightly coupled to Cobra's `:` directive line format** — the helper stops collecting at the first `:` prefix line per Cobra's protocol; a breaking Cobra protocol change would silently truncate completions. Acceptable dependency on Cobra internals; revisit only if Cobra changes its completion wire format.
- `**resetAddCmdForTest` called unconditionally in `shellCompleteLines` for non-add tests** — `shellCompleteLines` couples all completion tests to add command reset logic; if `resetAddCmdForTest` ever has side effects, unrelated tests break. Pre-existing test helper pattern; revisit in a future test-hygiene pass.
- `**TestCompletion_BuiltinRootSubcommands` asymmetric coverage** — the test asserts known subcommands are present but does not fail when new subcommands are added without being listed; the invariant is one-directional. Acceptable for current scope; expand to a bidirectional check in a future test-quality pass.

## Deferred from: code review of 5-5-mutation-feedback-consistency-pass.md (2026-04-21)

- `done_test.go` is absent from the story 5-5 File List and Completion Notes, yet holds the only exact-match assertion for the `done` success string (`"Marked task open1111 done.\n"`). Audit trail gap only — assertion is correct, no regression exists. Add to file list for completeness in a future story or retrospective pass.
- `store.Save(storePath, nil)` in `purge.go` assumes `store.Save` marshals `nil` as an empty JSON array rather than `null`. Pre-existing from story 5-4. Revisit if store layer is refactored.
- Trailing period after closing parenthesis in `"purge: cancelled (no changes made)."` (`purge.go:115`). Pre-existing from story 5-4. Normalize punctuation style in a future polish pass.

Items raised during BMAD code reviews and explicitly deferred (pre-existing, out-of-scope, or accepted risk for the current story). Pull these into a future story when they become in scope.

## Deferred from: Epic 7 code review (2026-05-01)

- **No HTTP server timeouts** — `http.ListenAndServe` has no `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, or `IdleTimeout`. Acceptable for single-user localhost MVP (NFR-S4). Revisit if the server is exposed outside localhost or if a future story adds concurrent-client support.
- **Raw `err.Error()` in 500 responses** — store and OS error strings are forwarded verbatim to API clients. User is the operator on localhost; helpful for debugging. Sanitize if the server ever runs in multi-user or networked deployments.
- **No graceful shutdown / signal handler** — `SIGINT` kills the process mid-request. Atomic saves (`write → rename`) protect data integrity for the active request; in-flight requests that have loaded but not yet saved could lose their mutation. Acceptable for MVP single-user; add `http.Server.Shutdown` when multi-user or long-running session support is needed.
- **TOCTOU between Load and Save in HTTP handlers** — handlers use the per-request `store.Load → domain.Mutate → store.Save` pattern. The gofrs/flock lock is acquired and released per-operation, leaving a narrow window where two concurrent requests could interleave and the last-writer wins. Architectural decision for single-user localhost use per architecture.md. Revisit if concurrent-client use cases are introduced.
- **SPA deep-link routing** — `http.FileServer` returns 404 for client-side routes (e.g. `/tasks/new`) because they are not real files. Epic 8 will implement the React router; this placeholder only needs to serve `/`. Add a fallback-to-index-html handler when Epic 8 wires up the SPA.
- **MaxBytesReader missing on request bodies** — unbounded request bodies accepted. Localhost-only risk; add `http.MaxBytesReader(w, r.Body, maxBytes)` if body-bomb DoS becomes a concern.

## Deferred from: multi-goal split decision (2026-05-01)

- **Epic 8: React Web UI** — Vite + React + TypeScript SPA in `web/` (Stories 8.1–8.6). Deferred until Epic 7 REST API is complete and stable. Prerequisite: Story 7.1 must be done before 8.1; Stories 7.2–7.6 before 8.2–8.6.

## Deferred from: code review of 5-1-hierarchical-help-with-examples-and-file-locations.md (2026-04-21)

- `**list.go` Long uses "third column" instead of column name `[ ]`** (`cmd/list.go:22`) — AC #2 asks vocabulary to match on-screen labels; `[ ]` appears in the affordance clause later in the same Long text so AC #2 is satisfied, but the column-list description could be improved for clarity. Revisit in a future help-polish pass.
- `**version.go` Long hedge "when supported by the CLI framework"** (`cmd/version.go:13`) — Cobra unconditionally adds `--version` when `rootCmd.Version` is set; the hedge is technically true but unnecessary. Simplify to "also available via `todo --version`" in a future polish pass.

## Deferred from: code review of 3-5-terminal-width-aware-truncation.md (2026-04-20)

- **F-style / TSV width budget** — `maxSummaryRunesPlainF` counts tab characters as one rune each toward `TerminalWidth`. Real terminals often expand tabs to multiple columns; scripts usually care about byte-stable TSV, not visual width. Revisit only if a story requires visual alignment for piped output.

## Deferred from: code review of 3-4-mark-task-done-by-id-with-clear-affordance-hint-in-list-output.md (2026-04-20)

- `cmd.Execute` (`cmd/root.go`) exits with code 1 on `rootCmd.Execute()` error without writing the error to stderr; combined with `SilenceErrors: true` on subcommands, **wrong positional arity** (e.g. `todo done` with no id) can fail **silently** for the user. Overlaps the Story 2.1 deferred item on Cobra `ExactArgs` vs stderr wording; a holistic fix belongs in a future cross-command UX story (print `fmt.Fprintf(os.Stderr, "%v\n", err)` in `Execute`, or per-command validators with `done:` prefixes).

## Deferred from: code review of 2-2-add-output-shows-created-and-complete-by-for-the-new-task.md (2026-04-20)

- `cmd` integration tests: intermittent `replace task store: rename … Access is denied` on Windows when `store.Save` renames temp → final under `%TEMP%` (AV/indexer/locking). Not introduced by Story 2.2; retry usually passes. Revisit if CI flakiness persists (e.g. retry helper, unique subdir per test run, or document Windows-only quirk).

## Deferred from: code review of 2-1-add-command-creates-a-task-with-description-and-complete-by.md (2026-04-20)

- Story Task 1 text described a sibling `newID(gen IDGenerator) (string, error)` seam for `crypto/rand` failures; shipped code uses `NewIDGenerator()` with panic on `rand.Read` failure only. Revisit if a future policy forbids panic in command paths — introduce an error-returning `GenerateTaskID() (string, error)` and wire `runAdd` through it.
- AC #1 wording “`created_at` at command start” vs actual `time.Now()` immediately before `NewTask` (after config resolution and `store.Load`). Sub-millisecond skew; acceptable for MVP. Revisit for audit-heavy deployments by capturing `now := time.Now()` as the first statement in `runAdd` if needed.
- AC #3 “single line to stderr” can be contradicted by Cobra’s pre-`RunE` message when `cobra.ExactArgs(1)` fails (wrong positional arity). Framework behavior shared with other subcommands; revisit only if UX mandates a custom arg validator.

## Deferred from: code review of 1-7-recoverable-load-save-errors-without-silent-total-loss.md (2026-04-20)

- `internal/autosave/runner.go` formats its own stderr lines via the injected `ErrorLogger` instead of routing through `cmd/storeerr.go formatStoreSaveError`, so the "single source of truth" wording in the cmd helper is bypassed for tick/flush diagnostics. Architectural — foreshadowed in Story 5.5 (mutation feedback consistency pass); revisit then.
- Autosave concurrency tests (`TestRunner_RecoverableLockContention_KeepsDirtyAndLogs`, `TestRunner_FlushOnCancel_`*, `TestRunner_IntervalZero_`*) rely on fixed `time.Sleep(50ms..120ms)` to assume runner state has stabilized before assertion. Tests pass today; replace with a deterministic test hook if flakiness becomes observable on CI.
- `cmd/watch.go` constructs `time.Duration(cfg.AutosaveIntervalSeconds) * time.Second` without bounds checking. Out-of-scope: Story 1.2 owns config validation. Add a defensive clamp at the watch boundary only if a future story relaxes the validator.
- `internal/autosave/runner.go flushOnShutdown` blocks on `store.Save` until completion; `store.Save` is not context-aware. Architecture explicitly scopes save atomicity over context-awareness; revisit if a real shutdown-latency complaint surfaces (NFR-P2 target <500ms should hold).
- `internal/store/json_store.go Save` discards the error from the `os.Remove(tmpPath)` cleanup path with `_`. Pre-existing from Story 1.4. Cleanup failure is rare and not user-visible; revisit if temp-file accumulation is reported.

## Deferred from: code review of 1-6-periodic-autosave-loop.md (2026-04-20)

- `todo watch` does not invoke `autosave.Runner.ReplaceTasks`; nothing marks the runner dirty in production until Epic 2 (or a later story) connects task mutations to the long-running process—by design for this story; integrate when add/list flows share the runner or equivalent.
- Optional: on interrupt, best-effort `store.Save` when dirty to shrink the window between the last autosave tick and process exit—only relevant once in-memory edits exist outside the ticker path.

## Deferred from: code review of story-1-5 (2026-04-19)

- `internal/store/json_store.go` `Save` self-conflicts when a caller pre-acquires `TryExclusiveLock(path)` (`flock.Flock` instances on the same path do NOT share state). Blocks the literal AC#1 "**load → optional domain work → save**" transactional scope and the Epic-2.1 "lock acquired" pattern. Revisit when Epic-2.1 needs it: introduce `SaveLocked(handle, path, tasks)` + `WithExclusiveLock(path, fn)` and route all writes through one of them.
- `cmd/config.go --check-store` short-circuits the lock probe when the store file is missing (`os.Stat` IsNotExist → silent OK). Pre-existing missing-file no-op semantic from Story 1.4. Revisit if any reader path needs to surface lock contention before the store file exists.
- `internal/store/json_store.go` `Save` does not `fsync` the parent directory after `os.Rename`. Pre-existing atomic-save scope from Story 1.4. Affects power-loss durability on POSIX; Windows behavior differs.
- `internal/store/lock.go` lock file permissions are left to OS defaults from `gofrs/flock`. Out of MVP scope (single-user Windows CLI per `_bmad-output/project-context.md`). Revisit if multi-user data directories ever ship.
- TOCTOU window between `os.Stat(storePath)` and `store.Load(storePath)` in `cmd/config.go --check-store`. Pre-existing structure from Story 1.4. Acceptable because both paths return non-zero on error and the race window is narrow for an interactive CLI.