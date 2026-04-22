# Story 1.5: Exclusive store lock and documented multi-instance behavior

Status: done

## Story

As a **solo user**,
I want **defined behavior if two processes touch the same store**,
so that **I am not surprised by corruption or silent merges (FR23; Additional Requirements)**.

[Source: `_bmad-output/planning-artifacts/epics.md` — Story 1.5; `architecture.md` — FR23 mapping, `internal/store` boundaries]

## Acceptance Criteria

1. **Given** `**github.com/gofrs/flock`** (or an equivalent maintained advisory-lock library) applied **around store mutations** (exclusive lock for the scope that performs **load → optional domain work → save** on the configured store path)
  **When** a **second process** needs the same store and **cannot** acquire the exclusive lock  
   **Then** the user sees a **clear message on stderr**, the process exits **non-zero**, and the message is actionable (path / “another instance”) [Source: epics.md — Story 1.5; architecture — Process Patterns — Error Handling].
2. **Given** the above
  **When** the user reads `**todo --help`** (root long help and/or a dedicated help topic if you add one) and `**README.md`**  
   **Then** both summarize **whether multiple concurrent instances are supported**, what **“conflict”** means, and that **exclusive locking** prevents concurrent writers [Source: epics.md — Story 1.5; FR23].
3. **Given** successful lock acquisition and normal operation
  **When** commands complete without lock contention  
   **Then** behavior stays consistent with prior stories (atomic save from Story 1.4, schema validation, stderr/stdout split) — **no** regression in `go test ./...` / `go vet ./...` [Source: Story 1.4 Dev Agent Record; architecture — Enforcement Guidelines].

## Tasks / Subtasks

- **Task 1 — Dependency** (AC: #1)  
  - Add `**github.com/gofrs/flock`** to `go.mod` (prefer **v0.13.x** or newer compatible with **Go 1.26**; run `go get github.com/gofrs/flock@latest` and commit the resolved version).  
  - **Do not** replace atomic save / JSON contract — **extend** `internal/store` only.
- **Task 2 — Lock API in `internal/store`** (AC: #1, #3)  
  - Add `**internal/store/lock.go**` (name may vary): thin wrapper over `flock.Flock` with a **dedicated lock file path** derived from the store path (e.g. `tasks.json.lock` beside the store, or lock the store file itself — **pick one**, document in package comment, stay consistent on Windows).  
  - Expose a small API, e.g. `TryExclusiveLock(storePath string) (*LockHandle, error)` where failure to lock returns a **typed or sentinel error** (e.g. `ErrStoreLocked`) suitable for `cmd` to print **one short stderr line** + hint.  
  - Ensure **unlock** on all paths (`defer` / `Close`); no leaked handles on panic-free paths.
- **Task 3 — Integrate lock with mutation paths** (AC: #1, #3)  
  - Any code path that **writes** the store (`store.Save`) must run **only while** the exclusive lock is held by **this** process.  
  - **Read-only** paths (e.g. `config --check-store` load-only) should either: (a) use a **shared** lock if the library supports it and you document it, or (b) use the **same exclusive** lock for simplicity — **choose explicitly** in Dev Notes and avoid deadlocks with Task 4.  
  - **Minimum viable scope for this story:** at least **one** real command path that would call `Save` in a future story must be **designed** so lock wraps the store; if **no** command calls `Save` yet, integrate lock in `**store.Save`** (acquire exclusive lock inside `Save` after validating path) **or** export `SaveLocked` — **prefer** one clear pattern so Epic 2 stories do not duplicate locking. [Source: epics Story 2.1 — “Given a valid store and lock acquired”.]
- **Task 4 — Cmd boundary: stderr + exit** (AC: #1)  
  - Map `ErrStoreLocked` (or equivalent) in `**cmd`** to **stderr** via `cmd.ErrOrStderr()` and **non-nil** `RunE` return so exit is **non-zero**; align with existing `SilenceErrors` / `SilenceUsage` patterns in `cmd/root.go` / `cmd/config.go`.  
  - Add a **testable** path: e.g. integration test or store test that simulates **holder + contender** (two goroutines / two `flock` instances on same lock file in `t.TempDir()`) and asserts contender gets lock failure and cmd would surface stderr (if you add a small `todo` subcommand for testing, keep it behind build tag or use store-level test only — **do not** ship debug-only user commands without product approval).
- **Task 5 — Documentation** (AC: #2)  
  - Update `**README.md`** — short subsection: **Concurrent instances**, exclusive lock file, what happens if another process holds the lock.  
  - Update **root command `Long`** / help text in `**cmd/root.go**` (or appropriate file) so `**todo --help**` states the same policy.  
  - Update `**internal/store/doc.go**` package comment to mention **locking** + **lock file** location.
- **Task 6 — Tests** (AC: #1–#3)  
  - `**internal/store/*_test.go`:** table-driven tests: acquire lock in goroutine A; B fails `TryLock` / equivalent; unlock A; B succeeds. Use `t.TempDir()` and real filesystem.  
  - Run `**go test ./...`** and `**go vet ./...`** before marking tasks complete [Source: `.cursor/skills/bmad-agent-dev` — Principles].
- **Task 7 — Story file maintenance** (AC: #2)  
  - Append **File List** and **Completion Notes** in this document when implementation is done (`bmad-dev-story`).

### Review Findings

- [Review][Defer] `Save` self-conflicts with externally held lock — `Save` always calls `TryExclusiveLock` against a *new* `flock.Flock`, so any caller pre-acquiring `TryExclusiveLock(path)` for a transactional **load → modify → save** gets `ErrStoreLocked` from `Save` against itself. Deferred until Epic-2.1 needs it; revisit then with `SaveLocked(handle, path, tasks)` + `WithExclusiveLock` API.
- [Review][Patch] `Save`/`Load` acquire lock BEFORE path validation → leaks `<path>.lock` files into cwd on bad input — fixed: `Load`/`Save` now validate `path != ""` and `dir != ""/"."` BEFORE acquiring the lock; `LockFilePath("")` returns `""` and `Try*Lock("")` returns `ErrEmptyStorePath`. New tests: `TestSave_InvalidPath_DoesNotLeakLockFile`, `TestTryExclusiveLock_EmptyPath_NoFileLeak`. [`internal/store/json_store.go`; `internal/store/lock.go`]
- [Review][Patch] `Load` creates `<storePath>.lock` even when the store file doesn't exist — fixed: `Load` now `os.Stat`s first; on `IsNotExist` returns `(nil, nil)` with **no** lock acquisition. New test: `TestLoad_MissingFile_DoesNotCreateLockFile`. [`internal/store/json_store.go`]
- [Review][Patch] Help/README wording misleads about reader behavior — fixed: both surfaces now state explicitly that a second command on lock conflict "exits immediately with a non-zero exit code … instead of waiting" and that concurrent reads also fail when a writer holds the exclusive lock. [`cmd/root.go`; `README.md`]
- [Review][Patch] AC#2 wording gap: neither help nor README uses "conflict" — fixed: both now say "lock conflict"; `TestRootHelp_PrintsUsageToStdout` now also asserts `"conflict"` in help. [`cmd/root.go`; `README.md`; `cmd/root_test.go`]
- [Review][Patch] `TestTryExclusiveLock_Contention_SecondFails` doesn't unlock A and re-attempt — fixed: renamed `TestTryExclusiveLock_Contention_SecondFails_ThenSucceedsAfterUnlock`; now unlocks h1 and asserts a second exclusive then succeeds. [`internal/store/lock_test.go`]
- [Review][Patch] `LockHandle.Unlock` errors silently discarded — fixed: `Load`/`Save` use named-return `err`; deferred Unlock surfaces a wrapped error if no prior error was set. [`internal/store/json_store.go`]
- [Review][Patch] `LockFilePath` does no normalization — fixed: `LockFilePath` now `filepath.Clean`s the input. New test: `TestLockFilePath_NormalizesEquivalentInputs`. [`internal/store/lock.go`]
- [Review][Patch] Lock-path wording inconsistent (`<storePath>.lock` vs `<storage.path>.lock`) — fixed: both `cmd/root.go` and `README.md` now say `<storage.path>.lock`. [`cmd/root.go`; `README.md`]
- [Review][Patch] No regression test for Save releasing its lock — fixed: added `TestSave_ReleasesLock_AllowsSubsequentExclusive`. [`internal/store/json_store_test.go`]
- [Review][Patch] No stale-lock note in README — fixed: added "The `<storage.path>.lock` sentinel file may persist on disk after a process exits; it is safe to delete when no `todo` process is running." [`README.md`]
- [Review][Patch] Quote `storePath` with `%q` in stderr messages — fixed: `cmd/config.go` lock-conflict message now uses `%q` for the path. [`cmd/config.go`]
- [Review][Defer] `--check-store` short-circuits the lock check when store file is missing [`cmd/config.go:48-66`] — deferred, intentional missing-file no-op semantic from Story 1.4
- [Review][Defer] No directory fsync after `os.Rename` — power-loss durability gap [`internal/store/json_store.go:120-138`] — deferred, pre-existing from Story 1.4 atomic-save scope
- [Review][Defer] Lock file permissions unspecified (multi-user) [`internal/store/lock.go:33-56`] — deferred, single-user Windows CLI per project context
- [Review][Defer] TOCTOU between `os.Stat` and `store.Load` in `--check-store` [`cmd/config.go:48-66`] — deferred, pre-existing structure from Story 1.4

## Dev Notes

### Epic / product context

- **Epic 1:** Story 1.4 delivers **atomic save** + **schema validation** without flock; **this story** adds **FR23** — **exclusive advisory lock** + **documented** multi-instance behavior.  
- **Downstream:** Epic 2 Story 2.1 assumes **“valid store and lock acquired”** — get the **locking pattern** right here.

### Architecture compliance (must follow)


| Topic                       | Rule                                                                                                                                                                                                       |
| --------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Boundaries**              | `**internal/store`:** file I/O, flock, atomic write — **no** `fmt.Print` to users; return `**error`**. `**cmd`:** stderr/stdout + exit [Source: `architecture.md` — Structure Patterns, Process Patterns]. |
| **Single persistence path** | **All** writes go through `**store`** with **lock + atomic save** — **no** writing JSON from `cmd` [Source: `architecture.md` — Anti-Patterns].                                                            |
| **FR23**                    | `**internal/store/lock.go`** + help/README [Source: `architecture.md` — Requirements to Structure Mapping].                                                                                                |


### Library / framework requirements


| Dependency                   | Note                                                                                                                                                                                              |
| ---------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `**github.com/gofrs/flock`** | **v0.13.x** stable line works with **Go 1.24+**; project uses **Go 1.26** [Source: pkg.go.dev / release notes]. Use `**Flock.TryLock()`** or `**TryRLock()`** per chosen shared/exclusive policy. |
| **Standard library**         | `path/filepath`, `os` — keep [Source: `project-context.md`].                                                                                                                                      |


### File structure requirements


| Path                                   | Purpose                                                          |
| -------------------------------------- | ---------------------------------------------------------------- |
| `internal/store/lock.go`               | Advisory lock wrapper + typed lock errors.                       |
| `internal/store/json_store.go`         | Wire lock into `Save` / exported helpers as per Task 3 decision. |
| `cmd/root.go` (and/or `cmd/config.go`) | Help text; error mapping for lock contention.                    |
| `README.md`                            | User-facing concurrent-instance policy.                          |


[Source: `architecture.md` — Complete Project Directory Structure — `lock.go` beside `json_store.go`.]

### Testing requirements

- **Table-driven** tests; **no** real terminal required for **store** package tests [Source: `_bmad-output/project-context.md`].  
- Focus: **contention** (second acquirer fails), **unlock** ordering, **no** regression on `Load`/`Save` from Story 1.4.

### Previous story intelligence

- `**store.Load` / `store.Save`**, `SchemaVersionError`, atomic **temp → sync → rename** in `internal/store/json_store.go` [Source: `1-4-json-task-store-with-atomic-save-and-schema-validation.md` — Dev Agent Record].  
- `**todo config --check-store`** loads store when file exists — align lock policy so this does not **deadlock** with a long-running locked process (document: e.g. exclusive lock may block or fail quickly depending on `TryLock` vs `Lock`; **prefer non-blocking try** for CLI responsiveness where AC requires **clear failure** not hang).  
- **Code review fixes from 1.4:** `Stat` edge cases, marshal error wrapping — preserve when touching `json_store.go`.

### Git intelligence summary

- No meaningful git history observed in workspace for this module; rely on Story 1.4 **File List** and current tree.

### Latest tech information

- `**gofrs/flock` v0.13.0+:** Windows advisory locking via `LockFileEx`; use same lock file path from both processes [Source: upstream README / pkg.go.dev].  
- Prefer **non-blocking** `TryLock` for **second instance** behavior so the user gets an **immediate** error rather than indefinite wait (matches AC **clear stderr + non-zero exit**).

### Project context reference

- **Windows** CLI; **file-backed** storage; tests target **business/persistence** semantics [Source: `_bmad-output/project-context.md`].

### Implementation note (Task 3 policy)

- `**Load`:** non-blocking `**TrySharedLock`** for reads (multiple readers OK).  
- `**Save`:** non-blocking `**TryExclusiveLock`** for writes.  
- Lock file: `**LockFilePath(storePath)`** = `storePath + ".lock"`.

## Dev Agent Record

### Agent Model Used

Cursor agent (Composer)

### Debug Log References

### Completion Notes List

- Added `github.com/gofrs/flock` v0.13.0; `internal/store/lock.go` (`TryExclusiveLock`, `TrySharedLock`, `ErrStoreLocked`, `LockFilePath`).  
- `Load`/`Save` wrap I/O with shared/exclusive advisory locks; `config --check-store` maps `ErrStoreLocked` to stderr + exit 1.  
- Docs: `internal/store/doc.go`, `README.md`, `cmd/root.go` Long; tests `internal/store/lock_test.go`, `cmd/root_test.go` (locked check-store + help contains “lock”).  
- `go test ./...`, `go vet ./...` pass.

### File List

- `go.mod`
- `go.sum`
- `internal/store/lock.go`
- `internal/store/lock_test.go`
- `internal/store/json_store.go`
- `internal/store/doc.go`
- `cmd/config.go`
- `cmd/root.go`
- `cmd/root_test.go`
- `README.md`
- `_bmad-output/implementation-artifacts/sprint-status.yaml`
- `_bmad-output/implementation-artifacts/1-5-exclusive-store-lock-and-documented-multi-instance-behavior.md`

---

## Change Log

- **2026-04-19:** Story created (`bmad-create-story` / CS); first **backlog** story in `sprint-status.yaml` at creation time; status **ready-for-dev**.
- **2026-04-19:** Implemented (`bmad-dev-story` / DS): flock, Load/Save integration, cmd/README/help, tests; status **review**.