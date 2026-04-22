// Package autosave owns the periodic save ticker for the task store (FR14).
// It calls [github.com/simple-demo-app-for-bmad/todo/internal/store.Save] only; it does not duplicate atomic write logic.
package autosave
