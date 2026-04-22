# Story 1.3: Domain task model and on-disk JSON contract

Status: done

Completion note: Ultimate context engine analysis completed — comprehensive developer guide created.

## Story

As a **developer**,
I want **pure domain types and JSON tags for tasks (stable `id`, description, timestamps, completion state) with RFC 3339 times and snake_case keys**,
so that **persistence and CLI layers share one contract (architecture Additional Requirements; FR13 prerequisite)**.

[Source: _bmad-output/planning-artifacts/epics.md — Story 1.3; architecture.md — Data Architecture, Naming Patterns]

## Acceptance Criteria

1. **Given** package `internal/domain` with **no** `fmt.Print` / `fmt.Println` / `fmt.Fprintf` to **stdout/stderr** and **no** `os` usage for user-visible I/O
  **When** task values are marshaled and unmarshaled with `encoding/json`  
   **Then** JSON keys are **snake_case** per architecture (see **On-disk field contract** below), and **time** fields round-trip as **RFC 3339** strings.
2. **Given** the same purity rule
  **When** invalid JSON or type mismatches occur during unmarshal  
   **Then** failures surface as `**error`** values (no panics for expected bad input); tests cover representative edge cases **without** terminal I/O.
3. **Given** Story 1.4 owns **file-level** concerns
  **When** defining the domain model for Story 1.3  
   **Then** **unknown `schema_version`** on the **top-level store document** is **not** handled in `internal/domain` — validation and user-facing stderr/exit behavior stay in `**internal/store`** (Story 1.4). Domain may still define **constants** or **doc comments** for expected key names so the store implements one contract.

[Source: epics.md — Story 1.3 AC; architecture.md — Structure Patterns — `internal/domain`; FR13 as prerequisite chain]

## On-disk field contract (authoritative for this story)

Align with [Source: architecture.md — Naming Patterns — JSON on disk]:


| JSON key (`snake_case`) | Go field (exported) | Type / notes                                                                  |
| ----------------------- | ------------------- | ----------------------------------------------------------------------------- |
| `id`                    | `ID`                | `string` — stable unique identity (string per architecture Data Architecture) |
| `description`           | `Description`       | `string`                                                                      |
| `created_at`            | `CreatedAt`         | `time.Time` — JSON **RFC 3339**                                               |
| `complete_by`           | `CompleteBy`        | `time.Time` — JSON **RFC 3339**                                               |
| `is_completed`          | `IsCompleted`       | `bool` — JSON `true` / `false`                                                |


**Time serialization:** Use `encoding/json` with `time.Time`; document in Dev Notes that marshaled form MUST be RFC 3339 (Go’s JSON encoding for `time.Time` is acceptable if it produces a valid RFC 3339 timestamp; if tests need fixed strings, use a consistent layout e.g. `time.RFC3339`).

**Top-level store envelope** (`schema_version`, `tasks` array): defined and validated in **Story 1.4** — do not implement store load/save, atomic write, or schema-version rejection in this story unless needed as **test fixtures** for domain JSON only.

[Source: architecture.md — Data Architecture — Task store; epics.md — Story 1.4 boundary]

## Tasks / Subtasks

- **Task 1 — `domain.Task` and JSON tags** (AC: #1, #3)  
  - Add `internal/domain/task.go`: exported `Task` struct with `json` struct tags matching the table above.  
  - Replace or extend `internal/domain/doc.go` so package comment reflects real types (keep package doc accurate).  
  - No imports that perform I/O (`os`, `filepath` for user paths is out of scope for **this** package; **no** `fmt` printing).
- **Task 2 — Marshal / unmarshal helpers** (AC: #1, #2)  
  - Expose small API surface: e.g. `Task.MarshalJSON` / `UnmarshalJSON` **or** package-level `ParseTaskJSON([]byte) (Task, error)` / `MarshalTaskJSON(Task) ([]byte, error)` — choose one consistent style; **no** duplicate tag definitions.  
  - Ensure unmarshaling returns **typed errors** or wrapped errors suitable for store/cmd layers (no user strings in `domain`).
- **Task 3 — Unit tests (table-driven)** (AC: #2)  
  - `internal/domain/task_test.go`: valid round-trip; missing optional fields behavior (document whether `complete_by` is always required or omitted when zero — **prefer explicit** keys once schema is frozen per architecture Format Patterns); wrong JSON types; malformed timestamps.  
  - **No** `testing` tests that require a real terminal; use bytes/strings only.  
  - `go test ./...` passes **100%** before marking tasks complete [Source: `.cursor/skills/bmad-agent-dev` — Principles].
- **Task 4 — Boundaries vs Story 1.4** (AC: #3)  
  - Add a short comment in `task.go` or package doc: **schema_version** validation and **top-level** JSON envelope live in `internal/store` in Story 1.4.  
  - Do **not** add `internal/store` implementation beyond what exists today (`doc.go` placeholders OK).

## Dev Notes

### Epic / product context

- **Epic 1** — Story 1.2 delivers `**storage.path`** via config; Story 1.3 defines the **task row** contract; Story 1.4 implements **file envelope**, atomic save, and **schema_version** rejection [Source: epics.md — Stories 1.3–1.4; architecture — Implementation Sequence].

### Architecture compliance (must follow)


| Topic              | Rule                                                                                                                                                             |
| ------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Package purity** | `internal/domain`: **pure** types and functions — **no** `fmt` **printing**, **no** file I/O [Source: architecture.md — Structure Patterns — `internal/domain`]. |
| **JSON keys**      | **snake_case** on disk; match `json` tags to architecture examples [Source: architecture.md — Naming Patterns].                                                  |
| **Timestamps**     | **RFC 3339** in JSON [Source: architecture.md — Format Patterns — Timestamps in JSON].                                                                           |
| **Errors**         | Library style: return `error`; **cmd** prints to stderr [Source: architecture.md — Process Patterns — Error Handling].                                           |


### Library / framework requirements


| Dependency           | Note                                                                                                               |
| -------------------- | ------------------------------------------------------------------------------------------------------------------ |
| **Standard library** | `encoding/json`, `time` — no third-party JSON lib unless justified [Source: project-context.md — Testing / stack]. |


### File structure requirements


| Path                           | Purpose                                 |
| ------------------------------ | --------------------------------------- |
| `internal/domain/task.go`      | `Task` type and JSON API.               |
| `internal/domain/task_test.go` | Table-driven tests.                     |
| `internal/domain/doc.go`       | Package docs (update from placeholder). |


[Source: architecture.md — Complete Project Directory Structure]

### Testing requirements

- **Framework:** `testing` only; table-driven tests [Source: _bmad-output/project-context.md].  
- **Focus:** JSON edge cases and type invariants — not store or CLI.

### Previous story intelligence

- **Config:** `internal/config` provides `Config` with `storage.path`, validation, and `Load` — Story 1.4 will open that path; Story 1.3 does not read config [Source: `_bmad-output/implementation-artifacts/1-2-toml-configuration-load-validation-and-unsafe-path-rejection.md` — Dev Agent Record].  
- **Cobra / cmd:** `todo config`, `--config`, help/version behavior unchanged — no new commands required for 1.3 unless you add a **dev-only** check (not required).  
- **Module:** `github.com/simple-demo-app-for-bmad/todo`, Go **1.26**, Cobra **v1.10.2**, Viper **v1.21.0** [Source: Story 1.2 File List].

### Git intelligence summary

- Git history may be empty in some workspaces; rely on **Story 1.2 File List** and current tree [Source: Story 1.2 — Git intelligence].

### Latest tech information

- **Go `encoding/json` + `time.Time`:** Prefer documented RFC 3339 output; run tests to lock behavior across platforms (Windows CI/local).

### Project context reference

- Windows CLI; standard Go layout; unit tests emphasize **business rules** and serialization contracts [Source: `_bmad-output/project-context.md`].

### Implementation note (complete_by)

- `**MarshalTaskJSON` / `ParseTaskJSON`** use an internal `taskJSON` shape with `*time.Time` for `complete_by` so an absent deadline **omits** the key on marshal and maps missing/null to zero `time.Time` on parse. Prefer these helpers for the on-disk task row; direct `json.Marshal(Task)` can still emit a zero `complete_by` because of `encoding/json` + `time.Time` + `omitempty` behavior.

## Change Log

- **2026-04-19:** Story created (`bmad-create-story`); first backlog story in `sprint-status.yaml`; status **ready-for-dev**.
- **2026-04-19:** Implemented `domain.Task`, `MarshalTaskJSON` / `ParseTaskJSON`, constants `SchemaVersionKey` / `TasksKey`, tests (`bmad-dev-story`); status **review**.
- **2026-04-19:** Code review (`bmad-code-review`): **Approve** — no `decision-needed` or `patch` items; full-file review (no git repository in module). Story marked **done**.

## Dev Agent Record

### Agent Model Used

Cursor agent (Composer)

### Debug Log References

### Completion Notes List

- Added `internal/domain/task.go` (`Task`, `SchemaVersionKey`, `TasksKey`, `MarshalTaskJSON`, `ParseTaskJSON`) and `task_test.go` (round-trip, optional `complete_by`, error cases, empty object).
- Updated `internal/domain/doc.go` package documentation.
- Verification: `go test ./...`, `go vet ./...` pass.

### File List

- `internal/domain/doc.go`
- `internal/domain/task.go`
- `internal/domain/task_test.go`
- `_bmad-output/implementation-artifacts/sprint-status.yaml`
- `_bmad-output/implementation-artifacts/1-3-domain-task-model-and-on-disk-json-contract.md`

## Senior Developer Review (AI)

**Outcome:** Approve  
**Date:** 2026-04-19  
**Review mode:** Full (story file + `internal/domain/`* sources). **Diff source:** No git repository in module; review used current files against acceptance criteria.

**Layers (single session):** Blind Hunter (structure, naming, test presence), Edge Case Hunter (`null`/`omitempty` paths, wrong JSON types), Acceptance Auditor (AC #1–#3 vs. story and architecture). BMAD `bmad-review-`* subagent skills not present in `.cursor/skills` — equivalent inline pass.

**Findings triage:** 0 `decision-needed`, 0 `patch`, 0 `defer` (optional explicit `"complete_by":null` test noted as nice-to-have only).

### Action Items

- None