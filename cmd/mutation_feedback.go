package cmd

import (
	"fmt"
	"io"
)

// Mutation success stdout pattern (Story 5.5, FR16, UX-DR8):
//
//   - One primary line per outcome; past-tense lead; periods between clauses.
//   - add:   Added task <id>. Created: <display>. Due: <display>.
//   - done:  Marked task <id> done.
//   - purge: Purged all tasks.  |  No tasks to purge.
//
// Errors stay on stderr with a "<verb>:" prefix; load/save paths use formatStoreLoadError / formatStoreSaveError.

// WriteAddSuccess prints the canonical add success line to w.
func WriteAddSuccess(w io.Writer, taskID, createdDisplay, dueDisplay string) (int, error) {
	return fmt.Fprintf(w, "Added task %s. Created: %s. Due: %s.\n", taskID, createdDisplay, dueDisplay)
}

// WriteDoneSuccess prints the canonical done success line to w.
func WriteDoneSuccess(w io.Writer, taskID string) (int, error) {
	return fmt.Fprintf(w, "Marked task %s done.\n", taskID)
}

// WritePurgeSuccess prints the canonical purge success line after all tasks were removed.
func WritePurgeSuccess(w io.Writer) (int, error) {
	return fmt.Fprintln(w, "Purged all tasks.")
}

// WritePurgeEmpty prints stdout when there is nothing to purge (exit 0).
func WritePurgeEmpty(w io.Writer) (int, error) {
	return fmt.Fprintln(w, "No tasks to purge.")
}

// WriteDeleteSuccess prints the canonical delete success line to w.
func WriteDeleteSuccess(w io.Writer, taskID string) (int, error) {
	return fmt.Fprintf(w, "Deleted task %s.\n", taskID)
}
