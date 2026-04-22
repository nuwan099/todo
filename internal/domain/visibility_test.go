package domain

import (
	"testing"
	"time"
)

func TestIncompleteTasks_EmptyInput(t *testing.T) {
	got := IncompleteTasks(nil)
	if len(got) != 0 {
		t.Fatalf("want empty slice, got len=%d", len(got))
	}
	got = IncompleteTasks([]Task{})
	if len(got) != 0 {
		t.Fatalf("want empty slice, got len=%d", len(got))
	}
}

func TestIncompleteTasks_AllCompleted(t *testing.T) {
	tasks := []Task{
		{ID: "a", IsCompleted: true},
		{ID: "b", IsCompleted: true},
	}
	got := IncompleteTasks(tasks)
	if len(got) != 0 {
		t.Fatalf("want empty, got %#v", got)
	}
}

func TestIncompleteTasks_NoneCompleted(t *testing.T) {
	t0 := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	t1 := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)
	tasks := []Task{
		{ID: "z", CreatedAt: t1, IsCompleted: false},
		{ID: "a", CreatedAt: t0, IsCompleted: false},
	}
	got := IncompleteTasks(tasks)
	if len(got) != 2 {
		t.Fatalf("want 2 tasks, got %d", len(got))
	}
	if got[0].ID != "a" || got[1].ID != "z" {
		t.Fatalf("want sort by CreatedAt asc then id: got %#v", got)
	}
}

func TestIncompleteTasks_Mixed_FiltersCompleted(t *testing.T) {
	tasks := []Task{
		{ID: "done1", Description: "x", IsCompleted: true},
		{ID: "open1", Description: "y", IsCompleted: false},
		{ID: "done2", IsCompleted: true},
	}
	got := IncompleteTasks(tasks)
	if len(got) != 1 {
		t.Fatalf("want 1 open task, got %d (%#v)", len(got), got)
	}
	if got[0].ID != "open1" {
		t.Fatalf("want open1, got %q", got[0].ID)
	}
}

func TestCompletedTasks_EmptyInput(t *testing.T) {
	got := CompletedTasks(nil)
	if len(got) != 0 {
		t.Fatalf("want empty slice, got len=%d", len(got))
	}
	got = CompletedTasks([]Task{})
	if len(got) != 0 {
		t.Fatalf("want empty slice, got len=%d", len(got))
	}
}

func TestCompletedTasks_NoneCompleted(t *testing.T) {
	tasks := []Task{
		{ID: "a", IsCompleted: false},
		{ID: "b", IsCompleted: false},
	}
	got := CompletedTasks(tasks)
	if len(got) != 0 {
		t.Fatalf("want empty, got %#v", got)
	}
}

func TestCompletedTasks_FiltersAndSorts(t *testing.T) {
	t0 := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	t1 := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)
	tasks := []Task{
		{ID: "z", CreatedAt: t1, IsCompleted: true},
		{ID: "open", CreatedAt: t0, IsCompleted: false},
		{ID: "a", CreatedAt: t0, IsCompleted: true},
	}
	got := CompletedTasks(tasks)
	if len(got) != 2 {
		t.Fatalf("want 2 completed, got %d (%#v)", len(got), got)
	}
	if got[0].ID != "a" || got[1].ID != "z" {
		t.Fatalf("want sort by CreatedAt asc then id: got %#v", got)
	}
}

func TestCompletedTasks_SameCreatedAt_SortsByID(t *testing.T) {
	ts := time.Date(2026, 4, 1, 12, 0, 0, 0, time.UTC)
	tasks := []Task{
		{ID: "b", CreatedAt: ts, IsCompleted: true},
		{ID: "a", CreatedAt: ts, IsCompleted: true},
	}
	got := CompletedTasks(tasks)
	if len(got) != 2 || got[0].ID != "a" || got[1].ID != "b" {
		t.Fatalf("want id order a, b, got %#v", got)
	}
}

func TestIncompleteTasks_SameCreatedAt_SortsByID(t *testing.T) {
	ts := time.Date(2026, 4, 1, 12, 0, 0, 0, time.UTC)
	tasks := []Task{
		{ID: "b", CreatedAt: ts, IsCompleted: false},
		{ID: "a", CreatedAt: ts, IsCompleted: false},
	}
	got := IncompleteTasks(tasks)
	if len(got) != 2 || got[0].ID != "a" || got[1].ID != "b" {
		t.Fatalf("want id order a, b, got %#v", got)
	}
}

func TestAllTasksSorted_SortsLikeIncomplete(t *testing.T) {
	t0 := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	t1 := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)
	tasks := []Task{
		{ID: "z", CreatedAt: t1, IsCompleted: true},
		{ID: "a", CreatedAt: t0, IsCompleted: false},
	}
	got := AllTasksSorted(tasks)
	if len(got) != 2 || got[0].ID != "a" || got[1].ID != "z" {
		t.Fatalf("want CreatedAt then id sort: %#v", got)
	}
}

func TestOverdueIncompleteTasks_FiltersAndSorts(t *testing.T) {
	past := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	future := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	tasks := []Task{
		{ID: "late", CreatedAt: past, CompleteBy: past, IsCompleted: false},
		{ID: "open", CreatedAt: past, CompleteBy: future, IsCompleted: false},
		{ID: "done", CreatedAt: past, CompleteBy: past, IsCompleted: true},
	}
	got := OverdueIncompleteTasks(tasks, now)
	if len(got) != 1 || got[0].ID != "late" {
		t.Fatalf("want only overdue open task, got %#v", got)
	}
}
