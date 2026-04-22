# Story 5.4: Destructive bulk operation with confirmation

Status: done



## Story

As a **solo user**,
I want **to be prompted before a command that deletes or wipes a large portion of tasks**,
so that **I do not accidentally erase my list (FR17; UX-DR9)**.

[Source: `_bmad-output/planning-artifacts/epics.md` — Epic 5 / Story 5.4; `prd.md` — FR17; `ux-design-specification.md` — UX-DR9 destructive prompt; `_bmad-output/project-context.md`]

## Acceptance Criteria

1. **Given** a destructive command that removes **all** tasks from the store (single canonical verb — see Tasks; epics allow e.g. **purge** / **clear all** — pick **one** name and document it)
  **When** the user runs it **interactively** (stdin is a TTY and policy does not bypass confirmation)  
   **Then** the CLI prints a **confirmation prompt** whose **safe default is No** (typing Enter or `n` / `N` **must not** execute the wipe)  
   **And** only explicit **yes** (define accepted tokens, e.g. `y` / `yes` case-insensitive) proceeds to **save** an empty task list via existing **atomic** `internal/store` path.
2. **Given** the same command
  **When** stdin is **not** a TTY **or** non-interactive policy applies (document the exact rule: e.g. **no TTY** ⇒ cannot prompt)  
   **Then** the command **fails closed** (stderr + non-zero exit) **unless** the user passes an explicit `**--force`** (or equivalent **one** documented flag) — **no** silent wipe.
3. **Given** successful wipe after confirmation or `--force`
  **When** save completes  
   **Then** **stdout** emits a **short past-tense** success line (align tone with `add` / `done`; Story 5.5 will unify further — do not invent divergent prose patterns)  
   **And** exit code is **0**; failures (**IO**, **lock**, **config**) use **stderr** + **non-zero** per Story 5.2.
4. **Given** discoverability
  **When** the user runs `**todo <verb> --help`** and root `**todo --help**`  
   **Then** help states **risk** (irreversible loss of **all** tasks), **confirmation** behavior, `**--force`** / non-interactive policy, and **recovery** pointers (e.g. mention **backup / `.bak`** if implemented; else point to **config path** + **manual file restore** from OS backups per README tone).
5. **Given** test and quality bar
  **When** `go test ./...` and `go vet ./...` run  
   **Then** they pass  
   **And** tests cover: **declined** confirmation (no file change); **accepted** confirmation (empty store); **non-interactive without `--force`** (error); `**--force**` path (empty store); use **temp dirs** and existing `**internal/store`** / `**cmd` test harness** patterns (`resetRootCmdForTest`, config injection as in `cmd/add_test.go` / `cmd/done_test.go`).

## Tasks / Subtasks

- **Task 1 — Command surface** (AC: #4)  
  - Add `**cmd/<verb>.go`** (e.g. `purge.go` if verb is `purge`) with Cobra `Use`/`Short`/`Long`/`Example`; `**SilenceErrors: true**`, `**SilenceUsage: true**` to match other mutators.  
  - Add `**--force**` (bool) — document that it **skips** the interactive prompt and is **required** for non-TTY runs.  
  - Register the command in `**init()`** and update `**cmd/root.go**` root `**Long**` “Commands:” list + ordering: **destructive** must **not** read as primary (UX spec — place after core verbs; no “happy path” examples that look like daily use).
- **Task 2 — Confirmation + gating** (AC: #1–#2)  
  - Detect **interactive** vs **non-interactive** using `**golang.org/x/term`** (already in `go.mod`) e.g. `term.IsTerminal(int(os.Stdin.Fd()))` — align with project’s TTY detection style in `internal/format` if a helper exists; **don’t** duplicate column logic in `cmd`.  
  - Implement prompt: **default N**; read line from `**cmd.InOrStdin()`** (Cobra) so tests can inject `**bytes.NewBuffer**`.  
  - If not interactive and not `--force` → **stderr** message explaining **why** (no TTY / use `--force`) + **non-zero** exit.
- **Task 3 — Store mutation** (AC: #3)  
  - **Load** → replace with **empty slice** → `**store.Save`** on resolved `**storage.path**` (same **lock** + atomic write as `**done`**). Reuse `**resolveConfigPath**`, `**config.Load**`, `**formatStoreLoadError**`, `**formatStoreSaveError**` from existing commands — **no** bypass of `**internal/store`**.  
  - **Idempotency:** If store already has **zero** tasks, define one behavior in help (success no-op vs “nothing to purge”) and test it.
- **Task 4 — Completion + docs alignment** (AC: #4)  
  - Extend `**cmd/completion_test.go`** (or equivalent) so generated completion includes the **new subcommand** string and `**--force`** if the generator emits it — **same** pattern as Story 5.3 substring checks.  
  - `**README.md`**: one short subsection on **destructive** command + **safety** (if not already present).
- **Task 5 — Tests** (AC: #5)  
  - Add `**cmd/<verb>_test.go`** mirroring `**cmd/done_test.go**` patterns: temp config, temp store JSON with tasks, assert **task count** before/after via `**store.Load`** or file inspection.  
  - Update **Dev Agent Record** (File List, notes).

## Dev Notes

### Product / UX

- **FR17:** Confirm destructive bulk-delete / wipe before effect.  
- **UX-DR9:** Interactive confirmation (**y/N** default safe); non-interactive policy **fail closed** or `**--force`** — **this story implements** that policy and documents it.  
- **UX destructive tier:** Help ordering — destructive verbs **after** primary/secondary; no cheerful examples that look like daily workflow (`ux-design-specification.md` — Destructive row).

### Architecture compliance


| Topic           | Rule                                                                                                                                                                                                                     |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **Boundaries**  | `**cmd/`** only orchestrates; `**internal/domain**` may hold **pure** helpers if needed (e.g. “clear all” as slice replace — trivial); **all disk writes** via `**internal/store`**.                                     |
| **Streams**     | Prompt may use **stderr** for the question line if that keeps **stdout** clean for scripts on success-only paths — **pick one** convention and document; **errors** → **stderr**; success line → **stdout** [Story 5.2]. |
| **Concurrency** | Same **exclusive lock** behavior as `**done`**; on `**ErrStoreLocked**`, surface like other commands.                                                                                                                    |
| **Atomicity**   | `**store.Save`** only — preserves temp → sync → rename invariant.                                                                                                                                                        |


### Library / framework requirements


| Dependency                 | Version / note                                                    |
| -------------------------- | ----------------------------------------------------------------- |
| **github.com/spf13/cobra** | **v1.10.2** (`go.mod`) — `RunE`, persistent `--config` from root. |
| **golang.org/x/term**      | **v0.42.0** — TTY detection for interactive gate.                 |


### File structure requirements


| Path                     | Action                                                                     |
| ------------------------ | -------------------------------------------------------------------------- |
| `cmd/<verb>.go`          | **Add** — destructive command + `--force`.                                 |
| `cmd/<verb>_test.go`     | **Add** — confirmation + force + idempotency cases.                        |
| `cmd/root.go`            | **Edit** — root `Long` command list + destructive ordering note if needed. |
| `cmd/completion_test.go` | **Edit** — assert new subcommand / flag substrings.                        |
| `README.md`              | **Edit** — safety blurb (minimal).                                         |


### Testing requirements

- Reuse `**resetRootCmdForTest`** / stdin redirection patterns from existing `**cmd/*_test.go**`.  
- Prefer **table-driven** tests for **yes/no/empty** prompt parsing.  
- Ensure **no** test leaves real `**UserConfigDir`** side effects — always **temp** dirs.

### Previous story intelligence

- **5.3** (`5-3-powershell-tab-completion-for-subcommands-and-key-flags.md`): Root `**Long`** and `**completion**` tests must stay **aligned** — add the new verb to `**completion`** substring tests and root command list.  
- **5.2** (`5-2-consistent-exit-codes-and-stream-routing-across-all-commands.md`): `**SilenceErrors`** / controlled stderr; **no** usage spam on user mistakes.  
- **5.1**: Hierarchical help — leaf `**Long`** must include **examples** and **paths** where relevant; destructive **risk** callout.

### Git intelligence summary

- Git history unavailable in this workspace session — rely on `**cmd/*.go`**, `**internal/store**`, and `**go.mod**`.

### Latest tech information

- **Go 1.26** (`go.mod`).  
- **Cobra:** Use `**cmd.InOrStdin()`** / `**cmd.ErrOrStderr()**` for testable I/O; avoid hard-coded `**os.Stdin**` in RunE if Cobra provides injected streams.

### Project context reference

- Windows CLI; stdin/stdout behavior must remain script-safe when **non-interactive** `[_bmad-output/project-context.md](../project-context.md)`.

### References

- `epics.md` — Epic 5, Story 5.4 (~lines 501–515).  
- `prd.md` — FR17.  
- `ux-design-specification.md` — UX-DR9, destructive confirmation component (~~531–534), destructive tier table (~~576–580).  
- `architecture.md` — § FR16–FR17 mapping; § Implementation Patterns (store-only writes); § `cmd/` thin wiring.  
- `internal/store/json_store.go` — `**Load`**, `**Save**`.  
- `cmd/done.go`, `cmd/add.go` — mutation + error formatting patterns.

## Dev Agent Record

### Agent Model Used

Composer (DS / Cursor agent)

### Debug Log References

### Completion Notes List

- Implemented `**purge**` verb with `**--force**`, `term`-based TTY detection, overridable `**stdinInteractive**` for tests, confirmation on **stderr**, success via `**WritePurgeSuccess`**; empty store → `**WritePurgeEmpty**` (`No tasks to purge.`) without save.
- `**go test ./...**` and `**go vet ./...**` pass.
- **Code review (CR):** clean pass — story marked **done** (2026-04-20).

### File List

- `cmd/purge.go` (new)
- `cmd/purge_test.go` (new)
- `cmd/mutation_feedback.go` (shared success writers; `WritePurge`* used by purge)
- `cmd/root.go`
- `cmd/root_test.go`
- `cmd/completion_test.go`
- `README.md`
- `_bmad-output/implementation-artifacts/5-4-destructive-bulk-operation-with-confirmation.md`
- `_bmad-output/implementation-artifacts/sprint-status.yaml`

## Change Log

- 2026-04-20: Story created (ready-for-dev) — context for destructive purge with confirmation and `--force`.
- 2026-04-20: Implementation complete — `purge` command, tests, README, sprint → **review**.
- 2026-04-20: Code review — no patch items; sprint → **done**.