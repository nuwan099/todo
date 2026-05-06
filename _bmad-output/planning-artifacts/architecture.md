---

## stepsCompleted:
  - 1
  - 2
  - 3
  - 4
  - 5
  - 6
  - 7
  - 8
inputDocuments:
  - _bmad-output/planning-artifacts/prd.md
  - _bmad-output/planning-artifacts/ux-design-specification.md
  - _bmad-output/project-context.md
  - _bmad-output/planning-artifacts/ux-design-directions.html
workflowType: architecture
lastStep: 8
status: complete
completedAt: 2026-04-19
project_name: simple-demo-app-for-bmad
user_name: prabath
date: 2026-04-19

# Architecture Decision Document

*This document builds collaboratively through step-by-step discovery. Sections are appended as we work through each architectural decision together.*

## Project Context Analysis

### Requirements Overview

**Functional Requirements:**

The PRD defines **23 functional requirements (FR1–FR23)** grouped by concern:

- **Task model:** Create/update tasks with description, **complete-by**, and **created** timestamp; display **created** and **complete-by** wherever a task appears (FR1–FR4).
- **Visibility:** **Default list = incomplete only**; **separate completed-only** path via dedicated command/option; completed tasks **excluded** from default list (FR5–FR7).
- **Overdue:** Derive **overdue** for open tasks past **complete-by**; make overdue **obvious** in default list and **visually** distinct from not-yet-due (FR8–FR10).
- **Completion UX:** Mark complete from **list-oriented** interaction; **one clear completion affordance per row** where supported (FR11–FR12).
- **Persistence:** Persist to disk; **save periodically** (not only on exit); avoid **silent total loss** when errors are recoverable (FR13–FR15).
- **Feedback & safety:** Clear success/failure on mutations; **confirmation** before destructive bulk/wipe operations (FR16–FR17).
- **Configuration:** Settings via **config file**; **invalid config** → clear error, no silent proceed (FR18–FR19).
- **CLI product:** Help covering commands/options/config location; **PowerShell tab completion** for subcommands/key flags; **exit codes** (0 success, non-zero on user-visible error) (FR20–FR22).
- **Concurrency:** Documented behavior for **single vs multiple instances** / conflicts (FR23).

Architecturally, this implies a **clear domain model** (task + lifecycle + overdue rules), a **persistence boundary** with **atomic/safe write** strategy, a **CLI layer** (routing, validation, streams), and **centralized output formatting** so list/completed/help stay aligned.

**Non-Functional Requirements:**

- **Performance (NFR-P1–P3):** Interactive list/toggle **< 1s P95** (up to ~500 tasks), **periodic saves** bounded or documented, **cold start** **< 2s P95** — implies **efficient in-memory model**, **non-blocking or bounded** save path, and **lean startup**.
- **Security (NFR-S1–S3):** **No network** in MVP; **validate paths** for config/store; **no secrets** required for v1.
- **Accessibility (NFR-A1–A2):** **Keyboard-first**; **do not rely on color alone** for overdue — **textual markers/labels** required in output design.
- **Scalability / integration:** Explicitly **out of scope** for v1 (single user, local file).

**Scale & Complexity:**

- **Primary domain:** **CLI application** on **Windows** (terminal I/O, local file state).
- **Complexity level:** **Low** — no multi-tenancy, no regulated industry regime; main risks are **correctness** (overdue, visibility), **data loss**, and **CLI trust** (streams, exits).
- **Estimated architectural components (initial):** on the order of **6–8** cohesive units (e.g. **CLI entry & routing**, **command handlers**, **domain/task + rules**, **persistence**, **config loading**, **output/table formatting**, **completion/help metadata** — exact packaging to be decided in later steps).

### Technical Constraints & Dependencies

- **Stack (project-context):** **Go** (latest stable), **Windows command line** only, **file-based** storage, **standard Go project layout**, **unit tests** emphasizing **business logic**.
- **Product constraints:** **Plain text** v1 output; **config file** as operational source of truth with **defaults → config → flags** precedence where flags exist; **PowerShell** as primary shell for completion documentation.
- **UX alignment:** **Terminal design system** — shared **table formatter**, **STATUS** + non-color-only overdue cues, **B+C** list style for interactive default list; **F-style** simplification when **not a TTY** or **NO_COLOR** per UX spec.

### Cross-Cutting Concerns Identified

- **Durability & recovery:** Crash-safe writes, periodic saves, backup/last-good or documented recovery — touches **persistence**, **CLI errors**, and **help text**.
- **Consistency of presentation:** One **formatting pipeline** for default list, completed list, and help vocabulary.
- **Discoverability:** Help and **tab completion** must stay in sync with the **command surface**.
- **Trust & errors:** **stderr** for failures, **non-zero exits**, no **silent empty list** on load/save failure.
- **Concurrency stance:** Single-writer or explicit locking/documented behavior — affects **file access** and **FR23** documentation.

## Starter Template Evaluation

### Primary Technology Domain

**CLI application (Go)** — Windows terminal I/O, local file-backed state, subcommand-oriented UX per PRD/UX spec.

### Starter Options Considered

- **Minimal `go mod init`:** Maximum control; higher upfront cost for command routing, help, and consistent patterns.
- **Cobra + cobra-cli:** Widely used Go CLI stack; scaffolds a **root command**, `**cmd/*`* layout, and `**cobra-cli add**` workflow for subcommands, aligned with multi-verb CLIs (add / list / done / completed / config / help).
- **urfave/cli:** Viable alternative; weighed against reported production issues and **migration toward Cobra** in comparable tools — deprioritized for this **trust- and ergonomics-first** MVP.

### Selected Starter: Cobra + cobra-cli

**Rationale for Selection:**

- Matches **subcommand + help + completion** expectations (FR20–FR21, UX spec).
- Establishes a **conventional Go CLI layout** (`main` + `cmd/`) that stays close to **standard Go project structure** from project-context.
- Lets you centralize **stdout/stderr** and **exit codes** in command runners without fighting ad hoc parsing.

**Initialization Command:**

```bash
go install github.com/spf13/cobra-cli@latest
cobra-cli init .
```

Run from the **module root** (after `go mod init` if the folder is empty), or use `cobra-cli init <appName>` in a new directory. Add verbs with:

```bash
cobra-cli add list
cobra-cli add add
# …repeat for other subcommands as you implement them
```

**Architectural Decisions Provided by Starter:**

**Language & Runtime:**

- Go module (`go 1.xx` in `go.mod`); **Cobra** as the CLI framework dependency.

**Styling Solution:**

- *N/A (non-web).* Presentation is **plain text** via your own **table/formatter** package (per UX), not a CSS framework.

**Build Tooling:**

- Standard `**go build` / `go install`**; no separate frontend bundler.

**Testing Framework:**

- Go `**testing`** package; project-context: tests target **business rules** (overdue, visibility, persistence semantics).

**Code Organization:**

- Typical **Cobra** layout: `**main.go`**, `**cmd/**` packages per subcommand, `**root.go**` for shared flags and help — extend with `**internal/**` for domain, storage, and output formatting as the app grows.

**Development Experience:**

- `**go run .`**, `**go test ./...**`; optional **golangci-lint** / **go vet** added by team preference (not imposed by Cobra itself).

**Note:** Project initialization using these commands should be treated as the **first implementation story** if the repo is not yet scaffolded.

**Runtime baseline:** Target **Go 1.26.x** (e.g. **1.26.2** per [Go release history](https://go.dev/doc/devel/release) at document date) or newer **supported** stable.

## Core Architectural Decisions

### Decision Priority Analysis

**Critical Decisions (Block Implementation):**

- Task **persistence format** and **atomic save** strategy.
- **Configuration** loading and **precedence** (defaults → file → flags).
- **CLI I/O contract** (stdout/stderr/exit codes).
- **Multi-instance** behavior on the task store (**locking** + error surface).

**Important Decisions (Shape Architecture):**

- **Viper + TOML** for config vs hand-rolled parser (chose Viper for precedence and Cobra integration).
- **gofrs/flock** for store locking on Windows.
- **JSON** for machine-readable, inspectable task store.

**Deferred Decisions (Post-MVP):**

- Hosted **CI/CD** matrix, **installers**, **auto-update**, **JSON output mode**, **sync/network** — explicitly out of PRD v1.

### Data Architecture

- **Task store:** JSON file on disk, UTF-8, top-level `**schemaVersion`** plus `**tasks**` collection; each task includes **stable string `id`**, description, **created** and **complete-by** timestamps, **completed** flag, and fields needed for FR1–FR15.
- **Validation:** Parse and validate on load; reject unknown `**schemaVersion`** with a **clear stderr** message and **non-zero exit** (no silent empty list).
- **Writes:** **Atomic persistence** via **write temp file → `Sync` → `Rename`** into place in the **same directory** as the store; optional **rotating backup** (e.g. `.bak`) or **last-good** copy per elicitation/PRD.
- **Config file:** **TOML** format; `**spf13/viper` v1.21.0** for merging **defaults**, file, and **pflag** overrides from Cobra.
- **Caching:** In-memory task list in the running process; **no** distributed cache.

### Authentication & Security

- **Authentication / authorization:** **None** for v1 (local-only, NFR-S1).
- **Network:** **No listeners**, no outbound task data (NFR-S1).
- **Path safety:** Normalize and **validate** configured **data** and **config** paths; reject **obvious unsafe** inputs (NFR-S2 — exact rules documented in implementation).
- **Secrets:** **Not required** (NFR-S3).

### API & Communication Patterns

- **No REST/GraphQL API** in MVP.
- **User-facing contract:** **stdout** for normal command output; **stderr** for errors and diagnostics; **exit 0** on success, **non-zero** on user-visible failure (FR22, UX).
- **Documentation:** Help text documents **streams** and **exit behavior** once per tool (root help or `help` topic).

### Frontend Architecture

- **Not applicable** — product is a **Windows CLI**; “UI” is **formatted plain text** (shared formatter package per UX).

### Infrastructure & Deployment

- **Hosting:** N/A for MVP (client-side binary).
- **Build:** `go build` producing a **Windows** executable; optional `go install` from module path.
- **CI/CD, telemetry, centralized logging:** **Deferred** unless you add a follow-on phase.

### Decision Impact Analysis

**Implementation Sequence (suggested):**

1. Module + **Cobra** scaffold and **root** command wiring.
2. **Config** types + **Viper** bind + **validate** on startup.
3. **Domain** types + overdue/visibility **pure functions** + **tests**.
4. **Store** load/save with **atomic write** + `**flock`** acquire/release.
5. **Commands** (add, list, done, completed, …) calling domain + formatter.
6. **PowerShell** completion script generation / install docs.

**Cross-Component Dependencies:**

- **Config** paths feed **store** path and **lock** location.
- **Formatter** depends on **domain** view models, not raw JSON.
- **Commands** must not bypass **store**/`flock` for mutating paths.

## Implementation Patterns & Consistency Rules

### Pattern Categories Defined

**Critical Conflict Points Identified:** 8 areas where AI agents could diverge without rules — **JSON field naming**, **Go package layout**, **error propagation vs user messaging**, **stdout/stderr split**, **time serialization**, **test placement**, **command vs domain boundaries**, **logging** (minimal vs noisy).

### Naming Patterns

**Database Naming Conventions:**

- *N/A — no database.* Persistence is **files** only.

**API Naming Conventions:**

- *N/A — no HTTP API.* The **CLI surface** uses **Cobra command names** (lowercase **verbs**, e.g. `list`, `add`, `done`, `completed`). **Flags:** **kebab-case** long names (`--complete-by`) consistent with common CLI tools; **short flags** single ASCII letter where used.

**Code Naming Conventions:**

- **Go style:** Exported identifiers `**PascalCase`**; unexported `**camelCase**`; **package names** short, lower case, no underscores.
- **Files:** One primary `***.go`** per command under `cmd/<cmd>/` or single `cmd/` with files named after commands; `**internal/**` packages by responsibility (`domain`, `store`, `format`, `config`).
- **JSON on disk (task store):** Field keys `**snake_case`** (e.g. `schema_version`, `complete_by`, `created_at`, `is_completed`) with matching `**json` struct tags** — stable, grep-friendly, editor-neutral.
- **TOML config keys:** `**snake_case`** sections and keys (e.g. `[storage] path = "..."`, `autosave_interval_seconds`).
- **User-visible labels** in tables (stdout): match **UX spec vocabulary** — `OVERDUE`, `OPEN`, column headers as in **B+C** direction (`STATUS`, `CREATED`, etc.).

### Structure Patterns

**Project Organization:**

- `**cmd/`** — Cobra wiring only: **parse flags**, call `**internal`** services, **never** embed business rules here beyond trivial validation.
- `**internal/domain/`** — **Pure** types and functions: overdue logic, filters (default incomplete vs completed), task state transitions. **No** `fmt.Print`, **no** file I/O.
- `**internal/store/`** — Load/save, **flock**, atomic write, path resolution; returns **domain** models or typed errors.
- `**internal/config/`** — Load/validate Viper/TOML; expose **struct** to rest of app.
- `**internal/format/`** (or `internal/output/`) — Table builders, **TTY detection**, `NO_COLOR`, **no** domain rules beyond display.
- **Tests:** Co-located `***_test.go`** next to `**internal/domain**` and `**internal/store**` packages; **table-driven** tests for rules. Optional `**testdata/`** JSON fixtures under `**internal/store/testdata/**` or `testdata/` at package level.

**File Structure Patterns:**

- **Binary name / module path:** Document in **README** and **root `--help`**; config default paths under **user config dir** or **explicit `--config`** (implementation detail but **one** scheme per codebase).
- **Docs:** **README** at repo root; operational **recovery** and **paths** duplicated in `**help`** topics per PRD.

### Format Patterns

**API Response Formats:**

- *N/A — no HTTP.* **CLI output:** **stdout** = human tables or short **success** lines; **stderr** = **all** recoverable errors and diagnostics. **No** mixing error text on stdout for failures.

**Data Exchange Formats:**

- **Timestamps in JSON:** **RFC 3339** strings — **UTC** in file + convert for display using config if needed (document one convention).
- **Booleans in JSON:** Native JSON `true`/`false`.
- **Missing optional fields:** Omit key or use `**null`** consistently — **prefer explicit** keys once schema is frozen.

### Communication Patterns

**Event System Patterns:**

- *N/A — no event bus.* **In-process only:** use **plain Go return values** and `**error`** wrapping (`fmt.Errorf` with `%w`).

**State Management Patterns:**

- **Single in-memory service** held per command execution after **load** + **lock**; mutations **write through** `store` only; **no** global mutable package-level state except **cobra** wiring.

### Process Patterns

**Error Handling Patterns:**

- **Library layers** (`domain`, `store`): return `**error`**, no printing.
- **Commands:** **Print** user-facing messages: **success** → **stdout**; **failure** → **stderr**; then `**os.Exit`** or return from `RunE` with **non-nil** error so **Cobra** sets exit (configure `**SilenceErrors`** / `**SilenceUsage**` as appropriate so **you** control stderr text).
- **Wrap** errors with context: `fmt.Errorf("load task store: %w", err)` for logs/debug; **user** sees a **short** first line + **hint** (e.g. path, `try todo help config`).

**Loading State Patterns:**

- *N/A — no SPA.* Long operations are **out of scope**; if ever needed, **spinner on stderr only**, never corrupt stdout for pipes.

### Enforcement Guidelines

**All AI Agents MUST:**

- Keep **domain rules** in `**internal/domain`** and **test them** without terminal I/O.
- Route **all** persistence through `**internal/store`** (lock + atomic write).
- Use **shared formatter** for **list** / **completed** output; **never** duplicate column logic in commands.
- Use `**snake_case`** JSON keys in the **task file** and documented **RFC 3339** times.
- Send **errors to stderr**, **results to stdout**, **exit non-zero** on user-visible failure.

**Pattern Enforcement:**

- **Code review / PR checklist:** domain purity, store-only I/O, formatter reuse, stream discipline.
- **Tests:** Golden **stdout** tests optional for formatter; **must** test overdue and visibility in **domain** package.

### Pattern Examples

**Good Examples:**

- `internal/domain/task.go` — `func IsOverdue(t Task, now time.Time) bool`
- `internal/store/json_store.go` — `Save(tasks []domain.Task) error` using temp file + rename
- `cmd/list.go` — loads via store, calls `format.RenderDefaultList(tasks, opts)`

**Anti-Patterns:**

- Computing **overdue** inside `**format`** or `**cmd**` only — duplicates logic and breaks tests.
- `**panic**` for user errors (bad path, corrupt file) — use **errors** and **exit code**.
- **Writing** task JSON **from** `cmd` **without** going through **store**/`flock`.

## Project Structure & Boundaries

### Complete Project Directory Structure

```text
simple-demo-app-for-bmad/
├── go.mod
├── go.sum
├── main.go                    # delegates to cmd.Execute() / root
├── README.md
├── LICENSE                    # optional; add if you redistribute
├── .gitignore
├── .golangci.yml              # optional lint config
│
├── cmd/                       # Cobra commands (thin): flags + call internal
│   ├── root.go                # persistent flags, config init, version
│   ├── add.go
│   ├── list.go
│   ├── done.go                # or "complete" — match final verb choice
│   ├── completed.go           # completed-only view
│   ├── config.go              # show paths / validate config, if not only via root
│   └── completion.go          # if generating completion via subcommand
│
├── internal/                  # not importable by other modules
│   ├── config/
│   │   ├── config.go          # struct + validation
│   │   └── viper.go           # optional: bind flags/env
│   ├── domain/
│   │   ├── task.go            # Task type, IDs
│   │   ├── overdue.go         # IsOverdue, filters
│   │   ├── visibility.go      # default incomplete vs completed lists
│   │   └── *_test.go
│   ├── store/
│   │   ├── store.go           # interface if useful
│   │   ├── json_store.go      # load/save, flock, atomic write
│   │   ├── lock.go            # thin wrapper over gofrs/flock
│   │   ├── testdata/          # sample JSON fixtures
│   │   └── *_test.go
│   └── format/
│       ├── table.go           # B+C table, width, TTY/NO_COLOR
│       ├── tty.go
│       └── *_test.go          # optional golden stdout tests
│
├── scripts/                   # optional: PowerShell completion install
│   └── install-completion.ps1
│
└── docs/                      # optional user docs (may stay minimal; see PRD)
    └── recovery.md            # optional if not fully covered in --help
```

*Note:* After `cobra-cli init`, you may have a single `cmd/` package with multiple `*.go` files rather than subfolders — **either layout is fine** as long as **commands stay thin** and `**internal/*`* holds domain/store/format.

### Architectural Boundaries

**API Boundaries:**

- *No external HTTP API.* The only public contract is the **CLI binary** (stdin/stdout/stderr, exit code). **Future** HTTP would be a **new module** and **out of MVP scope**.

**Component Boundaries:**

- `**cmd/*`:** Parsing, **Cobra** `RunE`, printing results — **calls** `internal` only.
- `**internal/domain`:** Pure logic — **no** `os`, **no** `fmt` for users.
- `**internal/store`:** File I/O + locking — **no** table formatting.
- `**internal/format`:** Rendering only — receives **view models** or `[]domain.Task` + display options.

**Service Boundaries:**

- *Single process.* “Services” are **Go packages**, not network services. Optional thin `**internal/app`** facade can orchestrate load → domain → save if commands grow.

**Data Boundaries:**

- **Task JSON file** and optional `**.bak`** live only under paths resolved by `**internal/config**` + `**internal/store**`.
- **Config TOML** read once (or on SIGHUP later — **not** MVP) via `**internal/config`**.

### Requirements to Structure Mapping

**FR Category → Location**

- **FR1–FR4 (task fields):** `internal/domain/task.go`, serialization tags in `**store`** layer or domain DTOs used by store.
- **FR5–FR7 (visibility):** `internal/domain/visibility.go` + `cmd/list.go`, `cmd/completed.go`.
- **FR8–FR10 (overdue + display):** `internal/domain/overdue.go` + `internal/format/table.go`.
- **FR11–FR12 (completion affordance):** `cmd/done.go` + domain state transition helper.
- **FR13–FR15 (persistence):** `internal/store/*`.
- **FR16–FR17 (feedback, confirm destroy):** `cmd/*` + `internal/store` for destructive ops.
- **FR18–FR19 (config):** `internal/config/*`, `cmd/root.go`.
- **FR20–FR22 (help, completion, exit):** `cmd/root.go`, `scripts/`, Cobra **RunE** return values.
- **FR23 (concurrency):** `internal/store/lock.go` + **help** text.

**Cross-Cutting Concerns**

- **Stdout/stderr/exit:** Enforced in `**cmd`** (and **Cobra** `Silence*` settings in `**root`**).
- **Table layout / markers:** `**internal/format`** only.
- **Time rules / overdue:** `**internal/domain`** only.

### Integration Points

**Internal Communication:**

- **cmd** → **config** (load) → **store** (open + lock + load) → **domain** (filter/sort/rules) → **format** (render) → stdout.
- Mutations: **cmd** → **domain** (validate transition) → **store** (save) → stdout/stderr.

**External Integrations:**

- **None** in MVP (NFR-S1). **OS only:** filesystem, console, optional **PowerShell** for completion install.

**Data Flow:**

- **Disk JSON** ↔ `**internal/store`** ↔ `**internal/domain` types** ↔ `**internal/format`** → **stdout**.
- **Errors** always surfaced at **cmd** boundary to **stderr**.

### File Organization Patterns

**Configuration Files:**

- **Repo:** `README.md`, optional `**.golangci.yml`**, `**go.mod**`.
- **Runtime:** User **TOML** path documented in **help** (e.g. `%APPDATA%` or **XDG**-style on Windows — **one** convention chosen in implementation).

**Source Organization:**

- `**cmd`** = verbs; `**internal**` = reusable core; **no** business logic in `**main.go`** beyond wiring.

**Test Organization:**

- `***_test.go`** next to `**domain**` and `**store**`; golden files under `**testdata/**` where useful.

**Asset Organization:**

- **No** static web assets. Optional `**scripts/`** for **completion**; optional `**docs/`** for recovery.

### Development Workflow Integration

**Development Server Structure:**

- *N/A.* Use `**go run .`** and `**go test ./...**`.

**Build Process Structure:**

- `**go build -o todo.exe .`** (binary name as you prefer); **module** path in `**go.mod`** drives `**go install**`.

**Deployment Structure:**

- Ship **single executable** + **optional** `scripts/install-completion.ps1`; **no** container required for MVP.

## Architecture Validation Results

### Coherence Validation ✅

**Decision Compatibility:**

- **Go + Cobra + Viper + JSON file + flock + atomic rename** are compatible for a **single-user Windows CLI**: no conflicting transport layer, no database mismatch, no frontend stack drift.
- **Module baselines:** **Viper v1.21.0** expects **Go ≥ 1.23**; architecture targets **Go 1.26.x** — aligned.

**Pattern Consistency:**

- **Implementation patterns** (domain purity, store-only I/O, shared formatter, stdout/stderr) directly reinforce **Core Architectural Decisions** and the **PRD/UX** stream contract.
- **JSON `snake_case`** + **RFC 3339** + **TOML snake_case** reduce cross-layer surprises.

**Structure Alignment:**

- **Project tree** places **FR** concerns in the packages defined in **Requirements to Structure Mapping**; boundaries (**cmd** vs **internal**) match **Integration Points**.

### Requirements Coverage Validation ✅

**Epic/Feature Coverage:**

- *No epics in inputs;* coverage is traced via **FR** categories in **Project Structure & Boundaries** and **Project Context Analysis**.

**Functional Requirements Coverage:**

- **FR1–FR23** mapped to `**internal/domain`**, `**internal/store**`, `**internal/format**`, `**cmd**`, `**internal/config**`, `**scripts/**` (completion), and **documented concurrency** (FR23) via **flock** + help.

**Non-Functional Requirements Coverage:**

- **NFR-P (performance):** Addressed by **in-memory** model, bounded-save guidance, lean startup — to be **validated by tests** during implementation.
- **NFR-S:** Local-only, path validation, no secrets — reflected in **decisions** and **store/config** boundaries.
- **NFR-A:** Keyboard-first CLI; **non-color-only** overdue — `**format`** + **domain** responsibilities explicit.

### Implementation Readiness Validation ✅

**Decision Completeness:**

- Critical choices documented with **verified** versions where external libs are named (**Viper**, **flock**, **Go** baseline).

**Structure Completeness:**

- **Concrete tree** and **FR→path** mapping give agents a **single** place to add files.

**Pattern Completeness:**

- **Conflict points** from Step 5 addressed; enforcement bullets are **testable** (domain tests, store-only writes).

### Gap Analysis Results

**Important (document, not blocking):**

- **Periodic save loop ownership** — pick **one** layer (`cmd`/`internal/app`/`store`) when coding; document in **README** and **help**.

**Nice-to-have:**

- **CI** (lint + `go test`) when you want it — deferred by design.

### Validation Issues Addressed

- No **critical** blockers identified; **subcommand naming** should be finalized early so **help**/**completion** stay aligned.

### Architecture Completeness Checklist

**✅ Requirements Analysis**

- Project context thoroughly analyzed
- Scale and complexity assessed
- Technical constraints identified
- Cross-cutting concerns mapped

**✅ Architectural Decisions**

- Critical decisions documented with versions
- Technology stack fully specified
- Integration patterns defined
- Performance considerations addressed

**✅ Implementation Patterns**

- Naming conventions established
- Structure patterns defined
- Communication patterns specified
- Process patterns documented

**✅ Project Structure**

- Complete directory structure defined
- Component boundaries established
- Integration points mapped
- Requirements to structure mapping complete

### Architecture Readiness Assessment

**Overall Status:** READY FOR IMPLEMENTATION

**Confidence Level:** high — stack and boundaries are narrow and consistent with the PRD.

**Key Strengths:**

- Clear **separation** of domain, persistence, formatting, and CLI.
- **Trust** path (atomic write, flock, stderr) is explicit.
- **Maps 1:1** to **FR**/**NFR** for traceability.

**Areas for Future Enhancement:**

- **CI**, **installers**, **JSON output**, **sync** — post-MVP per PRD.

### Implementation Handoff

**AI Agent Guidelines:**

- Follow **Core Architectural Decisions** and **Implementation Patterns** exactly.
- Respect `**internal/`** boundaries; **no** domain logic in `**format`** or `**cmd**` beyond orchestration.
- Use `**architecture.md**` + `**prd.md**` + `**ux-design-specification.md**` as the source of truth triad.

**First Implementation Priority:**

- Install tooling and scaffold: `go install github.com/spf13/cobra-cli@latest` then `cobra-cli init .` (after `go mod init` if needed), then add subcommands and `**internal/`** packages per **Project Structure & Boundaries**.

---

## Architecture Delta — Epic 6: Interactive TUI Mode (2026-04-21)

This section extends the base architecture for `internal/tui/` and the `todo tui` subcommand. All base architecture decisions (domain purity, store-only I/O, shared formatter, stdout/stderr contract) continue to apply for Epics 1–5. The TUI surface adds the following.

### New dependency set

| Package | Version guidance | Role |
|---|---|---|
| `github.com/charmbracelet/bubbletea` | latest stable (v1.x) | Event loop, raw terminal, Model/Update/View |
| `github.com/charmbracelet/bubbles` | latest stable | `list`/`table` widget, `key`, `help` |
| `github.com/charmbracelet/lipgloss` | latest stable | Declarative style (colors, borders) |

Add via `go get` during Story 6.1. All three are compatible with Windows Terminal / PowerShell for the feature subset used (navigation, text color, no mouse, no sixel graphics).

### New packages and files

```text
cmd/
  tui.go              # Cobra RunE: TTY guard → acquire lock → start autosave runner → start bubbletea

internal/
  tui/
    model.go          # TUI model struct: task list, cursor, filter, dirty flag
    update.go         # Pure (model, tea.Msg) → (model, tea.Cmd); no I/O
    view.go           # Pure model → string; uses lipgloss for styling
    keys.go           # tea.KeyMap definition (shared between update and help bubble)
    model_test.go     # Unit tests on Update and filter transitions — no real terminal
  domain/
    uncomplete.go     # Uncomplete(t Task) Task — new domain function (Story 6.4)
    uncomplete_test.go
```

### Lock lifecycle (TUI session)

Phase 1 commands hold the `*flock.Flock` handle for the duration of a single `RunE` call (acquire → load → mutate → save → release). The TUI session is long-running, identical to `cmd/watch.go`:

```
cmd/tui.go RunE:
  1. Resolve config
  2. Acquire exclusive lock (gofrs/flock) — hold for session duration
  3. store.Load → []domain.Task
  4. Start autosave.Runner (same as cmd/watch.go)
  5. bubbletea.NewProgram(model).Run()   ← blocks until q/Esc
  6. autosave.Runner.Flush() + cancel runner
  7. Release lock
  8. Exit 0
```

The lock is **never released and re-acquired per keystroke**. This is safe because `todo tui` is the only writer during the session (single-writer contract, FR23). A second `todo` invocation that attempts to acquire the lock will see the standard contention error from `internal/store/lock.go`.

### Autosave interaction

Space-to-toggle (FR28) calls the domain layer (`domain.Complete` or `domain.Uncomplete`) then calls `autosave.Runner.ReplaceTasks(tasks)` — identical to the path that `cmd/watch.go` would use after mutation. The autosave ticker drives the periodic write; `Runner.Flush` on quit ensures no dirty state is abandoned. `store.Save` is never called directly from `internal/tui/`.

### TTY guard

`cmd/tui.go` checks `internal/format/tty.IsTerminal(os.Stdout)` before starting bubbletea. If false: print to stderr, exit non-zero (NFR-A3, FR31).

### NO_COLOR / lipgloss

`lipgloss` reads `NO_COLOR` and `COLORTERM` automatically via `termenv`. Story 6.6 adds an explicit smoke test asserting that running with `NO_COLOR=1` produces output with STATUS labels present and no ANSI escape sequences.

### Performance budget (NFR-P1/P2)

- **Initial render:** load ≤ O(n) tasks into a `bubbles/list` or `bubbles/table` model; render is a string diff (bubbletea's renderer). Expected well within 1 s for 500 tasks on a developer-class machine.
- **Keystroke latency:** pure `Update` function with no I/O; re-render is a diff patch. Negligible.
- **Autosave tick:** Runner runs in a separate goroutine; tick is a background write. The render loop is not blocked. Bounded by same NFR-P2 <500 ms guarantee.
- **Story 6.7** provides a synthetic 500-task fixture performance check to formally validate these budgets before the epic is marked done.

### Test strategy

- **`internal/tui/model_test.go`:** Table-driven unit tests on `Update(model, msg) → model`. Send synthetic `tea.KeyMsg` values (e.g. `tea.Key{Type: tea.KeySpace}`) and assert model state (cursor position, task completion flag, filter). No real terminal, no bubbletea `Program`. This matches the project's established pattern of testing business rules without terminal I/O.
- **No real-terminal integration tests in CI** — consistent with the existing avoidance of brittle I/O tests noted in `project-context.md`.
- **Windows smoke:** Story 6.6 acceptance criteria include a manual checklist run on Windows Terminal + PowerShell (same as `docs/accessibility-verification.md` pattern from Story 5.6).

### Architectural constraints (non-negotiable)

1. **Reuse, don't fork:** All mutations in TUI go through `internal/domain/` functions and `autosave.Runner.ReplaceTasks`. No direct `store.Save` from `internal/tui/`.
2. **Single writer stays single writer:** `*flock.Flock` held for the duration of the session; same contract as `cmd/watch.go`.
3. **IST everywhere:** `internal/tui/view.go` displays times via `internal/format/time.go` and `internal/timezone/ist.go`.
4. **STATUS over color:** `internal/tui/view.go` renders STATUS text (OPEN/OVERDUE/DONE) unconditionally; lipgloss color is additive.
5. **Autosave is the saver:** `autosave.Runner` is the only path that calls `store.Save` during a TUI session.
6. **Cobra commands keep working:** Existing `cmd/*_test.go` must pass after Epic 6; `cmd/tui.go` is additive only.

---

## Architecture Delta — Epics 7 & 8: Web Interface (Phase 3) — 2026-05-01

This section extends the base architecture for `cmd/serve.go`, `internal/api/`, and the `web/` React frontend. All base architecture decisions (domain purity, store-only I/O, stdout/stderr contract for CLI commands) continue unchanged. The Epic 6 TUI delta also continues to apply. The web surface adds the following.

### New dependency set

| Package | Role |
|---|---|
| `github.com/go-chi/chi/v5` | HTTP router — clean `{id}` path parameter extraction and middleware chaining |
| `embed` (stdlib) | Embed compiled React build into the Go binary for production serving |
| React 18 + TypeScript | SPA framework (frontend only) |
| Vite | Frontend build tool + dev server with `/api` proxy |
| TailwindCSS (optional) | Utility-first CSS — scaffolded in Story 8.1; can be removed if preferred |

Add chi via `go get github.com/go-chi/chi/v5` during Story 7.1.

### New packages and files

```text
cmd/
  serve.go                  # Cobra RunE: parse config → build chi router → http.ListenAndServe

internal/
  api/
    tasks.go                # HTTP handlers: GET/POST /api/tasks, PATCH /api/tasks/{id}/complete,
                            #   PATCH /api/tasks/{id}/uncomplete, DELETE /api/tasks/{id},
                            #   DELETE /api/tasks (purge)
    tasks_test.go           # Unit tests via httptest.NewRecorder — no real server needed
    middleware.go           # JSON content-type header; request logging (optional)

web/                        # React + Vite SPA (gitignore web/node_modules and web/dist)
  src/
    App.tsx
    components/
      TaskList.tsx
      TaskRow.tsx
      AddTaskForm.tsx
      FilterTabs.tsx
    api/
      client.ts             # Typed fetch wrappers for all REST endpoints
  public/
  index.html
  package.json
  package-lock.json
  vite.config.ts            # Dev proxy: /api → http://localhost:8080
  tsconfig.json
  tsconfig.node.json
```

### REST API surface

| Method | Path | Action | Success |
|---|---|---|---|
| `GET` | `/api/tasks` | List tasks; optional `?filter=all\|incomplete\|completed\|overdue` | `200` + JSON array |
| `POST` | `/api/tasks` | Create task (`description`, `complete_by`) | `201` + task JSON |
| `PATCH` | `/api/tasks/{id}/complete` | Mark task done via `domain.Complete` | `200` + updated task |
| `PATCH` | `/api/tasks/{id}/uncomplete` | Mark task incomplete via `domain.Uncomplete` | `200` + updated task |
| `DELETE` | `/api/tasks/{id}` | Delete one task via `domain.Delete` | `204` |
| `DELETE` | `/api/tasks` | Purge all; requires `{"confirm":"purge-all"}` body | `204` |
| `GET` | `/health` | Liveness check | `200 {"status":"ok"}` |

All error responses: `{"error": "<message>"}` with appropriate 4xx/5xx status.

### Task JSON response shape

```json
{
  "id": "abc123",
  "description": "Write tests",
  "created_at": "2026-05-01T17:00:00+05:30",
  "complete_by": "2026-05-02T17:00:00+05:30",
  "is_completed": false,
  "is_overdue": true
}
```

Times serialized in IST (RFC 3339), matching the CLI and on-disk format. `is_overdue` is computed server-side via `domain.IsOverdue(t, time.Now())` and included in the response so the frontend does not need to re-implement the overdue rule.

### Request lifecycle (per-request lock pattern)

Each handler performs a synchronous load → mutate → save cycle, identical to CLI `RunE` functions:

```
handler:
  1. store.Load(storePath)           ← shared advisory lock for read
  2. domain.Mutate(tasks, ...)       ← pure; no I/O
  3. store.Save(storePath, tasks)    ← exclusive advisory lock for write
  4. json.Marshal(result) → response
```

`gofrs/flock` serialises concurrent requests naturally — a second request blocks on lock acquisition until the first save completes. Safe and correct for single-user localhost use. The autosave runner is **not** used in the server path.

### Development setup (two processes)

```
Terminal 1:  go run . serve          # Go API on :8080
Terminal 2:  cd web && npm run dev   # Vite SPA on :5173 (proxies /api → :8080)
```

The Vite proxy in `vite.config.ts` forwards all `/api/*` requests to the Go server on the same network interface, so the browser sees a single origin — no CORS configuration is needed in the Go server during development.

### Production build (single binary)

```go
// cmd/serve.go
//go:embed all:web/dist
var webFS embed.FS
```

Build sequence:

```powershell
cd web; npm run build; cd ..   # produces web/dist/
go build -o todo.exe .         # embeds web/dist into the binary
```

A `Makefile` or `build.ps1` helper script documents and automates this two-step sequence (Story 7.7).

### Port and host configuration

`todo serve` listens on `127.0.0.1:8080` by default.

TOML config keys (additive to existing config schema):

```toml
[server]
port = 8080        # default
host = "127.0.0.1" # default; change to "0.0.0.0" for LAN access (see NFR-S4)
```

CLI flag `--port` overrides `server.port` for the session.

### Architectural constraints (non-negotiable)

1. **Domain purity preserved:** No `fmt.Print`, no `os` I/O in `internal/domain/`. HTTP handlers call domain functions exactly as CLI command handlers do — they are just different callers of the same pure layer.
2. **Single store, single file:** Both CLI commands and the server operate on the same JSON file; `gofrs/flock` prevents corruption.
3. **IST everywhere:** API responses serialise times in IST (RFC 3339) matching the CLI and the JSON store.
4. **No auth in Phase 3:** Localhost-only default (NFR-S4) makes auth unnecessary for this scope.
5. **React build must exist before `go build`:** `web/dist` is required at compile time for `//go:embed`. The build script enforces the correct order.
6. **`is_overdue` computed server-side:** Handlers call `domain.IsOverdue(t, time.Now())` and include the result in the response; the frontend uses it directly.

---

## Architecture Delta — Story 8.7: Dark Mode (2026-05-01)

### Approach

Tailwind CSS `darkMode: 'class'` strategy. The `dark` class is toggled on `<html>` by `App.tsx` React state — no separate theme context, provider, or library is required.

### Files affected

| File | Role |
|---|---|
| `web/tailwind.config.js` | `darkMode: 'class'` added |
| `web/src/App.tsx` | Owns `dark` boolean state; `useEffect` syncs to `document.documentElement.classList` and `localStorage` |
| `web/src/components/*.tsx` | `dark:` Tailwind variants added to every surface, input, and interactive element |

### Theme state contract

- **Default:** `true` (dark) when no `localStorage` entry exists.
- **Persistence:** `localStorage` key `theme`, values `"dark"` or `"light"`.
- **Activation:** `document.documentElement.classList.toggle('dark', dark)` — standard Tailwind class strategy.
- **No prop drilling:** The `dark` class on `<html>` activates descendant `dark:*` classes automatically; child components require no theme prop.

### Accessibility note

All `dark:` color variants maintain the same semantic intent as their light counterparts (red for overdue, green for open, muted for done). Text labels remain the primary overdue signal in both modes, consistent with NFR-A2.

