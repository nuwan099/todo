---

## title: 'Epic 7: REST API Server — todo serve'

type: 'feature'
created: '2026-05-01'
status: 'done'
baseline_commit: '21fc327fa8ca3b928afb6e66c09d048fd1826dd0'
context:

- '_bmad-output/implementation-artifacts/epic-7-context.md'

## Intent

**Problem:** All task operations require CLI commands; there is no HTTP interface for web-based or programmatic access.

**Approach:** Add a `todo serve` Cobra subcommand backed by a chi HTTP router that exposes all task operations as a JSON REST API, extending the config struct with `[server]` TOML keys, and embedding a compiled React build (placeholder until Epic 8) for single-binary distribution.

## Boundaries & Constraints

**Always:**

- Reuse existing `internal/domain`, `internal/store`, `internal/config`, `internal/timezone` packages unchanged.
- Per-request lock pattern: `store.Load → domain.Mutate → store.Save` per handler call (same as CLI `RunE`).
- All API times in IST (RFC 3339); `is_overdue` computed server-side via `domain.IsOverdue(t, time.Now())`.
- Default binding: `127.0.0.1:8080` (NFR-S4 localhost-only).
- Error responses always JSON: `{"error": "..."}` with appropriate status code.
- `web/dist` directory must exist at `go build` time; Story 7.7 creates a minimal placeholder.
- All existing `go test ./...` must continue to pass after each story.

**Ask First:** Changing the default listen address away from localhost.

**Never:**

- Authentication, rate limiting, or CORS headers (out of scope for localhost v1).
- Autosave runner in the server path (TUI-only concern from Epic 6).
- Duplicating visibility or overdue logic in handlers (delegate to `internal/domain/visibility.go`).
- Calling `store.Save` directly from outside `internal/api/` handlers (no bypassing the store layer).

## I/O & Edge-Case Matrix


| Scenario          | Input / State                                        | Expected Output / Behavior                                          | Error Handling                                           |
| ----------------- | ---------------------------------------------------- | ------------------------------------------------------------------- | -------------------------------------------------------- |
| Health check      | `GET /health`                                        | `200 {"status":"ok"}`                                               | N/A                                                      |
| List all tasks    | `GET /api/tasks` (store populated)                   | `200` JSON array; each task includes `is_overdue`                   | `500 {"error":"..."}` on store load failure              |
| List with filter  | `GET /api/tasks?filter=incomplete`                   | `200` only incomplete tasks (delegates to `domain.IncompleteTasks`) | `400` on unknown filter value                            |
| Create task       | `POST /api/tasks` valid body                         | `201` with new task JSON                                            | `400` on empty description or missing/zero `complete_by` |
| Toggle complete   | `PATCH /api/tasks/{id}/complete` on incomplete task  | `200` with updated task (`is_completed=true`)                       | `404` if id not found                                    |
| Toggle uncomplete | `PATCH /api/tasks/{id}/uncomplete` on completed task | `200` with updated task (`is_completed=false`)                      | `404` if id not found                                    |
| Delete one        | `DELETE /api/tasks/{id}` on known id                 | `204 No Content`                                                    | `404` if id not found                                    |
| Purge confirmed   | `DELETE /api/tasks` body `{"confirm":"purge-all"}`   | `204 No Content`; store saved with empty tasks                      | `400` if confirm missing or wrong                        |
| Serve static      | `GET /` with embedded `web/dist/index.html`          | `200` serves placeholder HTML                                       | N/A                                                      |


## Code Map

- `internal/config/config.go` -- extend Config with `Server struct { Port int; Host string }`; defaults 8080 / "127.0.0.1"
- `cmd/serve.go` -- new: Cobra `serve` subcommand; builds chi router, registers handlers, `//go:embed all:web/dist`, `http.ListenAndServe`
- `internal/api/tasks.go` -- new: `Handler` struct with `storePath`; all 6 REST handlers
- `internal/api/tasks_test.go` -- new: `httptest.NewRecorder` tests for all handlers, all filter values, error paths
- `internal/api/middleware.go` -- new: JSON `Content-Type` response header middleware
- `web/dist/index.html` -- new placeholder: minimal stub HTML served from root until Epic 8
- `.gitignore` -- extend: `web/node_modules/`, `web/dist/` (dist re-added via build script for production)
- `build.ps1` -- new: two-step build (`npm run build` in `web/` then `go build -o todo.exe .`)

## Tasks & Acceptance

**Execution:**

Story 7.1 — Scaffold:

- `internal/config/config.go` -- add `Server struct { Port int; Host string }` with mapstructure tags; add to `Config`; update `Validate` (port 1–65535) -- new config keys for server
- `cmd/serve.go` -- new file: parse config, build `chi.NewRouter()`, mount JSON middleware, `GET /health`, log listen address to stdout, `http.ListenAndServe`; wire into `rootCmd` via `init()` -- scaffold
- `go.mod / go.sum` -- run `go get github.com/go-chi/chi/v5` to add chi dependency -- new dep

Story 7.2 — List tasks:

- `internal/api/tasks.go` -- `Handler` struct; `ListTasks` handler: `store.Load`, apply filter via `domain` visibility functions, build response with `is_overdue`, `json.Marshal` → 200 -- GET /api/tasks

Story 7.3 — Create task:

- `internal/api/tasks.go` -- `CreateTask` handler: decode body, `domain.NewTask`, `store.Save` → 201 with full task JSON; 400 on validation errors -- POST /api/tasks

Story 7.4 — Toggle completion:

- `internal/api/tasks.go` -- `CompleteTask` / `UncompleteTask` handlers: `store.Load`, find task, `domain.Complete` / `domain.Uncomplete`, save → 200; 404 if not found -- PATCH endpoints

Story 7.5 — Delete one:

- `internal/api/tasks.go` -- `DeleteTask` handler: `store.Load`, `domain.RemoveTaskByID`, `store.Save` → 204; 404 if not found -- DELETE /{id}

Story 7.6 — Purge all:

- `internal/api/tasks.go` -- `PurgeTasks` handler: decode confirm token, clear tasks, `store.Save` → 204; 400 if wrong/missing -- DELETE /api/tasks

Story 7.7 — Static file embed:

- `web.go` (root package) -- `//go:embed all:web/dist` + `fs.Sub` → sets `cmd.WebFS` before Execute(); avoids `../` in embed path -- single-binary static serving
- `cmd/serve.go` -- `WebFS fs.FS` package var; chi `FileServer` for `/`* after `/api` routes -- static file serving
- `web/dist/index.html` -- create minimal placeholder HTML -- compile-time embed stub
- `.gitignore` -- add `web/node_modules/` and `web/dist/` entries -- keep build artifacts out of git
- `build.ps1` -- new PowerShell build script: `cd web; npm run build; cd ..; go build -o todo.exe .` -- documented two-step build

Tests (woven throughout 7.2–7.6):

- `internal/api/tasks_test.go` -- httptest tests: all four filter values, empty-store case, create success/validation-fail, complete/uncomplete/not-found, delete/not-found, purge confirmed/wrong-token -- full handler coverage

**Acceptance Criteria:**

- Given a running `todo serve`, when `GET /health`, then `200 {"status":"ok"}` and listen address logged to stdout on startup.
- Given `GET /api/tasks?filter=incomplete|completed|overdue|all`, tasks filtered via `internal/domain/visibility.go`; unknown filter → 400.
- Given `POST /api/tasks` with valid JSON, then `201` with full task JSON including `is_overdue`; empty description or missing `complete_by` → `400`.
- Given `PATCH /{id}/complete` on known id, then `200` with `is_completed:true`; unknown id → `404`.
- Given `DELETE /{id}` on known id, then `204`; unknown id → `404`.
- Given `DELETE /api/tasks` with `{"confirm":"purge-all"}`, then `204`; missing or wrong confirm → `400`.
- Given `go build .`, compiles successfully with `web/dist` placeholder embedded.
- Given `go test ./...`, all existing and new tests pass.

## Design Notes

**Response task struct** — handlers build a `taskResponse` struct (not `domain.Task` directly) to include the computed `is_overdue` field:

```go
type taskResponse struct {
    ID          string `json:"id"`
    Description string `json:"description"`
    CreatedAt   string `json:"created_at"`   // IST RFC 3339
    CompleteBy  string `json:"complete_by,omitempty"`
    IsCompleted bool   `json:"is_completed"`
    IsOverdue   bool   `json:"is_overdue"`
}
```

Times formatted via `t.CreatedAt.In(timezone.IST()).Format(time.RFC3339)`.

**Filter param mapping:**


| `?filter=`                     | Domain function                          |
| ------------------------------ | ---------------------------------------- |
| `incomplete` (default / empty) | `domain.IncompleteTasks`                 |
| `completed`                    | `domain.CompletedTasks`                  |
| `overdue`                      | `domain.OverdueTasks(tasks, time.Now())` |
| `all`                          | no filter                                |


## Verification

**Commands:**

- `go get github.com/go-chi/chi/v5` -- expected: added to go.mod/go.sum
- `go build -o todo.exe .` -- expected: compiles without errors (web/dist placeholder present)
- `go test ./...` -- expected: all tests pass, no regressions
- `go vet ./...` -- expected: no issues

## Suggested Review Order

**Entry point — HTTP server wiring**

- Chi router wired: /health, /api/tasks group, / file server; embed guard first
`[serve.go:51](../../cmd/serve.go#L51)`
- embed.FS in root package (avoids `../` restriction); sets `cmd.WebFS` via init()
`[web.go:1](../../web.go#L1)`

**Domain — config extension**

- `Server{Host,Port}` added; `ServerAddr()` with 127.0.0.1:8080 defaults; port range validation
`[config.go:18](../../internal/config/config.go#L18)`

**API handlers**

- `Handler` + `taskResponse`; `toResponse()` formats IST RFC 3339, computes `is_overdue`
`[tasks.go:28](../../internal/api/tasks.go#L28)`
- `writeJSON` sets Content-Type + status; 204 endpoints call `w.WriteHeader` directly, keeping clean no-body responses
`[tasks.go:61](../../internal/api/tasks.go#L61)`
- `ListTasks` filter switch — delegates to domain visibility functions
`[tasks.go:73](../../internal/api/tasks.go#L73)`
- `CreateTask` — RFC 3339 parse, domain.NewTask, append+save → 201
`[tasks.go:100](../../internal/api/tasks.go#L100)`
- `CompleteTask` / `UncompleteTask` — load→find→mutate→save per-request
`[tasks.go:134](../../internal/api/tasks.go#L134)`
- `DeleteTask` / `PurgeTasks` — 204 No Content; purge requires `{"confirm":"purge-all"}`
`[tasks.go:165](../../internal/api/tasks.go#L165)`

**Tests**

- Full httptest suite: all 4 filter values, is_overdue field, create success + 3 × 400, complete/uncomplete/not-found, delete/not-found, purge confirmed + wrong-token + empty-body
`[tasks_test.go:1](../../internal/api/tasks_test.go#L1)`

**Peripherals**

- `serve` added to root.go Commands list; lock/conflict wording updated to satisfy existing tests
`[root.go:26](../../cmd/root.go#L26)`
- Completion test helper updated to filter Cobra's directive line from stderr
`[completion_test.go:62](../../cmd/completion_test.go#L62)`
- `web/dist/index.html` placeholder to satisfy `//go:embed all:web/dist` at build time
`[index.html:1](../../web/dist/index.html#L1)`
- `.gitignore` updated: `web/node_modules/` and `web/dist/` excluded
`[.gitignore:11](../../.gitignore#L11)`
- Two-step PowerShell build script with `-SkipWeb` switch
`[build.ps1:1](../../build.ps1#L1)`

## Spec Change Log

