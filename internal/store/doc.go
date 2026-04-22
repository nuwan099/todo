// Package store implements the on-disk JSON task store: top-level schema_version + tasks array,
// load with validation, and atomic save (temp file in the same directory → sync → rename).
//
// Concurrent processes use an advisory lock file next to the store: see [LockFilePath]. [Load]
// takes a shared lock; [Save] takes an exclusive lock (non-blocking; [ErrStoreLocked] if busy).
//
// Rotating backups (.bak) or last-good copies are deferred to a later story; see README.
package store
