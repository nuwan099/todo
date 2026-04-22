# Story 1.4: JSON task store with atomic save and schema validation

Status: done

## Story

As a **solo user**,
I want **my task file written with atomic replace and validated schema on load**,
so that **crashes mid-write do not corrupt my only copy and I do not get an unexplained empty list (FR13, FR15; Additional Requirements)**.

[Source: _bmad-output/planning-artifacts/epics.md — Story 1.4; architecture.md — Data Architecture, Structure Patterns — `internal/store`]

## Acceptance Criteria

1. **Given** a configured store path
  **When** the app saves tasks  
   **Then** persistence uses **write temp → `Sync` → `Rename`** in the **same directory** as the final file (Additional Requirements; architecture atomic write pattern).
2. **Given** a store file on disk
  **When** the app loads it  
   **Then** **unknown `schema_version`** does **not** return success with an empty task list — it yields a **clear error** suitable for **stderr**, **non-zero exit** at the **cmd** boundary, and **no** “silent success” as if there were zero tasks [Source: epics.md — Story 1.4; architecture — validate on load].
3. **Given** the above
  **And** optional `**.bak` / last-good** behavior is **implemented** or **explicitly documented as deferred** in Dev Notes / README (epics AC).

[Source: epics.md — Story 1.4 AC; architecture.md — Core Architectural Decisions — Data Architecture]

## On-disk document (authoritative for this story)

Top-level JSON object (UTF-8), **snake_case** keys [Source: architecture.md — Naming Patterns]:


| JSON key         | Purpose                                                                                                                                             |
| ---------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- |
| `schema_version` | Non-empty string; only defined **supported** value(s) load successfully in this story (define `CurrentSchemaVersion` constant in `internal/store`). |
| `tasks`          | JSON array of task objects matching Story 1.3 row shape (`internal/domain` — `MarshalTaskJSON` / `ParseTaskJSON`).                                  |


**Supported version:** Start with `**"1"`** (string) unless epics/architecture specify another; reject any other value with a **typed or sentinel error** the cmd layer can map to a short user message (include actual version string in error for debugging).

**Missing store file:** If the path does **not** exist (`os.IsNotExist`), treat as **empty store** (zero tasks) for load — not an error [Source: FR13 — new install; contrast FR15 “silent total loss” when file exists but is unreadable/wrong schema].

**Empty / invalid JSON:** Return **error** from `Load` (do not return empty list as success for corrupt content).

## Tasks / Subtasks

- **Task 1 — Store types and API** (AC: #1–#3)  
  - Add `internal/store` implementation (e.g. `json_store.go`, `schema.go` or single file if small): define **document** struct/tags for envelope + use `domain.SchemaVersionKey` / `domain.TasksKey` for key names.  
  - Export `**Load(path string) ([]domain.Task, error)`** and `**Save(path string, tasks []domain.Task) error`** (or equivalent names matching architecture examples).  
  - `**Save`:** create temp file in `**filepath.Dir(path)`** (same directory as final file), write JSON, `**Sync`**, `**Rename`** to final name; clean up temp on failure where possible. Use `**os.CreateTemp(dir, pattern)**` (not deprecated `ioutil`).  
  - `**Load`:** read file; handle missing file; parse envelope; if `schema_version` **not supported** → return **error** (never `nil` tasks + `nil` error pretending success). Unmarshal each task via `**domain.ParseTaskJSON`** for one contract with Story 1.3.
- **Task 2 — Cmd integration for AC#2 (stderr + exit)** (AC: #2)  
  - Provide at least **one** user-visible code path that calls `**store.Load`** with `**config.Config.Storage.Path`** after successful `**config.Load`**, so an **unknown schema** surfaces as **stderr** + **non-zero exit**.  
  - Recommended minimal approach: extend `**todo config`** (e.g. flag `--check-store` **or** validate store after printing config) — **only** when the store file **exists**; if missing, succeed without implying schema failure. Print concise message to `**cmd.ErrOrStderr()`**; return `**error`** from `RunE` so exit is non-zero.  
  - Ensure **Cobra** does not swallow stderr (`SilenceErrors` / usage) in a way that hides the message — match patterns from `cmd/config.go`.
- **Task 3 — `.bak` / last-good** (AC: #3)  
  - Either implement **best-effort rename of previous file to `.bak`** before replace, **or** document **deferred** in package doc + README with one sentence on future behavior.
- **Task 4 — Tests** (AC: #1–#2)  
  - `internal/store/*_test.go`: table-driven tests using `**testing`**, **temp dirs** (`t.TempDir()`): atomic save (final path appears; content valid JSON); load known good file; **unknown `schema_version`** returns error; corrupt JSON returns error; missing file → empty slice + nil error.  
  - Optional: **integration test** under `cmd/` for `config` + bad store file → stderr contains error + non-zero exit (if feasible without brittle golden strings).  
  - `**go test ./...`** and `**go vet ./...`** pass before marking done [Source: `.cursor/skills/bmad-agent-dev` — Principles].
- **Task 5 — Docs**  
  - Replace/extend `internal/store/doc.go` package comment with real responsibilities.  
  - Update `**_bmad-output/implementation-artifacts/1-4-...md`** File List when implementing.

## Dev Notes

### Epic / product context

- **Epic 1:** Story 1.2 gives `**storage.path`**; Story 1.3 gives **task row** JSON API; **this story** owns **file envelope**, **atomic save**, and **schema_version** rejection; Story 1.5 adds **flock** — **do not** require exclusive lock in 1.4 unless you need it for tests (avoid scope creep; architecture places flock in 1.5).

### Architecture compliance (must follow)


| Topic            | Rule                                                                                                                                                                                                                        |
| ---------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Boundaries**   | `**internal/store`:** file I/O, envelope, atomic write — **no** `fmt.Print` to user; return `**error`**. `**cmd`:** stderr/stdout + exit [Source: architecture.md — Process Patterns — Error Handling; Structure Patterns]. |
| **JSON keys**    | **snake_case** on disk; align with `domain` constants for top-level keys [Source: architecture.md — Naming Patterns].                                                                                                       |
| **Atomic write** | Temp in **same directory** as target; sync before rename [Source: architecture.md — Data Architecture — Writes].                                                                                                            |
| **Domain reuse** | Do **not** duplicate task JSON rules — use `**domain.MarshalTaskJSON` / `ParseTaskJSON`** for task rows [Source: Story 1.3 — Dev Agent Record].                                                                             |


### Library / framework requirements


| Dependency           | Note                                                                                                                      |
| -------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| **Standard library** | `encoding/json`, `os`, `path/filepath`, `io` — prefer **no** new deps for JSON/atomic write [Source: project-context.md]. |
| **flock**            | **Story 1.5** — add `gofrs/flock` then; **not** required for 1.4 AC [Source: epics.md — Story 1.5].                       |


### File structure requirements


| Path                           | Purpose                                                  |
| ------------------------------ | -------------------------------------------------------- |
| `internal/store/*.go`          | Load/save, schema constant(s), atomic persistence.       |
| `internal/store/*_test.go`     | Unit tests + `testdata/` JSON fixtures if useful.        |
| `cmd/config.go` (or other cmd) | Minimal integration for stderr + non-zero on bad schema. |


[Source: architecture.md — Complete Project Directory Structure]

### Testing requirements

- Table-driven tests; **no** real terminal required for **store** package tests [Source: project-context.md].  
- Focus: **atomicity**, **schema rejection**, **missing vs corrupt** file behavior.

### Previous story intelligence

- **Domain:** `Task`, `MarshalTaskJSON`, `ParseTaskJSON`, `SchemaVersionKey`, `TasksKey` in `internal/domain/task.go` [Source: `1-3-domain-task-model-and-on-disk-json-contract.md` — File List].  
- **Config:** `config.Config` with `**Storage.Path`**, `config.ValidateStoragePath`, `config.Load` — use for resolving store path in cmd integration [Source: Story 1.3 — Previous story intelligence].  
- **Boundary:** Story 1.3 explicitly left **top-level `schema_version` validation** to **store** — implement here.

### Git intelligence summary

- No meaningful git history in workspace for this module; rely on Story 1.3 File List and current tree.

### Latest tech information

- **Go 1.26:** Use `os.CreateTemp`, `os.Rename`; on Windows, same-directory rename is the standard pattern for atomic replace [Source: Go release docs].  
- `**encoding/json`:** Validate envelope before accepting empty `tasks` as success when `schema_version` is wrong.

### Project context reference

- Windows CLI; file-backed storage; tests emphasize **business rules** and persistence semantics [Source: `_bmad-output/project-context.md`].

## Dev Agent Record

### Agent Model Used

Cursor agent (Composer)

### Debug Log References

### Completion Notes List

- Implemented `store.Load` / `store.Save` with `CurrentSchemaVersion`, `SchemaVersionError`, atomic temp → sync → rename in `internal/store/json_store.go`.
- Added `todo config --check-store` to load the store when the file exists and surface errors on stderr with non-zero exit.
- Documented deferred `.bak` / last-good in `internal/store/doc.go` and `README.md`.
- Tests: `internal/store/json_store_test.go`, `cmd/root_test.go` (`TestConfigCommand_CheckStore_BadSchema_StderrNonZero`); `go test ./...`, `go vet ./...` pass.
- Code review (`bmad-code-review`): applied patches for `--check-store` `Stat` error handling and `Save` task marshal error wrapping; status **done**.

### File List

- `internal/store/json_store.go`
- `internal/store/json_store_test.go`
- `internal/store/doc.go`
- `cmd/config.go`
- `cmd/root_test.go`
- `README.md`
- `_bmad-output/implementation-artifacts/sprint-status.yaml`
- `_bmad-output/implementation-artifacts/1-4-json-task-store-with-atomic-save-and-schema-validation.md`

### Review Findings

- [Review][Patch] `--check-store` skipped reporting when `os.Stat` failed for reasons other than “not exist” (e.g. permission denied) — resolved in `cmd/config.go`.
- [Review][Patch] `Save` returned raw `MarshalTaskJSON` errors without task index context — resolved in `internal/store/json_store.go`.

## Senior Developer Review (AI)

**Outcome:** Approve  
**Date:** 2026-04-19  
**Review mode:** Full (story file + `internal/store/*.go`, `cmd/config.go`, tests). **Diff source:** No git history in module; review used current files against acceptance criteria (Blind Hunter, Edge Case Hunter, Acceptance Auditor layers inline).

**Findings triage:** 0 `decision-needed`, 0 open `patch` (2 addressed in review), 0 `defer`.

### Action Items

- None

## Change Log

- **2026-04-19:** Story created (`bmad-create-story`); first backlog story in `sprint-status.yaml`; status **ready-for-dev**.
- **2026-04-19:** Implemented store + `config --check-store`, tests, docs (`bmad-dev-story`); status **review**.
- **2026-04-19:** Code review (`bmad-code-review`); patches applied; status **done**.