# Sprint Change Proposal — Web Interface (Epics 7 & 8)

**Workflow:** `bmad-correct-course`
**Author:** prabath (via Correct Course agent)
**Date:** 2026-05-01
**Change Name:** Web Interface — React frontend + Go REST API (`todo serve`)
**Scope Classification:** Major — new Epics 7 & 8 + PRD edits + architecture delta + new dependencies (chi, embed, React/Vite)
**Risk Class:** Low — existing domain and store layers are reused without modification; the web layer is purely additive

---

## Section 1 — Issue Summary

### Triggering event

The user explicitly requested an upgrade of the CLI to-do application into a web application: a React frontend served by a Go HTTP backend, with the same local JSON file persistence. This is a strategic scope expansion, not a technical failure or misunderstanding.

> "I want to upgrade my to-do application from a command line tool into a web application with a simple graphical user interface. I expect a simple frontend to be developed in react, with the backend logic to be kept in go lang. The persistence will also be done in the same way as now using local storage."

### Why this is a Correct Course event, not an Epic 6 follow-on story

- Introduces a **new delivery tier** (browser-based GUI alongside the terminal CLI).
- Introduces **new runtime dependencies**: `github.com/go-chi/chi/v5` (Go HTTP router), stdlib `embed`, React 18, TypeScript, Vite.
- Introduces a **new Go package surface**: `internal/api/` (HTTP handlers) and `cmd/serve.go` (Cobra subcommand).
- Introduces a **new frontend project**: `web/` (Vite + React SPA).
- Directly conflicts with **NFR-S1** in the PRD ("does not open network listeners"), which must be amended.
- Touches the **PRD product scope boundary** — requires an explicit scope-change decision.

### Epic 6 disposition (corrected)

**Epic 6 (Interactive TUI) is COMPLETE.** A code audit performed on 2026-05-01 confirmed that stories 6.1–6.7 were fully implemented in `cmd/tui.go`, `internal/tui/`, and `internal/domain/uncomplete.go`, but the sprint tracker had never been updated from `backlog`. The tracker was corrected and `epic-6` is now marked `done`. Epic 6 is **not deferred** by this change — the TUI and the web UI serve different user preferences and can coexist.

### Resolved open questions


| #   | Question                                              | Decision                             | Rationale                                                                                                                                               |
| --- | ----------------------------------------------------- | ------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Q1  | HTTP router — stdlib or chi?                          | **chi** (`github.com/go-chi/chi/v5`) | Path parameter extraction (`{id}`) and middleware chaining are cleaner with chi; it is a single, stable, widely-used dependency with no transitive deps |
| Q2  | Production serving — embed or separate?               | **Go embed** (`//go:embed web/dist`) | Single `todo serve` binary serves both API and frontend; simplest operational story for a solo learning project                                         |
| Q3  | Authentication?                                       | **None**                             | Localhost-only default (NFR-S4) makes auth unnecessary for Phase 3 scope                                                                                |
| Q4  | Autosave runner in server?                            | **No — per-request load/save**       | Simpler; safe under `gofrs/flock` for single-user localhost; autosave runner is session-oriented, not request-oriented                                  |
| Q5  | CSS framework?                                        | **TailwindCSS** (optional)           | Utility-first, zero runtime, minimal bundle; scaffolded in Story 8.1, team can drop it if preferred                                                     |
| Q6  | Does the CLI continue to work alongside `todo serve`? | **Yes — fully**                      | `cmd/serve.go` is additive; all existing Cobra commands are unchanged                                                                                   |


---

## Section 2 — Impact Analysis

### Epic impact


| Epic             | Impact                                                                                 |
| ---------------- | -------------------------------------------------------------------------------------- |
| Epic 1–5 (done)  | None — `internal/domain/`, `internal/store/`, `internal/config/` are reused as-is      |
| Epic 6 (done)    | None — TUI and web UI coexist; `todo tui` and `todo serve` are independent subcommands |
| **Epic 7 (NEW)** | REST API server — `todo serve` subcommand + `internal/api/` HTTP handlers              |
| **Epic 8 (NEW)** | React Web UI — Vite + React SPA in `web/`; fetches from Epic 7 API                     |


**Sequencing:** Epic 7 must be started first; Story 7.1 (server scaffold) must be done before Epic 8 begins. Stories 7.2–7.6 and 8.2–8.6 can proceed in parallel once both scaffolds (7.1 and 8.1) are done. Story 7.7 (embed) requires 8.1 (`web/dist` must exist).

### Story impact

No existing stories change. Epic 7 and 8 are purely additive.

### Artifact conflicts


| Artifact             | Conflict type                                                           | Resolution                                |
| -------------------- | ----------------------------------------------------------------------- | ----------------------------------------- |
| `prd.md`             | `projectType: cli_tool`; NFR-S1 prohibits network listeners; no web FRs | PRD edits in Section 3A                   |
| `architecture.md`    | No HTTP layer, no `web/`, no embed strategy, no `internal/api/`         | Architecture delta in Section 3B          |
| `epics.md`           | Missing Epics 7 & 8                                                     | New epics in Section 3C                   |
| `sprint-status.yaml` | No Epic 7 or 8 entries                                                  | Updated sprint plan in Section 5          |
| `project-context.md` | States "strictly an application that will run on windows command line"  | Minor note; does not block implementation |


### Technical impact

- **New Go dependencies:** `github.com/go-chi/chi/v5` (HTTP router), stdlib `embed` (no `go get` needed)
- **New Go packages:** `cmd/serve.go`, `internal/api/tasks.go`, `internal/api/tasks_test.go`
- **New frontend project:** `web/` — Vite, React 18, TypeScript, TailwindCSS
- **No changes to existing `cmd/*` or `internal/**`** — fully additive
- **Build sequence:** `npm run build` (in `web/`) → `go build` embeds `web/dist`

---

## Section 3 — Detailed Change Proposals

### 3A — PRD Edits (`prd.md`)

> Handoff: queue `bmad-edit-prd` with this section as input after Epic 6 is confirmed closed. All edits are additive.

---

**3A-1 — Project Classification: update project type**

SECTION: Project Classification table, `Project type` row

OLD:

```
**CLI application** — local-first, single-process; Windows terminal I/O per `project-context`.
```

NEW:

```
**CLI application + Web application** — local-first; Windows CLI (Phases 1–2) plus a `todo serve` HTTP API with React web UI (Phase 3). Single-machine, no remote sync in v1.
```

---

**3A-2 — Executive Summary: acknowledge Phase 3**

SECTION: Executive Summary — after the sentence ending "...the non-interactive commands remain the primary interface and are unchanged."

ADD immediately after:

```
A **Phase 3** web interface (`todo serve`) exposes a REST API on localhost and serves a **React** single-page application, providing a browser-based GUI that reuses all existing domain and persistence logic; the CLI commands and TUI remain fully functional alongside the server.
```

---

**3A-3 — Product Scope → Growth Features: add Phase 3 entry**

SECTION: Growth Features (Post-MVP), after the Phase 2 TUI entry.

ADD:

```
- **Phase 3 — Web Interface:** `todo serve` subcommand starts a localhost HTTP server exposing a REST API (`/api/tasks`). A React + Vite single-page application is embedded in the binary and served from the root path, providing a browser GUI for viewing, creating, completing, and deleting tasks. Reuses all existing `internal/domain/`, `internal/store/`, and `internal/config/` packages. Defined in Epics 7 and 8.
```

---

**3A-4 — NFR-S1: carve out `todo serve`**

SECTION: Non-Functional Requirements → Security → NFR-S1

OLD:

```
The product does not open network listeners or send task content over the network as part of MVP scope unless explicitly added later.
```

NEW:

```
The product does not open network listeners in its CLI commands or send task content over the network. The exception is `todo serve` (Phase 3), which intentionally opens an HTTP listener on **localhost only** by default; external-facing binding requires explicit user configuration (see NFR-S4).
```

---

**3A-5 — Add NFR-S4: server binds localhost only**

SECTION: Non-Functional Requirements → Security, after NFR-S3.

ADD:

```
- **NFR-S4 (server locality):** `todo serve` binds to `127.0.0.1` (localhost) by default. Binding to `0.0.0.0` or a non-loopback interface requires explicit configuration via the `server.host` TOML config key. No authentication is required for the localhost-only default, consistent with the single-user, single-machine model.
```

---

**3A-6 — Add FRs 32–38: Web Interface**

SECTION: Functional Requirements — new subsection after FR31.

ADD:

```markdown
### Web Interface (Phase 3)

- **FR32:** The user can start a local HTTP server with `todo serve`; navigating to `http://localhost:{port}` in a browser loads the React web UI.
- **FR33:** In the web UI, the user can view the task list, including STATUS (OPEN / OVERDUE / DONE), description, created time, and complete-by time for each task.
- **FR34:** In the web UI, the user can filter the task list to: all tasks, incomplete only, completed only, and overdue incomplete only — matching the semantics of the CLI `list` filter flags.
- **FR35:** In the web UI, the user can create a new task by providing a description and complete-by time.
- **FR36:** In the web UI, the user can mark an incomplete task as complete, and a completed task as incomplete (toggle), matching the TUI's bidirectional toggle behaviour.
- **FR37:** In the web UI, the user can delete a single task. A confirmation step is required before deletion takes effect.
- **FR38:** Overdue incomplete tasks are visually distinct in the web UI via a text label (OVERDUE), consistent with the non-color-only principle of NFR-A2.
```

---

### 3B — Architecture Delta (`architecture.md`)

> Handoff: **do not re-run `bmad-create-architecture`**. Append the following delta section verbatim to `architecture.md` under a new top-level heading. The base architecture and the Epic 6 delta both remain the source of truth for their respective scopes.

---

**Append to `architecture.md`:**

```markdown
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


| Method   | Path                         | Action                                             | Success               |
| -------- | ---------------------------- | -------------------------------------------------- | --------------------- |
| `GET`    | `/api/tasks`                 | List tasks; optional `?filter=all                  | incomplete            |
| `POST`   | `/api/tasks`                 | Create task (`description`, `complete_by`)         | `201` + task JSON     |
| `PATCH`  | `/api/tasks/{id}/complete`   | Mark task done via `domain.Complete`               | `200` + updated task  |
| `PATCH`  | `/api/tasks/{id}/uncomplete` | Mark task incomplete via `domain.Uncomplete`       | `200` + updated task  |
| `DELETE` | `/api/tasks/{id}`            | Delete one task via `domain.Delete`                | `204`                 |
| `DELETE` | `/api/tasks`                 | Purge all; requires `{"confirm":"purge-all"}` body | `204`                 |
| `GET`    | `/health`                    | Liveness check                                     | `200 {"status":"ok"}` |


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

Times serialized in IST (RFC 3339), matching the CLI and on-disk format. `is_overdue` is computed server-side and included for convenience so the frontend does not need to re-implement the overdue rule.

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
6. `**is_overdue` computed server-side:** Handlers call `domain.IsOverdue(t, time.Now())` and include the result in the response; the frontend uses it directly.

```

---

### 3C — Epics Update (`epics.md`)

> Handoff: append the following two epics to `epics.md` after Epic 6. Do not modify any existing epic.

---

#### Epic 7: REST API Server — `todo serve`

Expose all task operations (list, create, complete, uncomplete, delete, purge) as a JSON REST API over HTTP, served from a new `todo serve` Cobra subcommand. Reuses all existing domain, store, and config packages without modification. Serves the embedded React frontend as static files from the root path in production.

**FRs covered:** FR32 (server launch), FR33–FR38 (via API surface)
**NFRs touched:** NFR-S4 (new — localhost binding), NFR-P1 (API response latency)
**New Go dependencies:** `github.com/go-chi/chi/v5`; stdlib `embed`

---

##### Story 7.1: `todo serve` Cobra subcommand, chi router scaffold, port/host config

As a **solo user**,
I want **`todo serve` to start a chi HTTP server on a configurable localhost address**,
So that **the API is accessible from a browser and all future handler stories have a working scaffold to plug into**.

**Acceptance Criteria:**

**Given** a built `todo.exe` binary
**When** the user runs `todo serve`
**Then** the server starts and listens on `127.0.0.1:8080` by default
**And** `GET /health` returns `200 OK` with body `{"status":"ok"}`
**And** port is configurable via `--port` flag and `server.port` TOML key; host via `server.host` TOML key (NFR-S4)
**And** the server logs its listen address to stdout on startup
**And** all existing `cmd/*_test.go` and `internal/**_test.go` tests still pass.

**Dev notes:** Wire `cmd/serve.go` into `rootCmd` via `init()`. Use `chi.NewRouter()`. Load config via existing `config.Load` to resolve `storePath`, port, and host.

---

##### Story 7.2: GET /api/tasks — list tasks with optional filter

As a **solo user**,
I want **the API to return all tasks (or a filtered subset) as JSON**,
So that **the React frontend can fetch and display the task list (FR33, FR34)**.

**Acceptance Criteria:**

**Given** a running `todo serve` and a populated task store
**When** the client calls `GET /api/tasks` (no filter)
**Then** all tasks are returned as a JSON array with the response shape defined in the architecture delta (`id`, `description`, `created_at`, `complete_by`, `is_completed`, `is_overdue`)
**And** `GET /api/tasks?filter=incomplete|completed|overdue|all` applies the same visibility semantics as the CLI `list` filter flags, delegating to `internal/domain/visibility.go`
**And** times are serialised in IST (RFC 3339)
**And** `is_overdue` is computed server-side via `domain.IsOverdue(t, time.Now())`
**And** `200` on success; `500` with `{"error":"..."}` on store load failure
**And** `internal/api/tasks_test.go` covers all four filter values and the empty-store case using `httptest.NewRecorder`.

---

##### Story 7.3: POST /api/tasks — create a task

As a **solo user**,
I want **to create a task via a POST request**,
So that **the web UI add-task form can submit new tasks (FR35)**.

**Acceptance Criteria:**

**Given** a running server
**When** the client calls `POST /api/tasks` with `{"description": "...", "complete_by": "..."}`
**Then** a new task is created via `domain.NewTask`, saved atomically via `store.Save`, and returned as `201 Created` with the full task JSON
**And** validation errors (empty description, missing/zero `complete_by`) return `400 Bad Request` with `{"error": "..."}`
**And** `complete_by` accepts RFC 3339 strings (IST or UTC — parsed and normalised to UTC internally)
**And** `httptest` unit tests cover success, empty-description, and zero-complete-by paths.

---

##### Story 7.4: PATCH /api/tasks/{id}/complete and /uncomplete — toggle completion

As a **solo user**,
I want **to mark a task done or undone via the API**,
So that **the web UI toggle button works in both directions (FR36)**.

**Acceptance Criteria:**

**Given** a task exists in the store
**When** the client calls `PATCH /api/tasks/{id}/complete`
**Then** the task is marked complete via `domain.Complete`, saved atomically, and returned as `200` with the updated task JSON
**When** the client calls `PATCH /api/tasks/{id}/uncomplete`
**Then** the task is marked incomplete via `domain.Uncomplete`, saved, and returned as `200`
**And** unknown `id` returns `404` with `{"error": "task not found"}`
**And** `httptest` unit tests cover complete, uncomplete, and not-found paths.

---

##### Story 7.5: DELETE /api/tasks/{id} — delete one task

As a **solo user**,
I want **to delete a single task via the API**,
So that **the web UI delete button works (FR37)**.

**Acceptance Criteria:**

**Given** a task exists in the store
**When** the client calls `DELETE /api/tasks/{id}`
**Then** the task is removed via `domain.Delete`, saved atomically, and the server returns `204 No Content`
**And** unknown `id` returns `404` with `{"error": "task not found"}`
**And** `httptest` unit tests cover success and not-found paths.

---

##### Story 7.6: DELETE /api/tasks — purge all tasks with confirmation token

As a **solo user**,
I want **to purge all tasks via the API only when a confirmation token is provided**,
So that **the web UI bulk-delete is protected against accidental invocation (FR17, FR37)**.

**Acceptance Criteria:**

**Given** a running server with tasks in the store
**When** the client calls `DELETE /api/tasks` with request body `{"confirm": "purge-all"}`
**Then** all tasks are removed, the store is saved atomically, and the server returns `204 No Content`
**And** missing or incorrect `confirm` value returns `400 Bad Request` with an explanation
**And** `httptest` unit tests cover confirmed-purge and missing/wrong-confirm paths.

---

##### Story 7.7: Embed compiled React build and serve static files from root

As a **solo user**,
I want **a single `todo serve` command to serve both the API and the React frontend**,
So that **I only need to run one process to use the web UI (FR32)**.

**Acceptance Criteria:**

**Given** `web/dist` exists (produced by `npm run build`)
**When** the developer runs `go build`
**Then** `web/dist` is embedded via `//go:embed all:web/dist` and `go build` succeeds
**When** the user runs `todo serve` and navigates to `http://localhost:8080` in a browser
**Then** the React SPA loads correctly (root `index.html` is served; assets resolve)
**And** all `/api/`* routes continue to work alongside the static file serving
**And** a `Makefile` target or `build.ps1` script documents the two-step build: `npm run build` → `go build`
**And** `web/dist` and `web/node_modules` are listed in `.gitignore`.

---

#### Epic 8: React Web UI

A Vite + React single-page application in `web/` that provides a browser-based GUI for all task operations. Fetches data from the Epic 7 REST API. Simple, clean design that mirrors the CLI feature set (list, add, complete/uncomplete, delete, filter by status). Overdue treatment follows the same non-color-only principle as the CLI (FR38 / NFR-A2 spirit).

**FRs covered:** FR32–FR38
**Tools:** React 18, TypeScript, Vite, TailwindCSS (optional utility styling)
**Prerequisite:** Story 7.1 must be done before Story 8.1; Stories 7.2–7.6 should be done before Stories 8.2–8.6.

---

##### Story 8.1: Vite + React + TypeScript scaffold in `web/` with dev proxy

As a **developer**,
I want **a working Vite + React + TypeScript project in `web/` that proxies `/api` to the Go server**,
So that **frontend development works without CORS configuration and `npm run build` produces the `web/dist` folder that Story 7.7 embeds**.

**Acceptance Criteria:**

**Given** Story 7.1 is done (Go server running on `:8080`)
**When** the developer runs `cd web && npm install && npm run dev`
**Then** Vite starts on `:5173`; the browser shows a "Todo App" heading; `GET /api/health` proxied through `:5173/api/health` returns `{"status":"ok"}`
**And** `npm run build` produces `web/dist/` with `index.html` and hashed asset files
**And** `vite.config.ts` contains the `/api` proxy rule pointing to `http://localhost:8080`
**And** `web/node_modules` and `web/dist` are added to `.gitignore`
**And** `package.json` and `package-lock.json` are committed.

**Dev notes:** Scaffold with `npm create vite@latest web -- --template react-ts`. Add TailwindCSS if desired following the official Vite + Tailwind guide. Confirm proxy by calling `/api/health` from the browser dev console.

---

##### Story 8.2: Task list view — fetch and display tasks with status labels and filter tabs

As a **solo user**,
I want **to see all my tasks in a table in the browser, with filter tabs for all / incomplete / completed / overdue**,
So that **I get the same task visibility as the CLI `list` command and its filter flags (FR33, FR34)**.

**Acceptance Criteria:**

**Given** `todo serve` is running and the store has a mix of tasks
**When** the user loads the web UI in a browser
**Then** tasks are fetched from `GET /api/tasks` and rendered in a table with columns: STATUS, ID, DESCRIPTION, CREATED (IST), COMPLETE-BY (IST)
**And** filter tabs (All / Incomplete / Completed / Overdue) call `GET /api/tasks?filter=...` and update the table
**And** the active filter tab is visually highlighted
**And** OVERDUE rows display the text label "OVERDUE" — not color alone (FR38 / NFR-A2 spirit)
**And** an empty state shows a friendly message when no tasks match the current filter
**And** a visible loading indicator is shown while the fetch is in flight
**And** a visible error message is shown if the API call fails.

---

##### Story 8.3: Add task form — description and complete-by input

As a **solo user**,
I want **to add a new task from the browser without opening a terminal**,
So that **I can capture tasks from any context where a browser is open (FR35)**.

**Acceptance Criteria:**

**Given** the web UI is loaded
**When** the user fills in the description field and a complete-by datetime, then submits the form
**Then** `POST /api/tasks` is called with the form values; on success, the new task appears in the task list without a full page reload
**And** the complete-by field defaults to today at 17:00 IST (matching the CLI's `EOB` sentinel concept)
**And** API validation errors (e.g. empty description) are displayed inline next to the relevant field
**And** the form clears on successful submission.

---

##### Story 8.4: Toggle task complete/uncomplete inline

As a **solo user**,
I want **to click a toggle on a task row to mark it done or undo it**,
So that **I can manage completion state without leaving the browser (FR36)**.

**Acceptance Criteria:**

**Given** the task list is displayed
**When** the user clicks the toggle (checkbox or button) on an incomplete task row
**Then** `PATCH /api/tasks/{id}/complete` is called; the row STATUS updates to DONE in the UI
**When** the user clicks the toggle on a completed task row
**Then** `PATCH /api/tasks/{id}/uncomplete` is called; the row STATUS reverts to OPEN or OVERDUE as appropriate
**And** the toggle is keyboard-accessible (focusable and operable with Enter/Space)
**And** a visible error is shown if the API call fails (row reverts to previous state).

---

##### Story 8.5: Delete task with confirmation

As a **solo user**,
I want **to delete a single task from the browser with a confirmation step**,
So that **I do not accidentally remove tasks (FR37)**.

**Acceptance Criteria:**

**Given** a task row is visible in the list
**When** the user clicks the delete button on a row
**Then** a confirmation prompt appears (browser `confirm()` dialog or an inline "Are you sure?" UI element)
**When** the user confirms
**Then** `DELETE /api/tasks/{id}` is called and the task is removed from the list without a full page reload
**When** the user cancels
**Then** no API call is made and the task remains in the list
**And** a visible error is shown if the DELETE call fails.

---

##### Story 8.6: Overdue visual treatment and web UI accessibility pass

As a **solo user**,
I want **overdue tasks to be visually distinct in the web UI using text, not just color**,
So that **the accessibility principle from NFR-A2 ("never color alone") is honoured in the browser UI too (FR38)**.

**Acceptance Criteria:**

**Given** the task list contains at least one overdue incomplete task
**When** the user views the list in any filter that includes it
**Then** the overdue row displays the text label "OVERDUE" in the STATUS column — not just a color change
**And** color (e.g. red text or background tint) may be applied additively but is never the sole overdue signal
**And** the UI is keyboard-navigable: filter tabs, add form fields, toggle buttons, and delete buttons are all reachable by Tab key
**And** each interactive element has a visible focus indicator
**And** the page is usable with browser forced-colors mode active (no information lost when color is overridden).

---

## Section 4 — Open Questions Resolution Record

All six open questions from Section 1 have been resolved (see the table in Section 1). No questions are formally deferred.

---

## Section 5 — Sprint Plan

### Philosophy

1. **Epic 7 scaffold first.** Story 7.1 (`todo serve` + chi + `/health`) must be done before any frontend work begins, so that the dev proxy is reachable.
2. **Parallel tracks after scaffolding.** Once 7.1 and 8.1 are done, API stories (7.2–7.6) and UI stories (8.2–8.6) can proceed in parallel, matching API and UI stories feature by feature.
3. **Story 7.7 (embed) last.** It requires `web/dist` to exist, which only happens after Story 8.1 (`npm run build` passes).

### Sprint plan table

| Phase | Action | Prerequisite |
|---|---|---|
| **A — Scaffold** | Story 7.1: `todo serve` + chi router + `/health` | — |
| | Story 8.1: Vite + React scaffold + dev proxy | 7.1 done |
| **B — Core API + UI (parallel)** | Story 7.2: `GET /api/tasks` + filter | 7.1 done |
| | Story 8.2: Task list view + filter tabs | 8.1 done + 7.2 done |
| | Story 7.3: `POST /api/tasks` | 7.2 done |
| | Story 8.3: Add task form | 8.2 done + 7.3 done |
| | Story 7.4: PATCH complete/uncomplete | 7.3 done |
| | Story 8.4: Toggle complete/uncomplete | 8.3 done + 7.4 done |
| | Story 7.5: `DELETE /api/tasks/{id}` | 7.4 done |
| | Story 8.5: Delete with confirmation | 8.4 done + 7.5 done |
| | Story 7.6: `DELETE /api/tasks` (purge) | 7.5 done |
| **C — Polish + Production build** | Story 8.6: Overdue visual treatment + a11y pass | 8.5 done |
| | Story 7.7: Embed React build; serve static files | 8.1 done + 7.6 done |
| | Mark Epic 7 done | All 7.1–7.7 done |
| | Mark Epic 8 done | All 8.1–8.6 done |

### Sprint status YAML additions (for `sprint-status.yaml`)

```yaml
  epic-7: backlog
  7-1-todo-serve-cobra-subcommand-chi-router-scaffold: backlog
  7-2-get-api-tasks-list-with-optional-filter: backlog
  7-3-post-api-tasks-create-a-task: backlog
  7-4-patch-api-tasks-id-complete-and-uncomplete: backlog
  7-5-delete-api-tasks-id-delete-one-task: backlog
  7-6-delete-api-tasks-purge-all-with-confirmation: backlog
  7-7-embed-react-build-and-serve-static-files: backlog
  epic-7-retrospective: optional

  epic-8: backlog
  8-1-vite-react-typescript-scaffold-with-dev-proxy: backlog
  8-2-task-list-view-fetch-display-filter-tabs: backlog
  8-3-add-task-form-description-and-complete-by: backlog
  8-4-toggle-task-complete-uncomplete-inline: backlog
  8-5-delete-task-with-confirmation: backlog
  8-6-overdue-visual-treatment-and-accessibility-pass: backlog
  epic-8-retrospective: optional
```

---

## Section 6 — Implementation Handoff

### Scope classification

**Major** — new Epics 7 & 8 + PRD edits + architecture delta + new Go and frontend dependencies.

### Handoff routing


| Deliverable                      | Recipient                                                   | Notes                                                                          |
| -------------------------------- | ----------------------------------------------------------- | ------------------------------------------------------------------------------ |
| PRD edits (Section 3A)           | `bmad-edit-prd`                                             | All 6 edit proposals; run in a fresh context                                   |
| Architecture delta (Section 3B)  | Dev (manual append)                                         | Append verbatim to `architecture.md`; do not re-run `bmad-create-architecture` |
| Epics 7 & 8 (Section 3C)         | Dev (manual append)                                         | Append verbatim to `epics.md` after Epic 6                                     |
| Sprint status update (Section 5) | Dev (manual)                                                | Append YAML block to `sprint-status.yaml`                                      |
| Epic 7 dev                       | `bmad-create-story` → `bmad-dev-story` → `bmad-code-review` | Start with Story 7.1 in a fresh context                                        |
| Epic 8 dev                       | `bmad-create-story` → `bmad-dev-story` → `bmad-code-review` | Start with Story 8.1 after 7.1 is done                                         |


### Success criteria for this proposal

This proposal is considered complete when:

1. [x] Names the change "Web Interface" and references the user's request.
2. [x] Corrects Epic 6 disposition — confirmed done (not deferred).
3. [x] Lists all PRD sections to edit with before/after text (3A-1 through 3A-6).
4. [x] Provides architecture delta content (not a full re-run).
5. [x] Defines Epic 7 with 7 stories (7.1–7.7) and Epic 8 with 6 stories (8.1–8.6).
6. [x] Resolves all 6 open questions with recorded decisions.
7. [x] Provides sprint YAML additions ready to paste.

---

*Correct Course workflow complete, prabath! Next step: run `bmad-create-story` for Story 7.1 (`todo serve` scaffold) in a fresh context window to kick off Epic 7.*