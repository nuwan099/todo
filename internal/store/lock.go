package store

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/gofrs/flock"
)

// ErrStoreLocked is returned when TrySharedLock / TryExclusiveLock cannot take the
// advisory lock because another process holds a conflicting lock on the same store.
var ErrStoreLocked = errors.New("task store is locked by another process")

// ErrEmptyStorePath is returned when a store-path argument is empty.
var ErrEmptyStorePath = errors.New("task store path is empty")

// ErrInvalidStorePath is returned by [Save] when the store path resolves to a directory
// component that is empty or "." (i.e. lacks an explicit directory). Callers can classify
// this as a terminal configuration error rather than a transient IO failure.
var ErrInvalidStorePath = errors.New("task store path must include a directory")

// ErrMarshalTask is returned (wrapped) by [Save] when JSON marshalling of the task
// envelope fails. Marshalling errors are deterministic — they will recur on every
// retry until the in-memory data is fixed — so callers (e.g. autosave) should classify
// this as a terminal failure and stop retrying instead of looping silently.
var ErrMarshalTask = errors.New("task store marshal failed")

// LockFilePath returns the path to the advisory lock file for storePath: a cleaned
// "<storePath>.lock" in the same directory as the store file (e.g. tasks.json → tasks.json.lock).
// Returns "" for an empty input so callers can fail fast without creating a stray ".lock"
// file in the current directory.
func LockFilePath(storePath string) string {
	if storePath == "" {
		return ""
	}
	return filepath.Clean(storePath) + ".lock"
}

// LockHandle holds an acquired flock; call Unlock to release.
type LockHandle struct {
	f *flock.Flock
}

// Unlock releases the advisory lock.
func (h *LockHandle) Unlock() error {
	if h == nil || h.f == nil {
		return nil
	}
	return h.f.Unlock()
}

// TryExclusiveLock acquires a non-blocking exclusive lock on LockFilePath(storePath).
// Returns ErrEmptyStorePath if storePath is empty (no lock file is created).
func TryExclusiveLock(storePath string) (*LockHandle, error) {
	lp := LockFilePath(storePath)
	if lp == "" {
		return nil, ErrEmptyStorePath
	}
	fl := flock.New(lp)
	ok, err := fl.TryLock()
	if err != nil {
		return nil, fmt.Errorf("exclusive lock %q: %w", lp, err)
	}
	if !ok {
		return nil, ErrStoreLocked
	}
	return &LockHandle{f: fl}, nil
}

// TrySharedLock acquires a non-blocking shared lock on LockFilePath(storePath).
// Returns ErrEmptyStorePath if storePath is empty (no lock file is created).
func TrySharedLock(storePath string) (*LockHandle, error) {
	lp := LockFilePath(storePath)
	if lp == "" {
		return nil, ErrEmptyStorePath
	}
	fl := flock.New(lp)
	ok, err := fl.TryRLock()
	if err != nil {
		return nil, fmt.Errorf("shared lock %q: %w", lp, err)
	}
	if !ok {
		return nil, ErrStoreLocked
	}
	return &LockHandle{f: fl}, nil
}
