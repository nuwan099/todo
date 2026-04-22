package cmd

import (
	"errors"
	"fmt"
	"io"
	"io/fs"

	"github.com/simple-demo-app-for-bmad/todo/internal/store"
)

// formatStoreLoadError writes a single user-facing line to w explaining a store-load
// failure and a concrete next step. It is the single source of truth for read-side
// store error wording across all commands; new commands MUST call this instead of
// re-implementing errors.Is(err, store.ErrStoreLocked) branches.
//
// op is the calling command name (e.g. "watch", "config"); path is the resolved
// store path (or "" if the failure happened before resolution); err is the error
// returned by store.Load (or any wrapped form of it). The message ends in a
// trailing newline written by [fmt.Fprintln].
func formatStoreLoadError(w io.Writer, op, path string, err error) {
	if err == nil {
		// Defensive guard — classifyStoreError returns "" for nil and Fprintln would
		// otherwise emit a stray blank line that callers could mistake for a real
		// error message on stderr.
		return
	}
	fmt.Fprintln(w, classifyStoreError(op, path, err, false))
}

// formatStoreSaveError is the write-side counterpart to [formatStoreLoadError].
// Wording mirrors the read helper but uses verbs appropriate for a write failure
// (matters only for the [fs.ErrPermission] branch; the default branch follows the
// Task 1 literal template `<op>: <err> (path=<path>); ...` so the underlying
// wrapped error already carries the write-specific verb).
func formatStoreSaveError(w io.Writer, op, path string, err error) {
	if err == nil {
		return
	}
	fmt.Fprintln(w, classifyStoreError(op, path, err, true))
}

func classifyStoreError(op, path string, err error, isWrite bool) string {
	if err == nil {
		return ""
	}
	verb := "read"
	if isWrite {
		verb = "write"
	}
	switch {
	case errors.Is(err, store.ErrStoreLocked):
		return fmt.Sprintf("%s: another instance holds the task store lock (%q); close the other process or retry.", op, path)
	case errors.Is(err, store.ErrEmptyStorePath):
		return fmt.Sprintf("%s: task store path is empty; set [storage] path in your config file and retry.", op)
	case errors.Is(err, store.ErrInvalidStorePath):
		return fmt.Sprintf("%s: invalid task store path %q (must include a directory); fix [storage] path in your config and retry.", op, path)
	}
	var sv store.SchemaVersionError
	if errors.As(err, &sv) {
		return fmt.Sprintf("%s: task store schema is unsupported at %q (got %q, supported %q); back up the file and migrate or restore from a known-good copy before retrying.", op, path, sv.Got, store.CurrentSchemaVersion)
	}
	if errors.Is(err, fs.ErrPermission) {
		return fmt.Sprintf("%s: cannot %s task store at %q: %v; check file permissions and that the path is reachable.", op, verb, path, err)
	}
	// Default branch — literal Task 1 template: `<op>: <err> (path=<path>); inspect or restore the task store before retrying.`
	return fmt.Sprintf("%s: %v (path=%q); inspect or restore the task store before retrying.", op, err, path)
}
