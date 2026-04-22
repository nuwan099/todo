package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
)

// CurrentSchemaVersion is the only schema_version value [Load] accepts for the top-level document.
const CurrentSchemaVersion = "1"

// SchemaVersionError is returned when the on-disk schema_version is missing, empty, or not supported.
type SchemaVersionError struct {
	Got string
}

func (e SchemaVersionError) Error() string {
	return fmt.Sprintf("unsupported task store schema_version %q (supported: %s)", e.Got, CurrentSchemaVersion)
}

type fileEnvelope struct {
	SchemaVersion string            `json:"schema_version"`
	Tasks         []json.RawMessage `json:"tasks"`
}

// Load reads the task store at path. If the file does not exist, it returns (nil, nil)
// without creating a lock file. If the file exists but is invalid JSON, missing schema_version,
// or has an unsupported schema_version, it returns an error (never a silent empty success).
//
// Load acquires a shared advisory lock on LockFilePath(path) for the duration of the read.
func Load(path string) (tasks []domain.Task, err error) {
	if path == "" {
		return nil, ErrEmptyStorePath
	}
	if _, statErr := os.Stat(path); statErr != nil {
		if os.IsNotExist(statErr) {
			return nil, nil
		}
		return nil, statErr
	}

	sh, lerr := TrySharedLock(path)
	if lerr != nil {
		return nil, lerr
	}
	defer func() {
		if uerr := sh.Unlock(); uerr != nil && err == nil {
			err = fmt.Errorf("release shared lock: %w", uerr)
		}
	}()

	data, rerr := os.ReadFile(path)
	if rerr != nil {
		if os.IsNotExist(rerr) {
			return nil, nil
		}
		return nil, rerr
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, errors.New("task store file is empty")
	}

	var env fileEnvelope
	if err := json.Unmarshal(data, &env); err != nil {
		return nil, fmt.Errorf("parse task store JSON: %w", err)
	}
	if env.SchemaVersion == "" {
		return nil, errors.New("task store missing or empty schema_version")
	}
	if env.SchemaVersion != CurrentSchemaVersion {
		return nil, SchemaVersionError{Got: env.SchemaVersion}
	}

	out := make([]domain.Task, 0, len(env.Tasks))
	for i, raw := range env.Tasks {
		if raw == nil {
			return nil, fmt.Errorf("tasks[%d]: null element", i)
		}
		t, err := domain.ParseTaskJSON(raw)
		if err != nil {
			return nil, fmt.Errorf("tasks[%d]: %w", i, err)
		}
		out = append(out, t)
	}
	return out, nil
}

// Save writes tasks to path using a temp file in the same directory, fsync, then rename.
//
// Save acquires an exclusive advisory lock on LockFilePath(path) for the duration of the write.
// Path validation runs BEFORE lock acquisition so a bad path never leaves a ".lock" artifact behind.
func Save(path string, tasks []domain.Task) (err error) {
	if path == "" {
		return ErrEmptyStorePath
	}
	dir := filepath.Dir(path)
	if dir == "" || dir == "." {
		return ErrInvalidStorePath
	}

	ex, lerr := TryExclusiveLock(path)
	if lerr != nil {
		return lerr
	}
	defer func() {
		if uerr := ex.Unlock(); uerr != nil && err == nil {
			err = fmt.Errorf("release exclusive lock: %w", uerr)
		}
	}()

	rawTasks := make([]json.RawMessage, 0, len(tasks))
	for i, t := range tasks {
		b, err := domain.MarshalTaskJSON(t)
		if err != nil {
			return fmt.Errorf("%w: task %d: %v", ErrMarshalTask, i, err)
		}
		rawTasks = append(rawTasks, b)
	}

	env := fileEnvelope{
		SchemaVersion: CurrentSchemaVersion,
		Tasks:         rawTasks,
	}
	payload, err := json.Marshal(&env)
	if err != nil {
		return fmt.Errorf("%w: envelope: %v", ErrMarshalTask, err)
	}

	f, err := os.CreateTemp(dir, "todo-store-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp store file: %w", err)
	}
	tmpPath := f.Name()
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := f.Write(payload); err != nil {
		_ = f.Close()
		return fmt.Errorf("write temp store: %w", err)
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return fmt.Errorf("sync temp store: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close temp store: %w", err)
	}

	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("replace task store: %w", err)
	}
	committed = true
	return nil
}
