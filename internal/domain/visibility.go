package domain

import (
	"sort"
	"time"
)

// CompletedTasks returns a new slice containing only tasks with IsCompleted == true,
// sorted by CreatedAt ascending (older first), then by ID ascending when CreatedAt
// timestamps are equal — same ordering policy as [IncompleteTasks].
func CompletedTasks(tasks []Task) []Task {
	out := make([]Task, 0, len(tasks))
	for _, t := range tasks {
		if t.IsCompleted {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		ci, cj := out[i].CreatedAt, out[j].CreatedAt
		if !ci.Equal(cj) {
			return ci.Before(cj)
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// IncompleteTasks returns a new slice containing only tasks with IsCompleted == false,
// sorted by CreatedAt ascending (older first), then by ID ascending when CreatedAt
// timestamps are equal.
func IncompleteTasks(tasks []Task) []Task {
	out := make([]Task, 0, len(tasks))
	for _, t := range tasks {
		if !t.IsCompleted {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		ci, cj := out[i].CreatedAt, out[j].CreatedAt
		if !ci.Equal(cj) {
			return ci.Before(cj)
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// AllTasksSorted returns a copy of all tasks sorted by CreatedAt ascending (older first),
// then by ID ascending when CreatedAt timestamps are equal — same ordering policy as
// [IncompleteTasks] and [CompletedTasks].
func AllTasksSorted(tasks []Task) []Task {
	out := append([]Task(nil), tasks...)
	sort.Slice(out, func(i, j int) bool {
		ci, cj := out[i].CreatedAt, out[j].CreatedAt
		if !ci.Equal(cj) {
			return ci.Before(cj)
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// OverdueIncompleteTasks returns incomplete tasks that are overdue at now, sorted like
// [IncompleteTasks].
func OverdueIncompleteTasks(tasks []Task, now time.Time) []Task {
	out := make([]Task, 0, len(tasks))
	for _, t := range tasks {
		if !t.IsCompleted && IsOverdue(t, now) {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		ci, cj := out[i].CreatedAt, out[j].CreatedAt
		if !ci.Equal(cj) {
			return ci.Before(cj)
		}
		return out[i].ID < out[j].ID
	})
	return out
}
