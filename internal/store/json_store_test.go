package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
)

func TestLoad_MissingFile_ReturnsNilNil(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := filepath.Join(dir, "nope.json")
	tasks, err := Load(p)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if tasks != nil && len(tasks) != 0 {
		t.Fatalf("expected nil or empty slice, got %#v", tasks)
	}
}

func TestLoad_EmptyFile_Error(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := filepath.Join(dir, "tasks.json")
	if err := os.WriteFile(p, []byte("   \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Load(p)
	if err == nil {
		t.Fatal("expected error for empty/whitespace file")
	}
}

func TestLoad_InvalidJSON_Error(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := filepath.Join(dir, "tasks.json")
	if err := os.WriteFile(p, []byte(`{`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Load(p)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoad_UnknownSchema_Error(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := filepath.Join(dir, "tasks.json")
	doc := `{"schema_version":"99","tasks":[]}`
	if err := os.WriteFile(p, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Load(p)
	if err == nil {
		t.Fatal("expected error")
	}
	var sv SchemaVersionError
	if !errors.As(err, &sv) {
		t.Fatalf("expected SchemaVersionError, got %T: %v", err, err)
	}
	if sv.Got != "99" {
		t.Fatalf("Got=%q", sv.Got)
	}
}

func TestLoad_MissingSchemaVersion_Error(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := filepath.Join(dir, "tasks.json")
	doc := `{"tasks":[]}`
	if err := os.WriteFile(p, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Load(p)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoad_RoundTrip(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := filepath.Join(dir, "tasks.json")
	now := time.Date(2026, 4, 19, 12, 0, 0, 0, time.UTC)
	tasks := []domain.Task{
		{
			ID:          "a1",
			Description: "hello",
			CreatedAt:   now,
			CompleteBy:  now,
			IsCompleted: false,
		},
	}
	if err := Save(p, tasks); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := Load(p)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(loaded) != 1 {
		t.Fatalf("len=%d", len(loaded))
	}
	if loaded[0].ID != "a1" || loaded[0].Description != "hello" {
		t.Fatalf("got %#v", loaded[0])
	}
}

func TestSave_AtomicSameDirectory(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := filepath.Join(dir, "tasks.json")
	if err := Save(p, nil); err != nil {
		t.Fatalf("Save: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != "tasks.json" && filepath.Ext(e.Name()) == ".tmp" {
			t.Fatalf("leaked temp file: %s", e.Name())
		}
	}
}

func TestSave_InvalidPathNoDir_Error(t *testing.T) {
	t.Parallel()
	err := Save("not-a-valid-store-path-without-dir.json", nil)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestSave_InvalidPath_DoesNotLeakLockFile(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	if err := Save("bad.json", nil); err == nil {
		t.Fatal("expected error for path without directory")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		t.Fatalf("unexpected file leaked into cwd: %s", e.Name())
	}
}

func TestLoad_MissingFile_DoesNotCreateLockFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	storePath := filepath.Join(dir, "tasks.json")

	tasks, err := Load(storePath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if tasks != nil {
		t.Fatalf("want nil tasks, got %v", tasks)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		t.Fatalf("Load on missing file should not create %s", e.Name())
	}
}

func TestSave_ReleasesLock_AllowsSubsequentExclusive(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	storePath := filepath.Join(dir, "tasks.json")

	if err := Save(storePath, nil); err != nil {
		t.Fatalf("Save: %v", err)
	}
	h, err := TryExclusiveLock(storePath)
	if err != nil {
		t.Fatalf("TryExclusiveLock after Save: want success, got %v", err)
	}
	_ = h.Unlock()
}

func TestLoad_EmptyPath_Error(t *testing.T) {
	t.Parallel()
	_, err := Load("")
	if !errors.Is(err, ErrEmptyStorePath) {
		t.Fatalf("want ErrEmptyStorePath, got %v", err)
	}
}

func TestSave_EmptyPath_Error(t *testing.T) {
	t.Parallel()
	err := Save("", nil)
	if !errors.Is(err, ErrEmptyStorePath) {
		t.Fatalf("want ErrEmptyStorePath, got %v", err)
	}
}

// TestLoad_LegitimatelyEmptyTasks_Success codifies FR15 boundary: a valid envelope
// with zero tasks is NOT an error — Load returns (empty, nil) and callers must treat
// it as "no tasks yet" rather than masking the success with an error message.
func TestLoad_LegitimatelyEmptyTasks_Success(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := filepath.Join(dir, "tasks.json")
	if err := os.WriteFile(p, []byte(`{"schema_version":"1","tasks":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	tasks, err := Load(p)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(tasks) != 0 {
		t.Fatalf("want zero tasks, got %d: %#v", len(tasks), tasks)
	}
}

// TestSave_PathWithoutDirectory_ReturnsErrInvalidStorePath ensures the typed sentinel
// is reachable from callers that classify save errors (cmd/storeerr.go, autosave).
func TestSave_PathWithoutDirectory_ReturnsErrInvalidStorePath(t *testing.T) {
	t.Parallel()
	err := Save("bad.json", nil)
	if !errors.Is(err, ErrInvalidStorePath) {
		t.Fatalf("want ErrInvalidStorePath, got %v", err)
	}
}
