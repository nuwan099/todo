package domain

import "time"

// IsOverdue reports whether an incomplete task is past its deadline instant.
//
// Semantics:
//   - Completed tasks are never overdue (defensive; default list excludes them anyway).
//   - Zero CompleteBy means no deadline — not overdue.
//   - A deadline exactly equal to now is not overdue (strictly past: now.After(CompleteBy)).
//
// Comparisons use the absolute instants carried by [time.Time] (typically UTC in storage).
func IsOverdue(t Task, now time.Time) bool {
	if t.IsCompleted {
		return false
	}
	if t.CompleteBy.IsZero() {
		return false
	}
	return now.After(t.CompleteBy)
}
