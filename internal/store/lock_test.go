package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestLockFilePath(t *testing.T) {
	t.Parallel()
	p := filepath.Join("C:", "data", "tasks.json")
	want := filepath.Clean(p) + ".lock"
	if got := LockFilePath(p); got != want {
		t.Fatalf("LockFilePath: got %q want %q", got, want)
	}
}

func TestLockFilePath_NormalizesEquivalentInputs(t *testing.T) {
	t.Parallel()
	a := LockFilePath(filepath.Join(".", "tasks.json"))
	b := LockFilePath("tasks.json")
	if a != b {
		t.Fatalf("LockFilePath should normalize: ./tasks.json=%q vs tasks.json=%q", a, b)
	}
}

func TestLockFilePath_EmptyReturnsEmpty(t *testing.T) {
	t.Parallel()
	if got := LockFilePath(""); got != "" {
		t.Fatalf("LockFilePath(\"\"): got %q want empty", got)
	}
}

func TestTryExclusiveLock_EmptyPath_NoFileLeak(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	_, err := TryExclusiveLock("")
	if !errors.Is(err, ErrEmptyStorePath) {
		t.Fatalf("want ErrEmptyStorePath, got %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected no files in cwd, got %v", entries)
	}
}

func TestTryExclusiveLock_Contention_SecondFails_ThenSucceedsAfterUnlock(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	storePath := filepath.Join(dir, "tasks.json")

	h1, err := TryExclusiveLock(storePath)
	if err != nil {
		t.Fatalf("first TryExclusiveLock: %v", err)
	}

	_, err = TryExclusiveLock(storePath)
	if !errors.Is(err, ErrStoreLocked) {
		t.Fatalf("second exclusive while held: want ErrStoreLocked, got %v", err)
	}

	_, err = TrySharedLock(storePath)
	if !errors.Is(err, ErrStoreLocked) {
		t.Fatalf("shared while exclusive held: want ErrStoreLocked, got %v", err)
	}

	if err := h1.Unlock(); err != nil {
		t.Fatalf("Unlock h1: %v", err)
	}

	h2, err := TryExclusiveLock(storePath)
	if err != nil {
		t.Fatalf("second exclusive after release: want success, got %v", err)
	}
	_ = h2.Unlock()
}

func TestTrySharedLock_TwoReaders_ThenExclusive(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	storePath := filepath.Join(dir, "tasks.json")

	s1, err := TrySharedLock(storePath)
	if err != nil {
		t.Fatalf("TrySharedLock 1: %v", err)
	}
	s2, err := TrySharedLock(storePath)
	if err != nil {
		t.Fatalf("TrySharedLock 2: %v", err)
	}
	_ = s1.Unlock()
	_ = s2.Unlock()

	ex, err := TryExclusiveLock(storePath)
	if err != nil {
		t.Fatalf("TryExclusiveLock after shared released: %v", err)
	}
	_ = ex.Unlock()
}
