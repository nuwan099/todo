package domain

import (
	"testing"
	"time"
)

func TestRemoveTaskByID_NotFound(t *testing.T) {
	ts := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	tasks := []Task{{ID: "a", Description: "x", CreatedAt: ts, CompleteBy: ts, IsCompleted: false}}
	_, err := RemoveTaskByID(tasks, "missing")
	if err != ErrTaskNotFound {
		t.Fatalf("want ErrTaskNotFound, got %v", err)
	}
}

func TestRemoveTaskByID_EmptyID(t *testing.T) {
	_, err := RemoveTaskByID([]Task{{ID: "a"}}, "  ")
	if err != ErrTaskNotFound {
		t.Fatalf("want ErrTaskNotFound, got %v", err)
	}
}

func TestRemoveTaskByID_RemovesAndPreservesOrder(t *testing.T) {
	ts := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	tasks := []Task{
		{ID: "first", Description: "1", CreatedAt: ts, CompleteBy: ts, IsCompleted: false},
		{ID: "mid", Description: "2", CreatedAt: ts, CompleteBy: ts, IsCompleted: true},
		{ID: "last", Description: "3", CreatedAt: ts, CompleteBy: ts, IsCompleted: false},
	}
	got, err := RemoveTaskByID(tasks, "mid")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "first" || got[1].ID != "last" {
		t.Fatalf("got %+v", got)
	}
}
