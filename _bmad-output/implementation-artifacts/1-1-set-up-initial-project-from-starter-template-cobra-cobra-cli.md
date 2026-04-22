# Story 1.1: Set up initial project from starter template (Cobra + cobra-cli)

Status: done

Completion note: Ultimate context engine analysis completed — comprehensive developer guide created.

## Story

As a **solo user**,
I want **a runnable Windows CLI binary with a root command and standard project layout**,
so that **later features plug into a consistent structure (Cobra + cobra-cli; layout per [Source: _bmad-output/planning-artifacts/architecture.md#Project Structure & Boundaries])**.

## Acceptance Criteria

1. **Given** a clean module directory
  **When** the developer runs the app with `--help` or `version`  
   **Then** the process exits **0** and prints usage or version to **stdout**  
   **And** the repo follows the agreed layout (`main.go`, `cmd/`, `internal/` placeholders as needed) and **no network listeners** are introduced (**NFR-S1**). [Source: _bmad-output/planning-artifacts/epics.md — Story 1.1]

## Tasks / Subtasks

- **Task 1 — Module + toolchain baseline** (AC: #1)
  - Run `go mod init` with a stable module path (document in `README.md`; align binary name with product intent, e.g. `todo` per architecture tree).
  - Set `go` directive to **1.26** or newer supported stable per [Source: _bmad-output/planning-artifacts/architecture.md — Starter Template Evaluation — Runtime baseline].
  - Add root `.gitignore` appropriate for Go (binaries, `*.exe`, `.idea/`, etc.).
- **Task 2 — Cobra scaffold via cobra-cli** (AC: #1)
  - Install generator: `go install github.com/spf13/cobra-cli@latest` (bootstrap tool; not a runtime dependency) [Source: _bmad-output/planning-artifacts/architecture.md — Initialization Command].
  - From module root, run `cobra-cli init .` (or documented equivalent) so `**main.go`** delegates to `cmd.Execute()` / root pattern per architecture.
  - Confirm **spf13/cobra** appears in `go.mod` as the CLI framework dependency [Source: architecture — Core Architectural Decisions].
- **Task 3 — Root UX contract: help + version on stdout, exit 0** (AC: #1)
  - Ensure `**--help`** on the root command prints full usage to **stdout** and exits **0** (Cobra default; do not route help text to stderr).
  - Provide a `**version`** command (or equivalent root-level version behavior) so `version` prints a version string to **stdout** and exits **0**. Use a single source of truth for version (e.g. `cmd/root.go` var + `Version:` / `version` subcommand template from cobra-cli) [Source: architecture — Project Structure — `cmd/root.go`].
  - **NFR-S1:** Verify no `http.Server`, RPC listeners, or network binds in `main`, `cmd`, or init paths — local CLI only [Source: _bmad-output/planning-artifacts/epics.md — Additional Requirements; architecture — Authentication & Security].
- **Task 4 — Directory layout placeholders** (AC: #1)
  - Create `**internal/`** package directories as empty placeholders matching the agreed tree: `internal/config/`, `internal/domain/`, `internal/store/`, `internal/format/` (each may contain a minimal `doc.go` or `.gitkeep` only — **no business logic** in this story) [Source: architecture — Complete Project Directory Structure].
  - Keep `**cmd/`** thin: wiring only; no domain rules [Source: architecture — Implementation Patterns — Structure Patterns].
- **Task 5 — Documentation + automated verification** (AC: #1)
  - Add `**README.md`**: prerequisites (Go version), how to build (`go build -o <name>.exe .`), how to run `--help` and `version`, and pointer to architecture for full layout.
  - Add tests that prove the contract without manual runs: e.g. `go test ./...` with at least one test that executes the root command with `--help` and `version` (or `version` subcommand) and asserts **exit code 0** and **stdout** non-empty. Cobra supports testing via `ExecuteC` / `SetOut` / `SetErr` [Testing: standard library only per _bmad-output/project-context.md].

## Dev Notes

### Epic / product context

- **Epic 1** establishes trustworthy foundation (config, storage, locking later). This story only scaffolds the CLI shell; **no** Viper, JSON store, or flock yet [Source: epics.md — Epic 1 overview; architecture — Implementation Sequence step 1].
- **Cross-story:** Stories 1.2+ assume this layout exists; do not rename `cmd`/`internal` package boundaries afterward without team agreement.

### Architecture compliance (must follow)


| Topic       | Rule                                                                                                                                                                  |
| ----------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Layout**  | `main.go` → `cmd/`; future logic in `internal/`* — not in `cmd` beyond flags/`RunE` [Source: architecture — Structure Patterns].                                      |
| **Streams** | Later: stdout = results, stderr = errors; for this story, `--help`/`version` success paths use **stdout** only [Source: architecture — API & Communication Patterns]. |
| **Naming**  | CLI commands lowercase verbs when added later; flags kebab-case [Source: architecture — Naming Patterns].                                                             |
| **Network** | None in MVP (**NFR-S1**) [Source: architecture].                                                                                                                      |


### Library / tool versions


| Item          | Guidance                                                                                                                                                           |
| ------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **Go**        | **1.26.x** or newer stable (e.g. 1.26.2) per architecture baseline [Source: architecture — Runtime baseline].                                                      |
| **cobra-cli** | Install with `go install github.com/spf13/cobra-cli@latest` — generates project; not pinned as app dependency [Source: architecture].                              |
| **cobra**     | Whatever stable version `cobra-cli init` + `go mod tidy` resolves; upgrade only if needed for build on Windows [Source: web: cobra-cli uses mainline spf13/cobra]. |


### File structure requirements

- After this story, the repo should resemble [Source: architecture — Complete Project Directory Structure]: `go.mod`, `go.sum`, `main.go`, `cmd/*.go` (at least `root.go`), `internal/config`, `internal/domain`, `internal/store`, `internal/format` (placeholders), `README.md`, `.gitignore`.
- Optional: `LICENSE` — add if redistributing; not required for AC.

### Testing requirements

- **Framework:** `testing` package only; table-driven tests acceptable [Source: project-context.md — Testing Patterns].
- **Minimum:** Tests that root `--help` and `version` succeed and write to stdout buffers (no real terminal required in CI).
- **Coverage:** This story does not require domain/store tests — those start in 1.3–1.4.

### Previous story intelligence

- *Not applicable* — first story in Epic 1; no prior implementation artifact in `implementation-artifacts/`.

### Git intelligence summary

- Greenfield: no `go.mod` in repo before this story; no prior commits to infer patterns from — follow architecture and this file only.

### Latest tech information

- **cobra-cli** remains the documented bootstrapper (`cobra-cli init`, `cobra-cli add <cmd>`) [Source: architecture — Initialization Command]. Main **cobra** library receives ongoing releases; let `go mod tidy` record the resolved version in `go.sum`.
- **Go 1.26:** Use the toolchain your installed SDK supports; if local SDK is older, document in README that developers need Go ≥ 1.26 for parity with architecture.

### Project context reference

- Windows CLI only; standard Go layout; unit tests focus on business logic in later stories — here, smoke tests on CLI wiring are sufficient [Source: _bmad-output/project-context.md].

## Change Log

- **2026-04-19:** Implemented Cobra root + `version` subcommand, `internal/`* placeholders, `README.md`, `.gitignore`, and `cmd` tests. `go test ./...` and `go vet ./...` pass. Scaffold matches `cobra-cli init` + `main` → `cmd.Execute()` pattern (repo is mixed with BMAD assets; files added manually to avoid overwriting `_bmad/`).
- **2026-04-19:** Code review (`bmad-code-review`): **Approve** — no `decision-needed` or `patch` items; inline Blind/Edge/Auditor layers (no git baseline in repo). Story marked **done**.

## Senior Developer Review (AI)

**Outcome:** Approve  
**Date:** 2026-04-19  
**Review mode:** Full (story file as spec). **Diff source:** Full-file review (workspace is not a git repository; `git diff` unavailable).

**Layers:** Blind Hunter (diff-only perspective on current sources), Edge Case Hunter (shared `rootCmd` in tests, stream routing, Cobra defaults), Acceptance Auditor (AC #1 vs `cmd/*.go`, `main.go`, layout). Subagent tooling not used — single-session equivalent.

**Findings triage:** 0 actionable. One informational note deferred to Epic 5: `cmd.Execute()` returns `os.Exit(1)` on Cobra errors without printing to stderr (global CLI messaging not in Story 1.1 scope).

### Action Items

- None

## Dev Agent Record

### Agent Model Used

Cursor agent (Composer)

### Debug Log References

### Completion Notes List

- **2026-04-19 code review:** Approve; story and sprint set to **done** (`bmad-code-review`, no git diff baseline).
- Module `github.com/simple-demo-app-for-bmad/todo`, `go 1.26`, `github.com/spf13/cobra v1.10.2` in `go.mod`.
- Root `todo` command: `--help` → stdout; `version` subcommand prints `cmd.Version` to stdout; `root` run with no args shows usage (stdout).
- NFR-S1: no network listeners in `main`/`cmd`/`internal`.
- Verification: `go test ./...`, `go vet ./...` (exit 0).

### File List

- `go.mod`
- `go.sum`
- `main.go`
- `cmd/root.go`
- `cmd/version.go`
- `cmd/root_test.go`
- `internal/config/doc.go`
- `internal/domain/doc.go`
- `internal/store/doc.go`
- `internal/format/doc.go`
- `.gitignore`
- `README.md`