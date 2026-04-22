package autosave

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
	"github.com/simple-demo-app-for-bmad/todo/internal/store"
)

func TestRunner_NoSaveWhenClean_MtimeStable(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	storePath := filepath.Join(tmp, "tasks.json")
	if err := os.WriteFile(storePath, []byte(`{"schema_version":"1","tasks":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	tasks, err := store.Load(storePath)
	if err != nil {
		t.Fatal(err)
	}
	st0, err := os.Stat(storePath)
	if err != nil {
		t.Fatal(err)
	}

	r := NewRunner(storePath, 50*time.Millisecond, tasks)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- r.Run(ctx) }()

	<-ctx.Done()
	if err := <-done; err != nil && err != context.DeadlineExceeded && err != context.Canceled {
		t.Fatalf("Run: %v", err)
	}

	st1, err := os.Stat(storePath)
	if err != nil {
		t.Fatal(err)
	}
	if st1.ModTime() != st0.ModTime() {
		t.Fatal("expected no periodic save when clean (mtime changed)")
	}
}

func TestRunner_SavesWhenDirty(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	storePath := filepath.Join(tmp, "tasks.json")
	// Missing file: Load returns nil tasks — seed empty file so Load matches store.Save contract.
	if err := os.WriteFile(storePath, []byte(`{"schema_version":"1","tasks":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	tasks, err := store.Load(storePath)
	if err != nil {
		t.Fatal(err)
	}

	r := NewRunner(storePath, 40*time.Millisecond, tasks)
	r.ReplaceTasks([]domain.Task{{
		ID:          "a",
		Description: "x",
		CreatedAt:   time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC),
		IsCompleted: false,
	}})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- r.Run(ctx) }()

	var loadErr error
	var loaded []domain.Task
	for range 80 {
		time.Sleep(25 * time.Millisecond)
		loaded, loadErr = store.Load(storePath)
		if loadErr == nil && len(loaded) == 1 && loaded[0].ID == "a" {
			break
		}
	}
	cancel()

	if loadErr != nil {
		t.Fatalf("load store: %v", loadErr)
	}
	if len(loaded) != 1 || loaded[0].ID != "a" {
		t.Fatalf("got %+v want one task id a", loaded)
	}

	if err := <-done; err != nil && err != context.Canceled {
		t.Fatalf("Run: %v", err)
	}
}

// captureLogger is a thread-safe ErrorLogger that records every formatted line for
// assertions. Tests use it instead of a raw bytes.Buffer to avoid data races between
// the runner's tick goroutine and the asserting goroutine.
type captureLogger struct {
	mu    sync.Mutex
	lines []string
}

func (c *captureLogger) log(format string, args ...any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lines = append(c.lines, fmt.Sprintf(format, args...))
}

func (c *captureLogger) snapshot() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.lines))
	copy(out, c.lines)
	return out
}

func TestIsTerminalSaveErr_Classification(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		err      error
		terminal bool
	}{
		{"empty_path", store.ErrEmptyStorePath, true},
		{"invalid_path", store.ErrInvalidStorePath, true},
		{"schema_version", store.SchemaVersionError{Got: "99"}, true},
		{"wrapped_schema_version", fmt.Errorf("wrap: %w", store.SchemaVersionError{Got: "9"}), true},
		{"lock_contention", store.ErrStoreLocked, false},
		{"permission", fs.ErrPermission, false},
		{"wrapped_permission", fmt.Errorf("write tasks.json: %w", fs.ErrPermission), false},
		{"generic_io", errors.New("disk on fire"), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := isTerminalSaveErr(tc.err); got != tc.terminal {
				t.Fatalf("isTerminalSaveErr(%v) = %v, want %v", tc.err, got, tc.terminal)
			}
			if got := isRecoverableSaveErr(tc.err); got == tc.terminal {
				t.Fatalf("isRecoverableSaveErr(%v) = %v, want %v", tc.err, got, !tc.terminal)
			}
		})
	}
}

func TestRunner_RecoverableLockContention_KeepsDirtyAndLogs(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	storePath := filepath.Join(tmp, "tasks.json")
	if err := os.WriteFile(storePath, []byte(`{"schema_version":"1","tasks":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}

	// Hold an external exclusive lock so every store.Save attempt fails with ErrStoreLocked.
	holder, err := store.TryExclusiveLock(storePath)
	if err != nil {
		t.Fatalf("seed lock: %v", err)
	}
	t.Cleanup(func() { _ = holder.Unlock() })

	cap := &captureLogger{}
	r := NewRunner(storePath, 20*time.Millisecond, nil, WithErrorLogger(cap.log))
	r.ReplaceTasks([]domain.Task{{ID: "x", Description: "y", CreatedAt: time.Date(2026, 4, 20, 0, 0, 0, 0, time.UTC)}})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- r.Run(ctx) }()

	// Wait for at least one recoverable failure to be logged.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if len(cap.snapshot()) >= 1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	runErr := <-done

	lines := cap.snapshot()
	if len(lines) == 0 {
		t.Fatal("expected at least one recoverable-failure log line")
	}
	if !strings.Contains(lines[0], "will retry on next tick") {
		t.Fatalf("expected retry hint, got %q", lines[0])
	}
	// Run exits cleanly: ctx canceled. Flush attempt also fails (lock still held), so
	// shutdown returns a wrapped flush error. We accept either context.Canceled (fast
	// cancel before any tick saw the lock) or a wrapped flush error.
	if runErr != nil && !errors.Is(runErr, context.Canceled) && !strings.Contains(runErr.Error(), "flush on shutdown") {
		t.Fatalf("Run: unexpected error %v", runErr)
	}

	// dirty MUST still be true (no successful save happened).
	r.mu.Lock()
	if !r.dirty {
		r.mu.Unlock()
		t.Fatal("dirty should remain true after recoverable failures")
	}
	r.mu.Unlock()
}

func TestRunner_TerminalError_ExitsRun(t *testing.T) {
	// Path without a directory component → store.Save returns ErrInvalidStorePath (terminal).
	// t.Chdir is incompatible with t.Parallel; this test is fast (single tick) so serial is fine.
	tmp := t.TempDir()
	t.Chdir(tmp)

	cap := &captureLogger{}
	r := NewRunner("bad.json", 15*time.Millisecond, nil, WithErrorLogger(cap.log))
	r.ReplaceTasks([]domain.Task{{ID: "z", Description: "d", CreatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	err := r.Run(ctx)
	if err == nil {
		t.Fatal("expected terminal error")
	}
	if !errors.Is(err, store.ErrInvalidStorePath) {
		t.Fatalf("want wrapped ErrInvalidStorePath, got %v", err)
	}
	if !strings.Contains(err.Error(), "terminal error") {
		t.Fatalf("want 'terminal error' in message, got %q", err.Error())
	}
}

func TestRunner_ExceedsMaxConsecutiveFailures_ExitsRun(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	storePath := filepath.Join(tmp, "tasks.json")
	if err := os.WriteFile(storePath, []byte(`{"schema_version":"1","tasks":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	holder, err := store.TryExclusiveLock(storePath)
	if err != nil {
		t.Fatalf("seed lock: %v", err)
	}
	t.Cleanup(func() { _ = holder.Unlock() })

	cap := &captureLogger{}
	r := NewRunner(storePath, 5*time.Millisecond, nil,
		WithErrorLogger(cap.log),
		WithMaxConsecutiveFailures(2),
	)
	r.ReplaceTasks([]domain.Task{{ID: "x", Description: "y", CreatedAt: time.Date(2026, 4, 20, 0, 0, 0, 0, time.UTC)}})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	runErr := r.Run(ctx)
	if runErr == nil {
		t.Fatal("expected terminal error after exceeding threshold")
	}
	if !errors.Is(runErr, store.ErrStoreLocked) {
		t.Fatalf("want wrapped ErrStoreLocked, got %v", runErr)
	}
	if !strings.Contains(runErr.Error(), "reached threshold") {
		t.Fatalf("want 'reached threshold' in message, got %q", runErr.Error())
	}
}

func TestRunner_FlushOnCancel_DirtyWritesBeforeReturn(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	storePath := filepath.Join(tmp, "tasks.json")
	if err := os.WriteFile(storePath, []byte(`{"schema_version":"1","tasks":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}

	// Long interval so no periodic tick fires before we cancel — only the
	// shutdown flush should write.
	r := NewRunner(storePath, time.Hour, nil)
	want := []domain.Task{{ID: "flush", Description: "before exit", CreatedAt: time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)}}
	r.ReplaceTasks(want)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- r.Run(ctx) }()

	// Give Run time to enter its select.
	time.Sleep(50 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Run: want context.Canceled (clean shutdown after successful flush), got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return after cancel")
	}

	loaded, err := store.Load(storePath)
	if err != nil {
		t.Fatalf("Load post-flush: %v", err)
	}
	if len(loaded) != 1 || loaded[0].ID != "flush" {
		t.Fatalf("flush did not persist task: %+v", loaded)
	}
}

func TestRunner_FlushOnCancel_FailureSurfacesAsWrappedError(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	storePath := filepath.Join(tmp, "tasks.json")
	if err := os.WriteFile(storePath, []byte(`{"schema_version":"1","tasks":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}

	cap := &captureLogger{}
	r := NewRunner(storePath, time.Hour, nil, WithErrorLogger(cap.log))
	r.ReplaceTasks([]domain.Task{{ID: "z", Description: "d", CreatedAt: time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)}})

	// Hold the exclusive lock AFTER ReplaceTasks so Run is dirty AND any flush will
	// fail with ErrStoreLocked.
	holder, err := store.TryExclusiveLock(storePath)
	if err != nil {
		t.Fatalf("seed lock: %v", err)
	}
	t.Cleanup(func() { _ = holder.Unlock() })

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- r.Run(ctx) }()

	time.Sleep(50 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("expected wrapped flush error")
		}
		if !errors.Is(err, store.ErrStoreLocked) {
			t.Fatalf("want wrapped ErrStoreLocked, got %v", err)
		}
		if !strings.Contains(err.Error(), "flush on shutdown") {
			t.Fatalf("want 'flush on shutdown' in message, got %q", err.Error())
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return after cancel")
	}

	if len(cap.snapshot()) == 0 {
		t.Fatal("expected flush failure to be logged")
	}
}

// TestRunner_IntervalZero_NoPeriodicSave verifies the periodic ticker is disabled
// when interval == 0. Note: Ctrl+C with dirty state still triggers ONE final
// best-effort save (AC #5), so this test deliberately keeps state CLEAN to
// isolate the "no periodic tick" property.
func TestRunner_IntervalZero_NoPeriodicSave(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	storePath := filepath.Join(tmp, "tasks.json")
	if err := os.WriteFile(storePath, []byte(`{"schema_version":"1","tasks":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	tasks, err := store.Load(storePath)
	if err != nil {
		t.Fatal(err)
	}
	st0, err := os.Stat(storePath)
	if err != nil {
		t.Fatal(err)
	}

	r := NewRunner(storePath, 0, tasks)
	// Intentionally NOT calling ReplaceTasks — clean state means no shutdown flush.

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- r.Run(ctx) }()

	time.Sleep(120 * time.Millisecond)
	cancel()
	if err := <-done; err != context.Canceled {
		t.Fatalf("Run: %v", err)
	}

	st1, err := os.Stat(storePath)
	if err != nil {
		t.Fatal(err)
	}
	if st1.ModTime() != st0.ModTime() {
		t.Fatal("interval 0 + clean state must not save (mtime changed)")
	}
}

// TestRunner_IntervalZero_FlushesOnCancelWhenDirty proves AC #5: even when the
// periodic timer is disabled (interval 0), a Ctrl+C with unsaved in-memory edits
// still performs ONE best-effort final save before exiting — never silent loss.
func TestRunner_IntervalZero_FlushesOnCancelWhenDirty(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	storePath := filepath.Join(tmp, "tasks.json")
	if err := os.WriteFile(storePath, []byte(`{"schema_version":"1","tasks":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}

	r := NewRunner(storePath, 0, nil)
	r.ReplaceTasks([]domain.Task{{ID: "shutdown", Description: "d", CreatedAt: time.Date(2026, 4, 20, 0, 0, 0, 0, time.UTC)}})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- r.Run(ctx) }()

	time.Sleep(50 * time.Millisecond)
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("Run: want context.Canceled, got %v", err)
	}

	loaded, err := store.Load(storePath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(loaded) != 1 || loaded[0].ID != "shutdown" {
		t.Fatalf("interval-0 shutdown flush must persist dirty state, got %+v", loaded)
	}
}

// TestClassification_MarshalFailure_IsTerminal locks in patch 2 of the Story 1.7
// review: JSON marshal failures are deterministic — retrying with the same
// in-memory data will fail again — so [store.ErrMarshalTask] MUST classify as
// terminal, not as a recoverable counter-bumping failure that loops silently.
//
// We assert the classifier directly because store.Save's marshal path is
// unreachable from real domain.Task values (all fields are JSON-safe primitives);
// triggering a real marshal failure end-to-end would require an artificial type
// that doesn't reflect any production input.
func TestClassification_MarshalFailure_IsTerminal(t *testing.T) {
	t.Parallel()
	wrapped := fmt.Errorf("%w: task 0: bogus", store.ErrMarshalTask)
	if !isTerminalSaveErr(wrapped) {
		t.Fatalf("isTerminalSaveErr(ErrMarshalTask wrap) = false; want true")
	}
	if isRecoverableSaveErr(wrapped) {
		t.Fatalf("isRecoverableSaveErr(ErrMarshalTask wrap) = true; want false (must NOT retry)")
	}
}
