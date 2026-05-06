---
story: 8-7
title: "Dark mode — default theme with user toggle and localStorage persistence"
epic: 8
status: done
completed: 2026-05-01
---

# Story 8.7: Dark mode — default theme with user toggle and localStorage persistence

## Overview

Added dark mode as the default theme for the React web UI. The user can toggle between dark and light with a button in the header; the preference persists in `localStorage` across sessions. Implemented using Tailwind CSS `darkMode: 'class'` — no additional library or context provider required.

## Files Changed

| File | Change |
|---|---|
| `web/tailwind.config.js` | Added `darkMode: 'class'` |
| `web/src/App.tsx` | Dark mode state (default `true`), `useEffect` to toggle `document.documentElement.classList`, theme toggle button in header, `dark:` variants on all layout shells and error alert |
| `web/src/components/AddTaskForm.tsx` | `dark:` variants on form container, heading, error text, both inputs, submit button |
| `web/src/components/FilterTabs.tsx` | `dark:` variants on tab container border, active tab, inactive tab hover states |
| `web/src/components/TaskList.tsx` | `dark:` variants on loading, empty state, and table header row |
| `web/src/components/TaskRow.tsx` | `dark:` variants on row border/hover, status colors, ID, description, dates, toggle and delete buttons |

## Implementation Details

### Theme strategy

Tailwind's `darkMode: 'class'` activates all `dark:*` utility classes when the `dark` class is present on `<html>`. `App.tsx` owns the state:

```tsx
const [dark, setDark] = useState<boolean>(() => {
  const saved = localStorage.getItem('theme');
  return saved !== null ? saved === 'dark' : true; // default: dark
});

useEffect(() => {
  document.documentElement.classList.toggle('dark', dark);
  localStorage.setItem('theme', dark ? 'dark' : 'light');
}, [dark]);
```

### Color palette

| Surface | Light | Dark |
|---|---|---|
| Page background | `bg-gray-50` | `dark:bg-gray-900` |
| Cards / header | `bg-white` | `dark:bg-gray-800` |
| Borders | `border-gray-200` | `dark:border-gray-700` |
| Body text | `text-gray-900` | `dark:text-gray-100` |
| Muted text | `text-gray-500` | `dark:text-gray-400` |
| OVERDUE status | `text-red-600` | `dark:text-red-400` |
| DONE status | `text-gray-400` | `dark:text-gray-500` |
| OPEN status | `text-green-700` | `dark:text-green-400` |
| Inputs | `bg-white border-gray-300` | `dark:bg-gray-700 dark:border-gray-600` |
| Row hover | `hover:bg-gray-50` | `dark:hover:bg-gray-700/50` |
| Delete btn hover | `hover:bg-red-50` | `dark:hover:bg-red-900/30` |

### Accessibility

- Status colors in dark mode remain text-visible variants of their light-mode counterparts; the "OVERDUE" / "DONE" / "OPEN" text label is the primary signal in both modes (NFR-A2 preserved).
- The toggle button carries an `aria-label` that reflects the current action: "Switch to light mode" / "Switch to dark mode".
- Focus rings (`focus-visible:ring-*`) are preserved on all interactive elements in both modes.

## Acceptance Criteria Verification

- [x] First visit defaults to dark mode (no `localStorage` key → defaults `true`)
- [x] Toggle button switches theme instantly without page reload
- [x] Button label reflects current state ("☀ Light" / "🌙 Dark")
- [x] Preference persists across reload (via `localStorage`)
- [x] All interactive elements correctly styled in both modes
- [x] OVERDUE remains text-labeled in dark mode (not color-only)
- [x] `tailwind.config.js` uses `darkMode: 'class'`; `dark` class toggled on `<html>` by `App.tsx`
- [x] Production build succeeds (`npm run build` exits 0, 36 modules transformed)
