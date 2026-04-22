package domain

import (
	"errors"
	"testing"
	"time"
)

func TestCompleteTaskByID_Success(t *testing.T) {
	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	tasks := []Task{
		{ID: "a", Description: "x", CreatedAt: ts, CompleteBy: ts, IsCompleted: false},
		{ID: "b", Description: "y", CreatedAt: ts, CompleteBy: ts, IsCompleted: false},
	}
	got, err := CompleteTaskByID(tasks, "a")
	if err != nil {
		t.Fatalf("CompleteTaskByID: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len: want 2, got %d", len(got))
	}
	if !got[0].IsCompleted || got[1].IsCompleted {
		t.Fatalf("completion flags wrong: %+v", got)
	}
	if tasks[0].IsCompleted {
		t.Fatal("original slice must not be mutated")
	}
}

func TestCompleteTaskByID_TrimSpace(t *testing.T) {
	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	tasks := []Task{
		{ID: "a", Description: "x", CreatedAt: ts, CompleteBy: ts, IsCompleted: false},
	}
	got, err := CompleteTaskByID(tasks, "  a  ")
	if err != nil {
		t.Fatalf("CompleteTaskByID: %v", err)
	}
	if !got[0].IsCompleted {
		t.Fatal("want completed")
	}
}

func TestCompleteTaskByID_NotFound(t *testing.T) {
	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	tasks := []Task{
		{ID: "a", Description: "x", CreatedAt: ts, CompleteBy: ts, IsCompleted: false},
	}
	_, err := CompleteTaskByID(tasks, "missing")
	if !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("want ErrTaskNotFound, got %v", err)
	}
}

func TestCompleteTaskByID_EmptyID(t *testing.T) {
	_, err := CompleteTaskByID([]Task{{ID: "a"}}, "   ")
	if !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("want ErrTaskNotFound, got %v", err)
	}
}

func TestCompleteTaskByID_AlreadyCompleted(t *testing.T) {
	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	tasks := []Task{
		{ID: "a", Description: "x", CreatedAt: ts, CompleteBy: ts, IsCompleted: true},
	}
	_, err := CompleteTaskByID(tasks, "a")
	if !errors.Is(err, ErrTaskAlreadyCompleted) {
		t.Fatalf("want ErrTaskAlreadyCompleted, got %v", err)
	}
}
