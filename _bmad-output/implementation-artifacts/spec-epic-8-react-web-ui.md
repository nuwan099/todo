---
title: 'Epic 8: React Web UI'
type: 'feature'
created: '2026-05-01'
status: 'in-review'
baseline_commit: '4e5599c2399a04fb3a56e3e8fdcf40ad8024870e'
context:
  - '_bmad-output/implementation-artifacts/epic-8-context.md'
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Problem:** The todo app has a REST API (Epic 7) but no browser-based interface; users must use the CLI or craft raw HTTP requests to manage tasks.

**Approach:** Build a Vite + React + TypeScript SPA in `web/` that calls the Epic 7 API for all task operations (list, add, complete/uncomplete, delete, filter). The production build is embedded into the Go binary so `todo serve` serves both API and UI from a single process.

## Boundaries & Constraints

**Always:**
- All data comes from the Epic 7 REST API — no direct store access from the frontend.
- Use `is_overdue` from the API response; never reimplement the overdue rule in the frontend.
- Display "OVERDUE" as a text label on overdue rows — color alone is never the sole signal (NFR-A2).
- `npm run build` must produce `web/dist/` that `go build` embeds via the existing `//go:embed all:web/dist` in `web.go`.
- All interactive elements (tabs, form, toggle, delete) are keyboard-accessible.
- Re-fetch tasks after every successful mutation (no optimistic UI needed for v1).

**Ask First:** Adding any new Go dependencies or changing the Go server behaviour.

**Never:**
- Auth, user accounts, or session management.
- Duplicating overdue logic from `internal/domain/` in TypeScript.
- Modifying any existing Go files (the server is complete; the SPA only calls it).
- Using a state management library (Redux, Zustand, etc.) — local React state in `App.tsx` is sufficient.

## I/O & Edge-Case Matrix

| Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----------|--------------|---------------------------|----------------|
| Initial load | Browser opens `/` | Tasks fetched with `?filter=incomplete` (default); table renders | Error banner if fetch fails |
| Filter change | User clicks "Overdue" tab | GET `/api/tasks?filter=overdue`; table re-renders; active tab highlighted | Error banner; table unchanged |
| Add task — success | Valid description + complete_by, submit | POST `/api/tasks`; form clears; task list re-fetches and new task appears | — |
| Add task — empty description | Submit with blank description field | 400 from API; inline error shown next to field; form stays open | Client-side pre-validate: disable submit if empty |
| Add task — missing complete_by | Submit without complete_by | 400 from API; inline error shown | Default value (today 17:00) prevents this in practice |
| Toggle to complete | Click toggle on incomplete row | PATCH `/{id}/complete`; row updates to DONE after re-fetch | Error shown; row stays unchanged |
| Toggle to uncomplete | Click toggle on completed row | PATCH `/{id}/uncomplete`; row updates to OPEN/OVERDUE after re-fetch | Error shown; row stays unchanged |
| Delete — confirmed | Click delete, confirm dialog | DELETE `/{id}`; task removed from list after re-fetch | Error shown; task stays in list |
| Delete — cancelled | Click delete, cancel dialog | No API call; task stays | — |
| Empty state | No tasks match current filter | Friendly message: "No tasks. Try adding one." (or filter-appropriate message) | — |
| Overdue row | `is_overdue: true` in response | Row displays "OVERDUE" text label; may also use color | Color never the sole signal |

</frozen-after-approval>

## Code Map

- `web/package.json` -- npm project manifest; scripts: dev, build, preview
- `web/vite.config.ts` -- Vite config with `/api` dev proxy → `http://localhost:8080`
- `web/tsconfig.json` + `web/tsconfig.app.json` -- TypeScript compiler config
- `web/index.html` -- SPA entry point (replaces the placeholder from Story 7.7)
- `web/src/main.tsx` -- React 18 `createRoot` entry
- `web/src/App.tsx` -- Root component; owns `tasks`, `filter`, `loading`, `error` state
- `web/src/api/client.ts` -- Typed fetch wrappers for all REST endpoints
- `web/src/components/FilterTabs.tsx` -- Tab bar: All / Incomplete / Completed / Overdue
- `web/src/components/TaskList.tsx` -- Table wrapper; renders `TaskRow` per task
- `web/src/components/TaskRow.tsx` -- Single row: STATUS, description, dates, toggle, delete
- `web/src/components/AddTaskForm.tsx` -- Form: description + datetime-local; defaults to today 17:00
- `web/src/types.ts` -- Shared `Task` interface mirroring the Go `taskResponse` shape
- `web/tailwind.config.js` + `web/postcss.config.js` -- Tailwind CSS config
- `web/src/index.css` -- Tailwind base/components/utilities directives

## Tasks & Acceptance

**Execution:**

Story 8.1 — Scaffold:
- [x] `web/` -- scaffold with `npm create vite@latest web -- --template react-ts`; install and configure Tailwind CSS v3; add dev proxy in `vite.config.ts`; confirm `npm run build` produces `web/dist/` -- project foundation
- [x] `web/src/types.ts` -- define `Task` interface and `FilterValue` type -- shared types
- [x] `web/src/api/client.ts` -- typed fetch wrappers: `listTasks(filter)`, `createTask(body)`, `completeTask(id)`, `uncompleteTask(id)`, `deleteTask(id)`, `purgeTasks()` -- API client

Story 8.2 — Task list + filter tabs:
- [x] `web/src/App.tsx` -- fetch tasks on mount and on filter change; hold `tasks`, `filter`, `loading`, `error` state; pass down to children -- root state owner
- [x] `web/src/components/FilterTabs.tsx` -- render four tabs; highlight active; call `onFilterChange` prop -- filter UX
- [x] `web/src/components/TaskList.tsx` -- render table with columns: STATUS, DESCRIPTION, CREATED, DUE, actions; empty-state message when no tasks -- list view
- [x] `web/src/components/TaskRow.tsx` -- render one row; show "OVERDUE" / "DONE" / "OPEN" STATUS text; format IST dates; toggle button; delete button -- task row

Story 8.3 — Add task form:
- [x] `web/src/components/AddTaskForm.tsx` -- controlled form: description text input + datetime-local (default today 17:00 local); on submit: convert datetime to RFC 3339, call `createTask`, re-fetch on success, show inline error on 400 -- add UX

Story 8.4 — Toggle completion:
- [x] `web/src/components/TaskRow.tsx` -- wire toggle button to `completeTask(id)` or `uncompleteTask(id)` based on `is_completed`; re-fetch list on success; show error banner on failure; button keyboard-accessible -- toggle UX

Story 8.5 — Delete with confirmation:
- [x] `web/src/components/TaskRow.tsx` -- wire delete button: show `window.confirm()` dialog; if confirmed call `deleteTask(id)` then re-fetch; show error on failure; button keyboard-accessible -- delete UX

Story 8.6 — Overdue treatment + accessibility:
- [x] `web/src/components/TaskRow.tsx` -- verify "OVERDUE" text label renders on overdue rows in all filters; apply Tailwind color (e.g. `text-red-600`) additively; ensure toggle and delete buttons have `aria-label` attributes -- accessibility pass
- [x] `web/src/components/FilterTabs.tsx` -- ensure tabs are `<button>` elements with visible focus ring; `aria-selected` on active tab -- tab accessibility
- [x] `web/src/components/AddTaskForm.tsx` -- ensure submit button is keyboard-reachable; labels on all form fields; inline error messages linked via `aria-describedby` -- form accessibility

**Acceptance Criteria:**
- Given `todo serve` running and `npm run dev` in `web/`, when browser opens `http://localhost:5173`, then the task list loads with incomplete tasks shown by default.
- Given the task list is displayed, when the user clicks a filter tab, then tasks re-fetch and only matching tasks appear; the active tab is visually highlighted.
- Given the add form, when the user enters a description and complete-by time and submits, then a new task appears in the list; the form clears on success.
- Given a task row, when the user clicks the toggle button, then the task's completion state flips and the row STATUS updates on re-render.
- Given a task row, when the user clicks delete and confirms, then the task is removed; when they cancel, no change occurs.
- Given an overdue task, when viewed in any filter that includes it, then the STATUS column shows "OVERDUE" as text (not color alone).
- Given `npm run build`, when it completes, then `web/dist/index.html` exists and `go build . ` succeeds (embedding the dist).
- Given `todo serve` with the production build, when browser navigates to `http://localhost:8080`, then the full UI loads and all operations work.

## Design Notes

**datetime-local → RFC 3339 conversion:**
```ts
// Convert browser datetime-local value to RFC 3339 with local offset
const toRFC3339 = (local: string) => new Date(local).toISOString();
// Note: toISOString() returns UTC. For IST consistency the server stores in UTC anyway.
// The Go API accepts any RFC 3339 value and normalises to UTC internally.
```

**STATUS badge pattern:**
```tsx
const statusLabel = task.is_completed ? 'DONE'
  : task.is_overdue ? 'OVERDUE'
  : 'OPEN';
const statusClass = task.is_overdue && !task.is_completed ? 'text-red-600 font-semibold' : '';
// Always render text label; color is additive only.
<span className={statusClass}>{statusLabel}</span>
```

**Re-fetch pattern (no optimistic UI):**
After every mutation, call the same `fetchTasks(currentFilter)` that initial load uses. Simple and correct for a single-user localhost app.

## Verification

**Commands:**
- `cd web && npm install` -- expected: installs without errors
- `cd web && npm run build` -- expected: `web/dist/index.html` and hashed assets produced
- `go build -o todo.exe .` -- expected: compiles without errors (web/dist embedded)
- `cd web && npm run dev` (with `todo serve` running) -- expected: browser at `:5173` shows task UI, `/api/health` returns `{"status":"ok"}`

**Manual checks:**
- Load `:5173`; confirm tasks render; click each filter tab; add a task; toggle completion; delete a task with confirm + cancel; verify OVERDUE label appears on overdue tasks
- Load `:8080` after `go build` + `todo serve`; confirm full UI works from embedded build

## Spec Change Log

| Date | Change |
|------|--------|
| 2026-05-01 | Status → in-review; all stories implemented; `npm run build` and `go build` both pass |
