# Epic 7 Context: REST API Server — `todo serve`

<!-- Compiled from planning artifacts. Edit freely. Regenerate with compile-epic-context if planning docs change. -->

## Goal

Expose all task operations (list, create, complete, uncomplete, delete, purge) as a JSON REST API over HTTP, served from a new `todo serve` Cobra subcommand. Reuses all existing domain, store, and config packages without modification. In its final story, the server also serves an embedded React frontend as static files from the root path — enabling a single `todo serve` command to run the complete web interface.

## Stories

- Story 7.1: `todo serve` Cobra subcommand, chi router scaffold, port/host config
- Story 7.2: GET /api/tasks — list tasks with optional filter
- Story 7.3: POST /api/tasks — create a task
- Story 7.4: PATCH /api/tasks/{id}/complete and /uncomplete — toggle completion
- Story 7.5: DELETE /api/tasks/{id} — delete one task
- Story 7.6: DELETE /api/tasks — purge all tasks with confirmation token
- Story 7.7: Embed compiled React build and serve static files from root

## Requirements & Constraints

- Server listens on `127.0.0.1:8080` by default; configurable via `--port` flag and `server.port` / `server.host` TOML keys.
- All API times serialised in IST (RFC 3339); `is_overdue` computed server-side via `domain.IsOverdue(t, time.Now())`.
- Task JSON response shape: `id`, `description`, `created_at`, `complete_by`, `is_completed`, `is_overdue`.
- All error responses: `{"error": "<message>"}` with appropriate 4xx/5xx HTTP status.
- `DELETE /api/tasks` (purge) requires body `{"confirm": "purge-all"}`; missing/wrong confirm → 400.
- `web/dist` must exist at `go build` time for `//go:embed`; Story 7.7 creates a minimal placeholder until Epic 8 builds the real frontend.
- NFR-S4: default binding to localhost only; no auth required for this scope.

## Technical Decisions

- **Router:** `github.com/go-chi/chi/v5` — clean `{id}` path parameter extraction, no-magic middleware chaining. Add via `go get github.com/go-chi/chi/v5`.
- **Per-request lock pattern:** each handler does `store.Load → domain.Mutate → store.Save`, acquiring and releasing flock per request — safe for single-user localhost, identical to CLI `RunE` functions.
- **No autosave runner** in the server path; the autosave runner is TUI-specific (Epic 6).
- **Static file serving:** `//go:embed all:web/dist` in `cmd/serve.go`; chi `FileServer` for `/*`; `/api/*` routes registered before the file server so they take precedence.
- **Config extension:** add `Server struct { Port int; Host string }` to `internal/config/config.go` with defaults `127.0.0.1:8080`. TOML key `[server]`.
- **Handler location:** all handlers in `internal/api/tasks.go`; chi router wired in `cmd/serve.go`. Handler struct receives `storePath string` injected by `cmd/serve.go`.
- **IST serialisation:** handlers marshal task times through the same `domain.MarshalTaskJSON` path; for API responses, build a response struct with pre-formatted RFC 3339 IST strings (reuse `internal/timezone.IST()`).

## UX & Interaction Patterns

- `todo serve` logs its listen address to stdout on startup: `Listening on http://127.0.0.1:8080`
- `GET /health` → `{"status":"ok"}` — used by browser/frontend to verify server is alive.
- Filter param: `?filter=all|incomplete|completed|overdue` delegates to `internal/domain/visibility.go`.

## Cross-Story Dependencies

- Story 7.1 must complete before 7.2–7.7 (all handlers register on the router from 7.1).
- Story 7.7 requires `web/dist/` to exist at compile time; a placeholder `index.html` is created in 7.7 itself.
- Epic 8 (deferred) replaces the placeholder `web/dist` with the real Vite + React build.
- `domain.Uncomplete` (from Epic 6 Story 6.4) already exists — Story 7.4 uses it directly.
- `domain.RemoveTaskByID` already exists — Story 7.5 uses it directly.
