# Story 5.1: Hierarchical help with examples and file locations

Status: done

## Story

As a **solo user**,
I want `**--help` at root and on subcommands with examples and where config/data live**,
so that **I can learn the tool without hunting the README (FR20; UX-DR6)**.

[Source: `_bmad-output/planning-artifacts/epics.md` — Epic 5 / Story 5.1; `prd.md` — FR20; `ux-design-specification.md` — UX-DR6; `_bmad-output/project-context.md`]

## Acceptance Criteria

1. **Given** any implemented command
  **When** the user passes `**--help`** or invokes Cobra `**help`**  
   **Then** help shows **purpose**, **flags**, and **copy-pastable examples** for `**add`**, `**list`**, `**done**`, `**completed**` (leaf commands).
2. **Given** help text for list-oriented commands
  **When** it references task table output  
   **Then** vocabulary matches on-screen labels: `**OVERDUE`**, `**OPEN`**, column names ID, STATUS, CREATED, DUE, SUMMARY, and the default-list affordance pattern `**[ ] todo done <id>**` (aligned with `internal/format` — see Dev Notes).
3. **Given** runtime path resolution
  **When** help documents config and data locations  
   **Then** descriptions match `**resolveConfigPath`** / `**config.DefaultConfigPath()`** (default: `**UserConfigDir()/todo/config.toml`**) and `**storage.path`** from the loaded TOML (task JSON file), including that the lock file lives beside the store as `**<storage.path>.lock**` (same mental model as root help today).
4. **Given** root `**todo --help`**
  **When** the user reads it  
   **Then** it lists **all** shipped verbs (`**add`**, `**list`**, `**done**`, `**completed**`, `**config**`, `**watch**`, `**version**`) with short intent — **not** placeholder text like “subcommands will be added later”.
5. **Given** automated checks
  **When** `**go test ./...`** and `**go vet ./...`** run  
   **Then** they **pass**  
   **And** tests assert help strings (substring or structured checks) so regressions in examples or vocabulary are caught.

## Tasks / Subtasks

- **Task 1 — Root help: verbs + paths** (AC: #3, #4)  
  - Edit `**cmd/root.go`**: replace outdated `**Long`** with accurate overview: command name `**todo**`, list of subcommands with one-line purpose, default config file path formula (`**os.UserConfigDir()**` + `**todo/config.toml**`), note `**--config**` override, pointer to `**todo config**` for resolved paths after load.  
  - Keep / tighten **multi-instance / lock** paragraph so it stays consistent with store path + `**.lock`** naming.
- **Task 2 — Leaf commands: examples + vocabulary** (AC: #1, #2)  
  - `**cmd/add.go`**: add `**Example`** (Cobra) and/or extend `**Long**` with copy-pastable invocations using `**format.DefaultListEmptyAddExample**` or parallel phrasing; ensure **RFC 3339** example matches existing tests / flag help.  
  - `**cmd/list.go`**: add examples for default `**list`**; explicitly name STATUS values `**OPEN**` / `**OVERDUE**` per `**format.DefaultListStatusOpen**` / `**DefaultListStatusOverdue**`.  
  - `**cmd/done.go**`: add minimal example `**todo done <id>**`; cross-reference affordance text already in `**Long**`.  
  - `**cmd/completed.go**`: add example `**todo completed**`; align column wording with `**list**` (**ID**, **STATUS**, third column `**[ ]`** header in list vs completed `**DONE`** row — describe without contradicting implemented `**RenderCompletedList`**).
- **Task 3 — Supporting commands: help polish** (AC: #1, #4)  
  - `**cmd/config.go`**: add `**Short`**-quality `**Long**` explaining `**config**`, `**--check-store**`, and that stdout lines `**config_file:` / `storage.path:**` echo resolved paths (implementation truth).  
  - `**cmd/watch.go**` / `**cmd/version.go**` (if present): ensure `**--help**` is not empty or misleading; cross-link to config path where relevant.
- **Task 4 — Optional: single source for labels** (AC: #2)  
  - Skipped new package; tests assert `**format`** constants in help output where needed.
- **Task 5 — Tests** (AC: #5)  
  - Extend `**cmd/root_test.go`**: assert new root `**Long`** mentions `**completed**`, default config path pattern or `**UserConfigDir**`, and key verbs.  
  - Add or extend per-command tests (patterns from `**cmd/add_test.go**` `TestAdd_HelpFlag_*`, `**cmd/list_test.go**`) for `**OVERDUE**`, `**OPEN**`, and example substrings on `**--help**`.  
  - `**resetAllHelpFlagsForTest**` in `**cmd/root_test.go**` so `**--help**` subcommand tests do not leave Cobra help flags stuck for subsequent `**Execute**` calls.
- **Task 6 — Hygiene** (process)  
  - Mark tasks `**[x]`** when done; update **File List**; keep `**go test ./...`** green before review.

## Dev Notes

### Product / UX

- **UX-DR6:** hierarchical help; **copy-pastable** examples on **leaf** commands; global help lists verbs; config + data paths use same vocabulary as labels (**OVERDUE**, headers).  
- **FR20:** help covers commands, options, **config location** — implementation already resolves via `**resolveConfigPath`** / `**config.Load`**.

### Architecture compliance


| Topic                   | Rule                                                                                                                    |
| ----------------------- | ----------------------------------------------------------------------------------------------------------------------- |
| **Boundaries**          | `**cmd/*`**: Cobra strings + tests only; **no** business logic in help builders.                                        |
| **Formatter ownership** | Table column semantics stay in `**internal/format`**; help **references** the same words.                               |
| **Streams**             | `**--help`** is **stdout** (Cobra default); do not move usage to stderr in this story (exit-code hardening is **5.2**). |


### Library / framework requirements


| Dependency      | Note                                                                                                                                                   |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **spf13/cobra** | Use `**Example`** field on `**cobra.Command`** where it improves copy-paste; `**Long`** for narrative + fenced examples if `**Example`** is too short. |
| **No new deps** | Prefer stdlib + existing module layout.                                                                                                                |


### File structure requirements


| Path                                                           | Action                                            |
| -------------------------------------------------------------- | ------------------------------------------------- |
| `cmd/root.go`                                                  | **Edit** — root `**Long`**, possibly `**Short`**. |
| `cmd/add.go`, `cmd/list.go`, `cmd/done.go`, `cmd/completed.go` | **Edit** — `**Example`** / `**Long`**.            |
| `cmd/config.go`, `cmd/watch.go`, `cmd/version.go`              | **Edit** — help text as needed.                   |
| `internal/format/table.go` (or small new file)                 | **Optional** — shared label constants for help.   |
| `cmd/*_test.go`                                                | **Edit** — help assertions.                       |


### Testing requirements

- Follow existing `**resetRootCmdForTest`** / buffer capture patterns.  
- Avoid brittle full-string golden files unless the team already uses them; prefer **required substrings** (command name, `**OVERDUE`**, example fragments).

### Previous story intelligence

- **Story 4.1** (`4-1-completed-only-list-command.md`): `**completed`** help was intentionally light — **5.1** is the epic where `**Long`/`Example`** are completed without duplicating formatter internals.  
- `**cmd/root_test.go`** already asserts `**lock`**, `**conflict`**, `**add**`, `**list**`, `**watch**` — update expectations when root text changes.  
- `**internal/format/empty_default_list.go**`: `**DefaultListEmptyAddExample**` — reuse for consistency between empty-state and `**add**` examples.

### Git intelligence summary

- No reliable git history in workspace — follow `**cmd/*_test.go**` patterns only.

### Latest tech information

- **Cobra:** `Command.Example` is printed after `**Long`** in standard help; verify layout with `**todo <cmd> --help`** once.

### Project context reference

- Windows CLI; UTF-8; quote rules for PowerShell in `**add`** help already partially documented [`_bmad-output/project-context.md`].

### References

- `epics.md` — Epic 5, Story 5.1 (~lines 447–467).  
- `ux-design-specification.md` — UX-DR6 (help surface).  
- `architecture.md` — Cobra layout, `**cmd/`** thin handlers.  
- `internal/format/table.go` — `**DefaultListStatusOpen**`, `**DefaultListStatusOverdue**`, affordance helper.  
- `cmd/config.go` — `**resolveConfigPath**`, `**config.DefaultConfigPath**`.

## Dev Agent Record

### Agent Model Used

Composer (Cursor agent)

### Debug Log References

### Completion Notes List

- Implemented hierarchical `**Long**` / `**Example**` on root and subcommands; documented `**UserConfigDir`/todo/config.toml**, `**storage.path`**, lock file, and `**todo config`** for resolved paths.
- Added `**resetAllHelpFlagsForTest**` so help subtests do not poison global Cobra state (Windows test order).
- `**go test ./...**` and `**go vet ./...**` pass.

### Review Findings

- [Review][Patch] `TestRootHelp_PrintsUsageToStdout` missing assertion for `"done"` [`cmd/root_test.go:95`] — AC #4 requires root help to list all shipped verbs including `done`; the help text is correct but the test won't catch a regression if `done` is accidentally dropped from the Long text. Add `"done"` to the assertion slice.
- [Review][Patch] `TestList_Help_MentionsViews` does not assert affordance substring `"[ ] todo done"` [`cmd/list_test.go:488`] — AC #2 requires the affordance pattern to appear in list help; the content is correct but a future regression would not be caught. Add `"[ ] todo done"` to the assertion slice.
- [Review][Defer] `list.go` Long uses "third column" instead of column name `[ ]` [`cmd/list.go:22`] — deferred, pre-existing style choice; `[ ]` appears in the affordance clause later in the same Long text; AC #2 is satisfied
- [Review][Defer] `version.go` Long contains "when supported by the CLI framework" unnecessary hedge [`cmd/version.go:13`] — deferred, cosmetic; Cobra always adds `--version` when `Version` is set, but the statement is technically true

### File List

- `cmd/root.go` — root help: verbs, config/store paths, lock behavior  
- `cmd/add.go`, `cmd/list.go`, `cmd/done.go`, `cmd/completed.go` — examples + vocabulary  
- `cmd/config.go`, `cmd/watch.go`, `cmd/version.go` — help text  
- `cmd/root_test.go`, `cmd/add_test.go`, `cmd/list_test.go`, `cmd/done_test.go`, `cmd/completed_test.go` — help assertions + help flag reset  
- `_bmad-output/implementation-artifacts/sprint-status.yaml` — story → review  
- `_bmad-output/implementation-artifacts/5-1-hierarchical-help-with-examples-and-file-locations.md` — this file