# Epic 8 Context: React Web UI

<!-- Compiled from planning artifacts. Edit freely. Regenerate with compile-epic-context if planning docs change. -->

## Goal

Build a Vite + React + TypeScript SPA in `web/` that gives users a browser-based GUI for all task operations (list, add, complete/uncomplete, delete, filter). Fetches exclusively from the Epic 7 REST API. The production build is embedded into the Go binary by `//go:embed all:web/dist` so `todo serve` is the only process needed. Overdue treatment follows the same non-color-only rule as the CLI (text label "OVERDUE" always present, color is additive only).

## Stories

- Story 8.1: Vite + React + TypeScript scaffold with dev proxy
- Story 8.2: Task list view — fetch, display, filter tabs
- Story 8.3: Add task form — description and complete-by input
- Story 8.4: Toggle task complete/uncomplete inline
- Story 8.5: Delete task with confirmation
- Story 8.6: Overdue visual treatment and web UI accessibility pass

## Requirements & Constraints

- All task data comes from the Epic 7 REST API (`/api/tasks`, `/api/tasks/{id}`, etc.). No direct store access.
- Times in the API responses are already in IST RFC 3339; display them as-is or format for readability.
- `is_overdue` is computed server-side and included in every task response — the UI must not reimplement this rule.
- Status label "OVERDUE" must always appear as text for overdue tasks; color is never the sole signal (NFR-A2 spirit / FR38).
- The Vite dev proxy (`/api → http://localhost:8080`) means no CORS config is needed on the Go server.
- `npm run build` must produce `web/dist/index.html` plus hashed asset files. `go build` embeds `web/dist` via the existing `//go:embed all:web/dist` directive in `web.go`.
- `web/node_modules/` and `web/dist/` are already in `.gitignore`; `build.ps1` already documents the two-step build. Both stay as-is.
- No auth, no user accounts, no multi-user concerns.

## Technical Decisions

**Stack:** `npm create vite@latest web -- --template react-ts` scaffolds the project. Add TailwindCSS v3 for utility styling. TypeScript strict mode.

**API client (`web/src/api/client.ts`):** Thin typed fetch wrappers. One function per endpoint. Returns `Promise<T>` or throws with a structured error. Consuming components handle loading/error state.

**Task type:** Mirror the Go `taskResponse` shape:
```ts
interface Task {
  id: string;
  description: string;
  created_at: string;
  complete_by?: string;
  is_completed: boolean;
  is_overdue: boolean;
}
```

**Component tree:**
```
App.tsx
  FilterTabs.tsx      ← tab bar: All / Incomplete / Completed / Overdue
  TaskList.tsx        ← table / list of TaskRow
    TaskRow.tsx       ← one row: status badge, id, description, dates, toggle, delete
  AddTaskForm.tsx     ← form: description + datetime-local + submit
```

**State management:** Local React state in `App.tsx` (`tasks`, `filter`, `loading`, `error`). No external state library. Re-fetch after any mutation (optimistic UI is out of scope).

**complete_by input:** Use `<input type="datetime-local">`. Default value: today at 17:00 local time. The value is converted to RFC 3339 before the POST.

**Dev proxy:** `vite.config.ts` proxies `/api` → `http://localhost:8080`.

## UX & Interaction Patterns

- Filter tabs change `?filter=` on `GET /api/tasks`; active tab is visually highlighted.
- Each task row shows: STATUS badge (text: OPEN / OVERDUE / DONE), truncated description, created_at, complete_by, a toggle button, and a delete button.
- Toggle button: checkbox or ✓/↩ icon. Calls `PATCH /{id}/complete` or `PATCH /{id}/uncomplete`. Row updates after API response.
- Delete button shows a confirmation (inline "Are you sure?" or browser `confirm()`), then calls `DELETE /{id}`. Row removed after API response.
- Loading indicator during API calls (spinner or disabled state on buttons).
- Error messages shown inline (near the form or at the top of the list).
- Empty state: friendly message when no tasks match the filter.
- All interactive elements (tabs, form fields, buttons) are keyboard-accessible via Tab/Enter/Space.

## Cross-Story Dependencies

- Story 8.1 must be done first (scaffold, proxy, `npm run build` working) — all other stories build on it.
- Stories 8.2–8.6 can be implemented sequentially in order; each builds on the previous.
- Story 8.6 is the polish/accessibility pass — can be done last after core functionality works.
- **External:** Epic 7 REST API (all endpoints) must be running for dev and integration testing. Epic 7 is complete (commit `1ecdebe`).
