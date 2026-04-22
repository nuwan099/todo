# Story 1.6: Periodic autosave loop

Status: done

## Story

As a **solo user**,
I want **the app to save on a timer according to config**, not only when I quit,
so that **unexpected closes lose less work (FR14; NFR-P2)**.

[Source: `_bmad-output/planning-artifacts/epics.md` — Story 1.6; `architecture.md` — persistence / NFR-P2; `README.md` — config key `autosave_interval_seconds`]

## Acceptance Criteria

1. **Given** a **long-running** `todo` process that has **loaded** the task store from configured `storage.path` and read `autosave_interval_seconds` from config
  **When** the configured interval elapses **and** there are **unsaved in-memory changes** relative to the last successful disk write  
   **Then** a save occurs using the **same atomic write path** as Story 1.4 (`internal/store.Save` — temp → sync → rename, exclusive lock as in Story 1.5) [Source: epics.md — Story 1.6; Story 1.4/1.5 Dev Agent Records].
2. **Given** the same process
  **When** the interval elapses **and** there are **no** unsaved changes  
   **Then** **no** unnecessary write occurs (avoid redundant disk I/O when the in-memory model matches last persisted state) [Source: NFR-P2 spirit — predictable, bounded work].
3. **Given** `autosave_interval_seconds == 0` (already valid in `config.Config.Validate`)
  **When** the long-running entry point runs  
   **Then** periodic autosave is **disabled** (no background ticker firing saves, or equivalent documented no-op) [Source: `internal/config/config_test.go` — `0` allowed; `README.md` — documents 0 = disabled].
4. **Given** a periodic save runs
  **When** the save duration would violate **NFR-P2** (interactive freeze **> 500 ms** at P95 under stated assumptions)  
   **Then** either the implementation keeps saves **bounded** for typical store sizes **or** the product **documents** when longer pauses can occur and why [Source: `epics.md` — NFR-P2; `architecture.md` — Performance].
5. **Given** current one-shot subcommands (`version`, `config`, …)
  **When** users rely only on short-lived commands  
   **Then** behavior stays **unchanged** unless explicitly documented; **periodic** saves are delivered through a **single owning layer** (Additional Requirements — “Periodic save loop: single owning layer… documented in README/help”) [Source: `epics.md` — Additional Requirements].

## Tasks / Subtasks

- **Task 1 — Product shape** (AC: #5)  
  - Choose and implement **one** long-running entry point (e.g. `cobra-cli add watch` → `cmd/watch.go`) so a process can stay alive with loaded config + store — **plain `todo` with no args** stays usage/help as today.  
  - Document the command in `**README.md`** and **root or command `Long` help**: purpose, `autosave_interval_seconds`, `0` = off, SIGINT/Ctrl+C to exit, interaction with lock file (`<storage.path>.lock`).  
  - Update `**README.md`** line that currently says autosave is “until that feature exists” — replace with accurate behavior.
- **Task 2 — Owning layer for the loop** (AC: #1–#3, #5)  
  - Add a small module under `internal/` (e.g. `internal/autosave` or documented package in `internal/store`) that owns `**time.Ticker`** / `**time.NewTimer`** + **context cancel** on shutdown.  
  - **Do not** duplicate atomic save logic — call `**store.Save`** only.  
  - **Dirty tracking:** after initial load, consider the in-memory task list “clean” vs last successful `Save`; any mutation path must mark dirty (for Story 1.6, if no user mutation exists yet, expose **test-only** or **package-level** hooks **only** if needed — prefer **comparing** serialized fingerprint / `MarshalTaskJSON` aggregate vs last saved bytes in **tests** to prove “no save when clean”).
- **Task 3 — Wire config** (AC: #1, #3)  
  - Resolve config via existing `**config.Load`** + `--config` pattern used elsewhere (`cmd/config.go` as reference).  
  - Pass `**AutosaveIntervalSeconds`** into the loop; `**0**` ⇒ do not start ticker (or no-op).
- **Task 4 — Concurrency & shutdown** (AC: #1, #2)  
  - On shutdown (signal / context cancel), **stop ticker**, wait for in-flight save to finish, **release** resources — **no** leaked goroutines in normal paths.  
  - **Lock:** `Save` already acquires exclusive lock per call — do **not** hold locks between ticks; avoid overlapping saves (mutex or “saving” flag).
- **Task 5 — NFR-P2** (AC: #4)  
  - For expected MVP store sizes, saves should stay **< 500 ms**; if documenting longer cases, add **one** clear paragraph in README or command help (align with epics NFR-P2).
- **Task 6 — Tests** (AC: #1–#3)  
  - **Unit tests** for the autosave runner using `**t.TempDir()`**, real `**store.Save`**, short intervals, and **context** cancellation — assert save count / file mtime / content only when dirty.  
  - `**go test ./...`** and `**go vet ./...`** pass before marking done [Source: `bmad-agent-dev` — Principles].
- **Task 7 — Story file maintenance**  
  - Fill **Dev Agent Record** (File List, Completion Notes) when implementing via `bmad-dev-story`.

### Review Findings

- [Review][Patch] Help `Long` implied the advisory lock was held for the entire `watch` session — fixed: clarify lock scope is per save only [`cmd/watch.go`].
- [Review][Defer] `todo watch` does not call `autosave.Runner.ReplaceTasks`; nothing marks dirty in production until Epic 2 (or another story) wires mutations into the runner—expected per Dev Notes; live FR14 “timer + save” becomes meaningful then.
- [Review][Defer] No best-effort `Save` on Ctrl+C when dirty—possible window of loss between last tick and exit; revisit if in-memory edits ship before the next autosave tick.

## Dev Notes

### Epic / product context

- **FR14** — periodic saves not only on exit. Current CLI is **one-shot**; this story introduces a **documented long-running command** so a timer can run (architecture: “single owning layer”).  
- **Downstream:** Epic 2 mutations should mark the same dirty state / call the same persistence path — design APIs so Epic 2 does not bypass autosave semantics where product requires it.

### Architecture compliance (must follow)


| Topic           | Rule                                                                                                                                                                                                      |
| --------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Boundaries**  | `**internal/store`:** persistence + locks — no `fmt.Print` to users. `**cmd`:** user I/O. New loop logic in `**internal/`**, not in `cmd` beyond wiring [Source: `architecture.md` — Structure Patterns]. |
| **Atomic save** | All writes through `**store.Save`** — same as Story 1.4 [Source: Story 1.4].                                                                                                                              |
| **Config**      | `**autosave_interval_seconds`** snake_case TOML [Source: `architecture.md` — Naming].                                                                                                                     |
| **NFR-P2**      | Bounded pause or documented [Source: `epics.md` — NFR-P2].                                                                                                                                                |


### Library / framework requirements


| Dependency           | Note                                                                                              |
| -------------------- | ------------------------------------------------------------------------------------------------- |
| **Standard library** | Prefer `**time`**, `**context`**, `**os/signal**` (or equivalent) — no new deps unless justified. |
| **Existing**         | `**github.com/spf13/cobra`**, `**internal/config`**, `**internal/store**`, `**internal/domain**`. |


### File structure requirements


| Path                                         | Purpose                                                                 |
| -------------------------------------------- | ----------------------------------------------------------------------- |
| `cmd/watch.go` (or chosen name)              | Cobra command: load config, load store, start/stop loop, graceful exit. |
| `internal/autosave/*.go` (or chosen package) | Ticker loop, dirty state, calls `store.Save`.                           |
| `README.md`                                  | Autosave behavior, `0` = disabled, long-running command name.           |


### Testing requirements

- Table-driven tests; **no** real terminal required for `**internal/autosave`** unit tests [Source: `_bmad-output/project-context.md`].  
- Prove **no save** when clean and **save** when dirty after simulated change.

### Previous story intelligence

- `**store.Load` / `store.Save`**, shared/exclusive locks, `**LockFilePath`**, `**ErrStoreLocked**` — Story 1.5 [Source: `1-5-exclusive-store-lock-and-documented-multi-instance-behavior.md`].  
- **Review defer:** transactional `**Load` → modify → `Save`** may need `**SaveLocked`** later — autosave calls `**Save**` standalone; if double-lock becomes an issue when Epic 2 wraps transactions, revisit deferred item from Story 1.5.  
- `**Save**` validates path before lock — preserve ordering.  
- `**config --check-store**` / read paths use shared lock — long-running **writer** process will contend; document that **watch + second CLI** may hit lock errors (expected).

### Git intelligence summary

- No meaningful git history in workspace for this module; rely on Story 1.5 **File List** and current tree.

### Latest tech information

- `**time.Ticker`:** stop with `**Stop()`** on shutdown; drain channel if required by Go version semantics [Source: Go `time` package docs].  
- **Windows:** signal handling typically **Ctrl+C** → `**os.Interrupt`** — document behavior.

### Project context reference

- **Windows** CLI; **file-backed** storage; tests focus on **business/persistence** semantics [Source: `_bmad-output/project-context.md`].

### UX note

- **UX-DR5 / UX spec:** autosave is **not** a noisy banner every N seconds — **silent** success on periodic save; surface errors on **stderr** only if save fails (align with Story 1.7 for error polish).

## Dev Agent Record

### Agent Model Used

Cursor agent (Composer)

### Debug Log References

### Completion Notes List

- Added `internal/autosave` (`Runner`, `NewRunner`, `ReplaceTasks`, `Run`) — ticker + `store.Save`, dirty gating, `interval<=0` waits on ctx only.
- Added `cmd/watch` — `config.Load`, `store.Load`, `signal.NotifyContext` (Ctrl+C), stdout status line; stderr on load/config/save errors; clean exit on interrupt.
- README: `watch` usage, autosave `0` semantics, removed “until feature exists” wording; `TestRootHelp` asserts `watch` in help.
- Code review (CR): clarified `watch` help lock scope; deferrals for Epic 2 dirty integration and optional shutdown flush.

### File List

- `internal/autosave/doc.go`
- `internal/autosave/runner.go`
- `internal/autosave/runner_test.go`
- `cmd/watch.go`
- `cmd/root_test.go`
- `README.md`
- `_bmad-output/implementation-artifacts/sprint-status.yaml`
- `_bmad-output/implementation-artifacts/1-6-periodic-autosave-loop.md`
- `_bmad-output/implementation-artifacts/deferred-work.md` (review deferrals)

---

## Change Log

- **2026-04-20:** Story created (`bmad-create-story` / CS); target **first backlog** story in `sprint-status.yaml` at creation time; status **ready-for-dev**.
- **2026-04-20:** Implemented (`bmad-dev-story` / DS): `watch` + `internal/autosave`, tests, README/help; status **review**.
- **2026-04-20:** Code review (`bmad-code-review` / CR): help wording patch applied; deferrals recorded; status **done**.