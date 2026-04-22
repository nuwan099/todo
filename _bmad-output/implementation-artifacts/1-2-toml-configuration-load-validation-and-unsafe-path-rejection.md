# Story 1.2: TOML configuration load, validation, and unsafe-path rejection

Status: done

Completion note: Ultimate context engine analysis completed — comprehensive developer guide created.

## Story

As a **solo user**,
I want **operational settings from a TOML config file (e.g. storage path, autosave interval)**,
so that **I can control where data lives and how often it saves without recompiling (FR18, FR19; NFR-S2)**.

[Source: _bmad-output/planning-artifacts/epics.md — Story 1.2; FR18, FR19; NFR-S2]

## Acceptance Criteria

1. **Given** a config file path resolved per product rules (defaults documented in this story and in `README.md`)
  **When** the file is **missing**, or **invalid TOML**, or contains **unsafe/invalid paths** per **Documented path rules** below  
   **Then** the app writes a **clear message to stderr**, exits **non-zero**, and **does not** silently fall back as if config were valid (**FR19**)  
   **And** **no task data** is read or written as a side effect of a failed config load.
2. **Given** a **valid** TOML file that passes validation
  **When** the app loads configuration for a command that requires it  
   **Then** values load into a **typed struct** with **snake_case** field names / mapstructure keys matching [Source: _bmad-output/planning-artifacts/architecture.md — Naming Patterns — TOML config keys].
3. **CLI contract:** `**todo --help`**, `**todo help`**, and `**todo version**` continue to exit **0** and print to **stdout** **without** requiring a config file on disk (preserves Story 1.1 behavior and normal CLI expectations). Any other root invocation that implies “run the app with operational settings” must load and validate config as specified in **Tasks**.

[Source: _bmad-output/planning-artifacts/epics.md — Story 1.2 AC; architecture — API & Communication Patterns; Story 1.1 Dev Agent Record]

## Documented path rules (NFR-S2 — implement exactly; refine messages only)

Apply to `**storage.path`** (task store file path) after TOML parse and string trim:


| Rule                    | Reject with non-zero exit + stderr if                                                                                                                                                                                                                                                                                      |
| ----------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Non-empty**           | Path is empty or only whitespace.                                                                                                                                                                                                                                                                                          |
| **Clean**               | `filepath.Clean` does not change the meaning of user intent in a way that indicates `..` tricks; **reject** if the cleaned path still contains `..` as a segment **or** if the raw input contains `..` outside a safe pattern (defense in depth). Minimum bar: reject raw paths containing `\..` or `/..` or leading `..`. |
| **Rooted**              | On Windows, path must be **absolute**: either a drive path like `C:\...` or a UNC path `\\server\share\...`. **Reject** pure relative paths like `tasks.json` or `data\tasks.json` unless the product explicitly resolves them — **for MVP of this story, require absolute paths** so behavior is unambiguous.             |
| **Drive / root sanity** | Reject obvious nonsense: empty drive, or paths that are only `\` or `/` with no file component.                                                                                                                                                                                                                            |


**Config file path** (where TOML lives): resolved via `**--config`** flag or a **single documented default** under the user config directory (see Tasks). Validate the **config file’s own path** is absolute the same way if it is user-supplied or constructed from components.

[Source: _bmad-output/planning-artifacts/architecture.md — Authentication & Security — Path safety; prd.md — NFR-S2]

## Tasks / Subtasks

- **Task 1 — Dependencies and package skeleton** (AC: #2, #3)
  - Add `**github.com/spf13/viper`** at **v1.21.0** (or compatible patch; record in `go.mod`) and any minimal direct deps `go mod tidy` pulls [Source: _bmad-output/planning-artifacts/architecture.md — Core Architectural Decisions — Data Architecture].
  - Implement `**internal/config`** package: exported `**Config`** struct, `**Load(opts)`** / `**Validate()`** style API that returns `**error**` only (no `fmt.Print` in `internal/config`) [Source: architecture — Structure Patterns — `internal/config`].
  - Define **snake_case** TOML keys with matching struct tags / mapstructure: minimum fields for this epic — e.g. `**[storage]`** `path = "..."` and `**autosave_interval_seconds`** (integer ≥ 1 or 0 = disabled if you document; **reject negative**) [Source: architecture — Naming Patterns; epics — Story 1.6 prerequisite].
- **Task 2 — Path resolution: default + `--config`** (AC: #1, #3)
  - Add **persistent** root flag `**--config`** (long form kebab-case) pointing to the TOML file [Source: architecture — Naming Patterns — Flags].
  - **Default config path** when `--config` is omitted: `**os.UserConfigDir()`** + app subdir + `config.toml` (e.g. `filepath.Join(cfgDir, "todo", "config.toml")`) — document exact string in `**README.md`** and in story **File List** after implementation [Source: architecture — File Structure Patterns — Configuration Files].
  - Implement **“requires config”** gating: `**PersistentPreRunE`** (or equivalent) on `**rootCmd`** that **skips** loading when command is `**help`**, `**version`**, or when `**--help**` is in effect — detect via Cobra APIs so tests stay stable [Source: AC #3].
- **Task 3 — Load, parse, validate** (AC: #1, #2)
  - Use Viper: `**SetConfigType("toml")`**, read file from resolved path; **missing file** → wrapped error with path → **stderr** at command layer, **non-zero** exit [Source: architecture — Data Architecture — Config file TOML].
  - **Invalid TOML** → parse error to stderr with path; non-zero exit.
  - After decode, run `**Validate()`** including **path rules** above for `**storage.path`**; failure → stderr message naming the field and reason; non-zero exit.
  - **cmd** layer: on validation failure, print user-facing message to `**os.Stderr`** and exit non-zero; do not print errors to stdout [Source: architecture — Process Patterns — Error Handling].
- **Task 4 — Wire minimal proof command (optional but recommended)** (AC: #1–#3)
  - Either add a minimal `**config` subcommand** (e.g. `todo config` prints resolved paths **after** successful load) **or** document that `**todo` with no args** triggers config load — **prefer** explicit `config` subcommand to avoid breaking root usage display; if root currently prints usage on no args, keep that for “no config needed” and add `config` for “load required”. Adjust `**Run`** vs **subcommands** so behavior matches AC #3.
- **Task 5 — Tests** (AC: #1, #2, #3)
  - `**internal/config`**: table-driven tests — valid minimal TOML, invalid syntax, missing required fields, bad `storage.path` cases (relative path, `..`, empty).
  - `**cmd`**: integration-style tests using `**cobra.Command`** with `**SetOut`/`SetErr**` and `**ExecuteC**` — `**todo --help**` / `**todo version**` no config file on disk → exit 0, stdout non-empty; `**todo config**` (or chosen command) with missing file → **exit non-zero**, stderr non-empty [Source: _bmad-output/project-context.md — Testing Patterns; Story 1.1 — Testing requirements].
  - `**go test ./...`** passes **100%** before marking tasks complete [Source: `.cursor/skills/bmad-agent-dev` — Principles].

## Dev Notes

### Epic / product context

- **Epic 1** — This story establishes **typed, validated config**; **Story 1.3+** consume `storage.path` for JSON domain/store work [Source: epics.md — Stories 1.3–1.4].
- **FR18 / FR19:** Operational settings via file; invalid/missing must **fail loud** [Source: prd.md — FR18–FR19].

### Architecture compliance (must follow)


| Topic          | Rule                                                                                                                                                                                                                          |
| -------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Packages**   | Config logic in `**internal/config`**; `**cmd`** only wires flags and prints [Source: architecture — Structure Patterns].                                                                                                     |
| **Precedence** | Architecture: **defaults → config file → CLI flags** where flags exist; this story implements **defaults + file + `--config`**; future flags override in later stories [Source: architecture — Core Architectural Decisions]. |
| **Streams**    | Errors to **stderr**; success lines to **stdout** [Source: architecture — API & Communication Patterns].                                                                                                                      |
| **Naming**     | TOML **snake_case**; JSON on disk remains snake_case in later stories — do not mix [Source: architecture — Naming Patterns].                                                                                                  |


### Library / framework requirements


| Library         | Version / note                                                                                                     |
| --------------- | ------------------------------------------------------------------------------------------------------------------ |
| **spf13/viper** | **v1.21.0** per [Source: architecture.md — Data Architecture; Decision Impact — Viper v1.21.0].                    |
| **spf13/cobra** | Already `**v1.10.2`** in `go.mod` — keep compatible with Viper’s pflag usage [Source: Story 1.1 Dev Agent Record]. |
| **TOML**        | Viper built-in via `SetConfigType("toml")` — no extra parser unless tests need it.                                 |


### File structure requirements


| Path                             | Purpose                                                         |
| -------------------------------- | --------------------------------------------------------------- |
| `internal/config/config.go`      | Struct, validation, exported load API.                          |
| `internal/config/config_test.go` | Unit tests for validation and parsing.                          |
| `cmd/root.go`                    | Persistent `--config`, `PersistentPreRunE` gating.              |
| `cmd/config.go` (if used)        | Thin `RunE` calling `internal/config`.                          |
| `README.md`                      | Document default config path, `--config`, example TOML snippet. |


[Source: architecture — Complete Project Directory Structure]

### Testing requirements

- **Framework:** `testing` only; table-driven tests [Source: project-context.md].
- **Scope:** Focus tests on **validation** and **command exit codes**; do not require real domain/store in this story.

### Previous story intelligence

- **Module:** `github.com/simple-demo-app-for-bmad/todo`, `**go 1.26`**, Cobra `**v1.10.2`** [Source: `_bmad-output/implementation-artifacts/1-1-set-up-initial-project-from-starter-template-cobra-cobra-cli.md` — Dev Agent Record].
- **Root command:** `Use: "todo"`; `**version`** subcommand; `**--help`** / `**version`** must remain **stdout**, exit **0** [Source: Story 1.1].
- **Placeholders:** `internal/config/doc.go` may be replaced or supplemented by real `config.go` [Source: Story 1.1 File List].
- **Deferred:** Epic 5 may tighten global `**SilenceErrors`** / stderr usage for all commands; Story 1.2 should still route **config errors** to **stderr** explicitly.

### Git intelligence summary

- Workspace may not have git history in all environments; rely on **Story 1.1 File List** and current tree as source of truth [Source: Story 1.1 Senior Developer Review — no git baseline].

### Latest tech information

- **Viper:** Use `**viper.ReadInConfig`** with explicit path via `**viper.SetConfigFile`** when not using automatic search; set type `**toml`**. Prefer explicit file path for Windows clarity.
- **Go `filepath`:** Use `**filepath`** for all path operations on Windows [Source: project-context — Windows CLI].

### Project context reference

- Windows command-line only; standard Go layout; tests focus on business logic and validation [Source: `_bmad-output/project-context.md`].

## Change Log

- **2026-04-19:** Story created (`bmad-create-story`) — first backlog item in `sprint-status.yaml`; status **ready-for-dev**.
- **2026-04-19:** Implemented TOML load/validation, `todo config`, `--config`, and tests (`bmad-dev-story`); status **review**.
- **2026-04-19:** Code review (`bmad-code-review`): **Approve** — no `decision-needed` or `patch` items; full-file review (no git baseline in module). Story marked **done**.

## Senior Developer Review (AI)

**Outcome:** Approve  
**Date:** 2026-04-19  
**Review mode:** Full (story file as spec). **Diff source:** Full-file review (workspace module root is not a git repository; `git diff` unavailable).

**Layers:** Blind Hunter (diff-only on `internal/config`, `cmd`), Edge Case Hunter (Windows paths, Cobra stderr/`SilenceErrors`, `todo help` smoke via `go run . help`), Acceptance Auditor (AC #1–#3 vs sources). BMAD `bmad-review-*` subagent skills not present in `.cursor/skills` — single-session equivalent.

**Findings triage:** 0 actionable. Optional: AC #3 names `todo help`; no dedicated test, but Cobra provides `help` and `go run . help` exits 0 — acceptable. `PersistentPreRunE` does not load config; load is confined to `config` per story Task 4.

### Action Items

- None

## Dev Agent Record

### Agent Model Used

Cursor agent (Composer)

### Debug Log References

### Completion Notes List

- Added `**github.com/spf13/viper v1.21.0`**, `**internal/config`** (`Load`, `Validate`, path rules NFR-S2), root `**--config**`, default `**UserConfigDir()/todo/config.toml**`, `**todo config**` subcommand (`SilenceErrors`/`SilenceUsage`, errors to stderr).
- `**PersistentPreRunE**` on root skips future hooks for `**version**` / `**help**` (config load is isolated to `**config**` so `**--help**` / `**version**` stay Story 1.1–clean).
- TOML layout: top-level `**autosave_interval_seconds**`, then `**[storage]**` `path`, so Viper/mapstructure decode matches the struct (nested `..` keys were avoided).
- Verification: `**go test ./...**`, `**go vet ./...**` pass.

### File List

- `go.mod`
- `go.sum`
- `README.md`
- `cmd/root.go`
- `cmd/config.go`
- `cmd/root_test.go`
- `internal/config/config.go`
- `internal/config/config_test.go`
- `_bmad-output/implementation-artifacts/sprint-status.yaml`
- `_bmad-output/implementation-artifacts/1-2-toml-configuration-load-validation-and-unsafe-path-rejection.md`