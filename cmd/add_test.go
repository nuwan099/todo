package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/simple-demo-app-for-bmad/todo/internal/format"
	"github.com/simple-demo-app-for-bmad/todo/internal/store"
	"github.com/simple-demo-app-for-bmad/todo/internal/timezone"
)

// resetAddCmdForTest restores add-command flag state between subtests. Call after
// resetRootCmdForTest, which already handles persistent flags. Cobra adds the
// `--help` flag lazily on first Execute and keeps its Changed=true state across
// reuses of the global rootCmd, which would otherwise re-trigger help on every
// subsequent invocation in the same test process.
func resetAddCmdForTest(t *testing.T) {
	t.Helper()
	if f := addCmd.Flags().Lookup("complete-by"); f != nil {
		_ = f.Value.Set("")
		f.Changed = false
	}
	if f := addCmd.Flags().Lookup("help"); f != nil {
		_ = f.Value.Set("false")
		f.Changed = false
	}
	if f := rootCmd.Flags().Lookup("help"); f != nil {
		_ = f.Value.Set("false")
		f.Changed = false
	}
}

// writeAddTestConfig creates a TOML config file at <tempdir>/config.toml whose
// [storage] path points at <tempdir>/tasks.json. Returns absolute paths to the
// config file and the store file.
func writeAddTestConfig(t *testing.T, tmp string) (cfgPath, storePath string) {
	t.Helper()
	storePath = filepath.Join(tmp, "tasks.json")
	absStore, err := filepath.Abs(storePath)
	if err != nil {
		t.Fatal(err)
	}
	cfgPath = filepath.Join(tmp, "config.toml")
	content := "autosave_interval_seconds = 0\n\n[storage]\npath = \"" + filepath.ToSlash(absStore) + "\"\n"
	if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	absCfg, err := filepath.Abs(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	return absCfg, absStore
}

func TestAdd_HappyPath_AppendsAndConfirms(t *testing.T) {
	resetRootCmdForTest(t)
	resetAddCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "add", "buy milk", "--complete-by", "2026-04-25T17:00:00Z"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr=%q)", err, errOut.String())
	}
	if errOut.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", errOut.String())
	}
	stdout := out.String()
	if !regexp.MustCompile(`^Added task [a-z2-7]{8}\. Created: .+ Due: .+\n$`).MatchString(stdout) {
		t.Fatalf("stdout shape wrong: %q", stdout)
	}
	for _, label := range []string{"Created:", "Due:"} {
		if !strings.Contains(stdout, label) {
			t.Fatalf("stdout missing %q: %q", label, stdout)
		}
	}

	tasks, err := store.Load(absStore)
	if err != nil {
		t.Fatalf("store.Load: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("want 1 task, got %d", len(tasks))
	}
	got := tasks[0]
	if got.Description != "buy milk" {
		t.Fatalf("Description: want %q, got %q", "buy milk", got.Description)
	}
	if got.IsCompleted {
		t.Fatal("IsCompleted: want false")
	}
	if got.CompleteBy.UTC().Format("2006-01-02T15:04:05Z") != "2026-04-25T17:00:00Z" {
		t.Fatalf("CompleteBy: got %v", got.CompleteBy)
	}
	if got.CreatedAt.IsZero() {
		t.Fatal("CreatedAt: want non-zero")
	}
	if got.ID == "" || len(got.ID) != 8 {
		t.Fatalf("ID: want 8-char id, got %q", got.ID)
	}

	wantCreated := format.FormatDisplayTime(got.CreatedAt)
	wantDue := format.FormatDisplayTime(got.CompleteBy)
	if !strings.Contains(stdout, "Added task "+got.ID+".") {
		t.Fatalf("stdout missing id line prefix for %q: %q", got.ID, stdout)
	}
	if !strings.Contains(stdout, "Created: "+wantCreated) {
		t.Fatalf("stdout want Created %q, got %q", wantCreated, stdout)
	}
	if !strings.Contains(stdout, "Due: "+wantDue) {
		t.Fatalf("stdout want Due %q, got %q", wantDue, stdout)
	}
}

func TestAdd_EOB_SetsToday1700IST(t *testing.T) {
	resetRootCmdForTest(t)
	resetAddCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "add", "close books", "--complete-by", "EOB"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr=%q)", err, errOut.String())
	}
	if errOut.Len() != 0 {
		t.Fatalf("stderr: %q", errOut.String())
	}

	tasks, err := store.Load(absStore)
	if err != nil {
		t.Fatalf("store.Load: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("want 1 task, got %d", len(tasks))
	}
	ist := timezone.IST()
	y, m, d := time.Now().In(ist).Date()
	want := time.Date(y, m, d, 17, 0, 0, 0, ist)
	if !tasks[0].CompleteBy.Equal(want) {
		t.Fatalf("CompleteBy got %v want %v (EOB = today 17:00 IST)", tasks[0].CompleteBy, want)
	}
}

func TestAdd_AppendsToExistingStore(t *testing.T) {
	resetRootCmdForTest(t)
	resetAddCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)

	seed := `{"schema_version":"1","tasks":[{"id":"seedid01","description":"old","created_at":"2026-04-19T10:00:00Z","is_completed":false}]}`
	if err := os.WriteFile(absStore, []byte(seed), 0o600); err != nil {
		t.Fatal(err)
	}

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "add", "buy bread", "--complete-by", "2026-04-26T09:00:00Z"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr=%q)", err, errOut.String())
	}
	if errOut.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", errOut.String())
	}
	stdout := out.String()
	for _, label := range []string{"Created:", "Due:"} {
		if !strings.Contains(stdout, label) {
			t.Fatalf("stdout missing %q: %q", label, stdout)
		}
	}

	tasks, err := store.Load(absStore)
	if err != nil {
		t.Fatalf("store.Load: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("want 2 tasks (existing + new), got %d", len(tasks))
	}
	if tasks[0].ID != "seedid01" || tasks[0].Description != "old" {
		t.Fatalf("seed task lost or reordered: %+v", tasks[0])
	}
	if tasks[1].Description != "buy bread" {
		t.Fatalf("new task wrong description: %+v", tasks[1])
	}
	if tasks[1].ID == tasks[0].ID {
		t.Fatalf("ids must be distinct, got %q for both", tasks[0].ID)
	}
}

func TestAdd_MissingCompleteBy_Stderr(t *testing.T) {
	resetRootCmdForTest(t)
	resetAddCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "add", "x"})

	if err := rootCmd.Execute(); err == nil {
		t.Fatal("expected error")
	}
	es := errOut.String()
	if !strings.Contains(es, "add:") || !strings.Contains(es, "--complete-by is required") {
		t.Fatalf("stderr should mention add: and --complete-by is required, got %q", es)
	}
	if out.Len() != 0 {
		t.Fatalf("stdout must be empty on validation failure, got %q", out.String())
	}
	if _, err := os.Stat(absStore); !os.IsNotExist(err) {
		t.Fatalf("store file must not be created on validation failure, stat err = %v", err)
	}
}

func TestAdd_BadCompleteBy_Stderr(t *testing.T) {
	resetRootCmdForTest(t)
	resetAddCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "add", "x", "--complete-by", "tomorrow"})

	if err := rootCmd.Execute(); err == nil {
		t.Fatal("expected error")
	}
	es := errOut.String()
	for _, sub := range []string{"add:", "invalid --complete-by", "RFC 3339"} {
		if !strings.Contains(es, sub) {
			t.Fatalf("stderr missing %q, got %q", sub, es)
		}
	}
	if out.Len() != 0 {
		t.Fatalf("stdout must be empty on validation failure, got %q", out.String())
	}
	if _, err := os.Stat(absStore); !os.IsNotExist(err) {
		t.Fatalf("store file must not be created, stat err = %v", err)
	}
}

func TestAdd_EmptyDescription_Stderr(t *testing.T) {
	resetRootCmdForTest(t)
	resetAddCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "add", "   ", "--complete-by", "2026-04-25T17:00:00Z"})

	if err := rootCmd.Execute(); err == nil {
		t.Fatal("expected error")
	}
	es := errOut.String()
	if !strings.Contains(es, "add:") || !strings.Contains(es, "description must not be empty") {
		t.Fatalf("stderr should mention add: and 'description must not be empty', got %q", es)
	}
	if out.Len() != 0 {
		t.Fatalf("stdout must be empty on validation failure, got %q", out.String())
	}
	if _, err := os.Stat(absStore); !os.IsNotExist(err) {
		t.Fatalf("store file must not be created, stat err = %v", err)
	}
}

func TestAdd_LoadFailure_BadSchema_RoutesThroughHelper(t *testing.T) {
	resetRootCmdForTest(t)
	resetAddCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)
	if err := os.WriteFile(absStore, []byte(`{"schema_version":"99","tasks":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "add", "buy milk", "--complete-by", "2026-04-25T17:00:00Z"})

	if err := rootCmd.Execute(); err == nil {
		t.Fatal("expected error")
	}
	es := errOut.String()
	for _, sub := range []string{"add:", "task store schema is unsupported"} {
		if !strings.Contains(es, sub) {
			t.Fatalf("stderr missing %q, got %q", sub, es)
		}
	}
	if out.Len() != 0 {
		t.Fatalf("stdout must be empty on load failure, got %q", out.String())
	}
}

func TestAdd_SaveFailure_LockHeld_RoutesThroughHelper(t *testing.T) {
	resetRootCmdForTest(t)
	resetAddCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)
	if err := os.WriteFile(absStore, []byte(`{"schema_version":"1","tasks":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	h, err := store.TryExclusiveLock(absStore)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = h.Unlock() }()

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "add", "buy milk", "--complete-by", "2026-04-25T17:00:00Z"})

	if err := rootCmd.Execute(); err == nil {
		t.Fatal("expected error")
	}
	es := errOut.String()
	for _, sub := range []string{"add:", "another instance holds the task store lock", "close the other process or retry"} {
		if !strings.Contains(es, sub) {
			t.Fatalf("stderr missing %q, got %q", sub, es)
		}
	}
	if out.Len() != 0 {
		t.Fatalf("stdout must be empty when save is blocked by lock, got %q", out.String())
	}
}

func TestAdd_HelpFlag_ShowsRFC3339Example(t *testing.T) {
	resetRootCmdForTest(t)
	resetAddCmdForTest(t)
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"add", "--help"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr=%q)", err, errOut.String())
	}
	s := out.String()
	for _, sub := range []string{"--complete-by", "RFC 3339", "EOB", "2026-04-25T17:00:00Z", format.DefaultListEmptyAddExample} {
		if !strings.Contains(s, sub) {
			t.Fatalf("help output missing %q, got %q", sub, s)
		}
	}
}

// TestAdd_RoundTrip_TwoTasksDistinctIDs covers AC #7 by running add twice and
// reloading the store between runs.
func TestAdd_RoundTrip_TwoTasksDistinctIDs(t *testing.T) {
	resetRootCmdForTest(t)
	resetAddCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)

	for _, desc := range []string{"first", "second"} {
		resetRootCmdForTest(t)
		resetAddCmdForTest(t)
		out := new(bytes.Buffer)
		errOut := new(bytes.Buffer)
		rootCmd.SetOut(out)
		rootCmd.SetErr(errOut)
		rootCmd.SetArgs([]string{"--config", absCfg, "add", desc, "--complete-by", "2026-04-25T17:00:00Z"})
		if err := rootCmd.Execute(); err != nil {
			t.Fatalf("Execute %q: %v (stderr=%q)", desc, err, errOut.String())
		}
	}

	tasks, err := store.Load(absStore)
	if err != nil {
		t.Fatalf("store.Load: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("want 2 tasks, got %d", len(tasks))
	}
	if tasks[0].Description != "first" || tasks[1].Description != "second" {
		t.Fatalf("append order wrong: %+v", tasks)
	}
	if tasks[0].ID == tasks[1].ID {
		t.Fatalf("ids must be distinct, got %q twice", tasks[0].ID)
	}
}

// Sanity check that the on-disk JSON envelope matches the schema produced by
// the existing store layer (defends against accidental schema regression from
// the add path).
func TestAdd_OnDiskEnvelopeMatchesSchema(t *testing.T) {
	resetRootCmdForTest(t)
	resetAddCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "add", "x", "--complete-by", "2026-04-25T17:00:00Z"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr=%q)", err, errOut.String())
	}
	raw, err := os.ReadFile(absStore)
	if err != nil {
		t.Fatal(err)
	}
	var env struct {
		SchemaVersion string            `json:"schema_version"`
		Tasks         []json.RawMessage `json:"tasks"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("envelope JSON invalid: %v\n%s", err, raw)
	}
	if env.SchemaVersion != "1" {
		t.Fatalf("schema_version: want %q, got %q", "1", env.SchemaVersion)
	}
	if len(env.Tasks) != 1 {
		t.Fatalf("tasks: want 1, got %d", len(env.Tasks))
	}
}
