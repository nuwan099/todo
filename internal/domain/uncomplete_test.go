package domain_test

import (
	"testing"
	"time"

	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
)

func TestComplete(t *testing.T) {
	base := domain.Task{
		ID:          "abc12345",
		Description: "Write tests",
		CreatedAt:   time.Now().UTC(),
		CompleteBy:  time.Now().Add(time.Hour).UTC(),
		IsCompleted: false,
	}

	got := domain.Complete(base)

	if !got.IsCompleted {
		t.Error("Complete: expected IsCompleted=true, got false")
	}
	if got.ID != base.ID || got.Description != base.Description {
		t.Error("Complete: must not modify any field other than IsCompleted")
	}
	// original is unchanged (value semantics)
	if base.IsCompleted {
		t.Error("Complete: must not mutate the original task")
	}
}

func TestComplete_AlreadyDone(t *testing.T) {
	base := domain.Task{ID: "x", IsCompleted: true}
	got := domain.Complete(base)
	if !got.IsCompleted {
		t.Error("Complete on already-completed task should remain completed")
	}
}

func TestUncomplete(t *testing.T) {
	base := domain.Task{
		ID:          "abc12345",
		Description: "Write tests",
		CreatedAt:   time.Now().UTC(),
		CompleteBy:  time.Now().Add(time.Hour).UTC(),
		IsCompleted: true,
	}

	got := domain.Uncomplete(base)

	if got.IsCompleted {
		t.Error("Uncomplete: expected IsCompleted=false, got true")
	}
	if got.ID != base.ID || got.Description != base.Description {
		t.Error("Uncomplete: must not modify any field other than IsCompleted")
	}
	// original is unchanged (value semantics)
	if !base.IsCompleted {
		t.Error("Uncomplete: must not mutate the original task")
	}
}

func TestUncomplete_AlreadyIncomplete(t *testing.T) {
	base := domain.Task{ID: "x", IsCompleted: false}
	got := domain.Uncomplete(base)
	if got.IsCompleted {
		t.Error("Uncomplete on already-incomplete task should remain incomplete")
	}
}

func TestCompleteUncompleteRoundTrip(t *testing.T) {
	base := domain.Task{ID: "rt01", Description: "round trip", IsCompleted: false}
	completed := domain.Complete(base)
	restored := domain.Uncomplete(completed)

	if restored.IsCompleted {
		t.Error("round-trip: Uncomplete(Complete(t)) should yield IsCompleted=false")
	}
	if restored.ID != base.ID || restored.Description != base.Description {
		t.Error("round-trip: fields other than IsCompleted must be preserved")
	}
}
