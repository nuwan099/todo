package domain

// Complete returns a copy of t with IsCompleted set to true.
//
// Prefer [CompleteTaskByID] when operating on a slice with id-based lookup.
// Use Complete when the caller has already resolved the specific task by index
// (e.g. the TUI toggles the task currently under the cursor).
func Complete(t Task) Task {
	out := t
	out.IsCompleted = true
	return out
}

// Uncomplete returns a copy of t with IsCompleted set to false.
//
// It is the inverse of [Complete] applied to a single task and mirrors the
// space-to-toggle "done → incomplete" path in the interactive TUI (FR28).
// No timestamp is modified; the caller is responsible for persisting the result.
func Uncomplete(t Task) Task {
	out := t
	out.IsCompleted = false
	return out
}
