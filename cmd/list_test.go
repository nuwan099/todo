package cmd

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
	"github.com/simple-demo-app-for-bmad/todo/internal/format"
	"github.com/simple-demo-app-for-bmad/todo/internal/store"
)

// assertDefaultListEmptyStdoutF asserts F-style stdout when there are zero incomplete tasks (buffer ⇒ plain layout).
func assertDefaultListEmptyStdoutF(t *testing.T, s string) {
	t.Helper()
	trimmed := strings.TrimRight(s, "\n")
	lines := strings.Split(trimmed, "\n")
	if len(lines) != 1 {
		t.Fatalf("want exactly 1 stdout line for empty incomplete list (F-style), got %d: %q", len(lines), s)
	}
	if !strings.HasPrefix(lines[0], "No open tasks.") {
		t.Fatalf("unexpected empty-state line: %q", lines[0])
	}
	for _, sub := range []string{"add", "--complete-by", format.DefaultListEmptyAddExample} {
		if !strings.Contains(s, sub) {
			t.Fatalf("stdout missing %q: %q", sub, s)
		}
	}
}

func assertCompletedListEmptyStdoutF(t *testing.T, s string) {
	t.Helper()
	trimmed := strings.TrimRight(s, "\n")
	lines := strings.Split(trimmed, "\n")
	if len(lines) != 1 {
		t.Fatalf("want exactly 1 stdout line for empty completed list (F-style), got %d: %q", len(lines), s)
	}
	if !strings.HasPrefix(lines[0], "No completed tasks yet.") {
		t.Fatalf("unexpected empty-state line: %q", lines[0])
	}
	for _, sub := range []string{"todo list -i", "todo done"} {
		if !strings.Contains(s, sub) {
			t.Fatalf("stdout missing %q: %q", sub, s)
		}
	}
}

func assertUnifiedListEmptyStdoutF(t *testing.T, s string) {
	t.Helper()
	trimmed := strings.TrimRight(s, "\n")
	lines := strings.Split(trimmed, "\n")
	if len(lines) != 1 {
		t.Fatalf("want exactly 1 stdout line for empty unified list (F-style), got %d: %q", len(lines), s)
	}
	if !strings.HasPrefix(lines[0], "No tasks yet.") {
		t.Fatalf("unexpected empty-state line: %q", lines[0])
	}
	for _, sub := range []string{"add", "--complete-by", format.DefaultListEmptyAddExample} {
		if !strings.Contains(s, sub) {
			t.Fatalf("stdout missing %q: %q", sub, s)
		}
	}
}

func TestList_Default_MixedStore_ShowsAllTasks(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)

	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	futureDue := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	tasks := []domain.Task{
		{ID: "open1111", Description: "still open", CreatedAt: ts, CompleteBy: futureDue, IsCompleted: false},
		{ID: "done2222", Description: "finished", CreatedAt: ts, CompleteBy: ts, IsCompleted: true},
	}
	if err := store.Save(absStore, tasks); err != nil {
		t.Fatal(err)
	}

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "list"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr=%q)", err, errOut.String())
	}
	if errOut.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", errOut.String())
	}
	s := out.String()
	if !strings.Contains(s, "done2222") || !strings.Contains(s, "finished") {
		t.Fatalf("stdout missing completed task: %q", s)
	}
	if !strings.Contains(s, "open1111") || !strings.Contains(s, "still open") {
		t.Fatalf("stdout missing open task: %q", s)
	}
	for _, h := range []string{"ID", "STATUS", "[ ]", "CREATED", "DUE", "SUMMARY"} {
		if !strings.Contains(s, h) {
			t.Fatalf("stdout missing header %q: %q", h, s)
		}
	}
	if !strings.Contains(s, format.DefaultCompletedListStatusDone) || !strings.Contains(s, "[x]") {
		t.Fatalf("stdout want DONE + [x] for completed row: %q", s)
	}
	if !strings.Contains(s, format.DefaultListStatusOpen) || !strings.Contains(s, "[ ] todo done open1111") {
		t.Fatalf("stdout want OPEN row: %q", s)
	}
}

func TestList_CompletedFlag_ShowsOnlyDone(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)

	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	futureDue := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	tasks := []domain.Task{
		{ID: "open1111", Description: "still open", CreatedAt: ts, CompleteBy: futureDue, IsCompleted: false},
		{ID: "done2222", Description: "finished", CreatedAt: ts, CompleteBy: ts, IsCompleted: true},
	}
	if err := store.Save(absStore, tasks); err != nil {
		t.Fatal(err)
	}

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "list", "-c"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	s := out.String()
	if !strings.Contains(s, "done2222") || strings.Contains(s, "open1111") {
		t.Fatalf("want only completed row: %q", s)
	}
}

func TestList_OverdueFlag_ShowsOnlyOverdue(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)

	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	past := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	futureDue := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	tasks := []domain.Task{
		{ID: "onTime", Description: "ok", CreatedAt: ts, CompleteBy: futureDue, IsCompleted: false},
		{ID: "late1", Description: "late", CreatedAt: past, CompleteBy: past, IsCompleted: false},
	}
	if err := store.Save(absStore, tasks); err != nil {
		t.Fatal(err)
	}

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "list", "-o"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	s := out.String()
	if !strings.Contains(s, "late1") || !strings.Contains(s, format.DefaultListStatusOverdue) {
		t.Fatalf("want overdue row: %q", s)
	}
	if strings.Contains(s, "onTime") {
		t.Fatalf("did not want on-time row: %q", s)
	}
}

func TestList_OverdueFlag_EmptyWhenNoneOverdue(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)

	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	futureDue := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	tasks := []domain.Task{
		{ID: "onTime", Description: "ok", CreatedAt: ts, CompleteBy: futureDue, IsCompleted: false},
	}
	if err := store.Save(absStore, tasks); err != nil {
		t.Fatal(err)
	}

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "list", "--overdue"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	s := out.String()
	trimmed := strings.TrimRight(s, "\n")
	lines := strings.Split(trimmed, "\n")
	if len(lines) != 1 {
		t.Fatalf("want single-line F-style empty overdue: %q", s)
	}
	if !strings.HasPrefix(lines[0], "No overdue tasks.") {
		t.Fatalf("got: %q", s)
	}
}

func TestList_MutuallyExclusiveFlags(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	absCfg, _ := writeAddTestConfig(t, tmp)
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "list", "-i", "-c"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error")
	}
	errMsg := err.Error()
	if !strings.Contains(errMsg, "incomplete") || !strings.Contains(errMsg, "completed") {
		t.Fatalf("error should mention conflicting flags: %v (stderr=%q stdout=%q)", err, errOut.String(), out.String())
	}
}

func TestList_IncompleteFlag_ShowsOnlyOpen(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)

	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	futureDue := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	tasks := []domain.Task{
		{ID: "open1111", Description: "still open", CreatedAt: ts, CompleteBy: futureDue, IsCompleted: false},
		{ID: "done2222", Description: "finished", CreatedAt: ts, CompleteBy: ts, IsCompleted: true},
	}
	if err := store.Save(absStore, tasks); err != nil {
		t.Fatal(err)
	}

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "list", "--incomplete"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr=%q)", err, errOut.String())
	}
	if errOut.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", errOut.String())
	}
	s := out.String()
	if !strings.Contains(s, "open1111") || !strings.Contains(s, "still open") {
		t.Fatalf("stdout missing open task: %q", s)
	}
	if strings.Contains(s, "done2222") || strings.Contains(s, "finished") {
		t.Fatalf("stdout should not list completed task: %q", s)
	}
	for _, h := range []string{"ID", "STATUS", "[ ]", "CREATED", "DUE", "SUMMARY"} {
		if !strings.Contains(s, h) {
			t.Fatalf("stdout missing header %q: %q", h, s)
		}
	}
	if !strings.Contains(s, "[ ] todo done open1111") {
		t.Fatalf("stdout missing affordance for id: %q", s)
	}
}

func TestList_Default_ShowsCompletedWhenAllCompleted(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)

	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	tasks := []domain.Task{
		{ID: "done1", Description: "a", CreatedAt: ts, CompleteBy: ts, IsCompleted: true},
	}
	if err := store.Save(absStore, tasks); err != nil {
		t.Fatal(err)
	}

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "list"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	s := out.String()
	if !strings.Contains(s, "done1") || !strings.Contains(s, format.DefaultCompletedListStatusDone) {
		t.Fatalf("stdout want completed row: %q", s)
	}
}

func TestList_Incomplete_AllCompleted_EmptyStateMessage(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)

	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	tasks := []domain.Task{
		{ID: "done1", Description: "a", CreatedAt: ts, CompleteBy: ts, IsCompleted: true},
	}
	if err := store.Save(absStore, tasks); err != nil {
		t.Fatal(err)
	}

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "list", "--incomplete"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	assertDefaultListEmptyStdoutF(t, out.String())
}

func TestList_NO_COLOR_StillPlainFOnBuffer(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)
	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	tasks := []domain.Task{
		{ID: "d1", Description: "x", CreatedAt: ts, CompleteBy: ts, IsCompleted: true},
	}
	if err := store.Save(absStore, tasks); err != nil {
		t.Fatal(err)
	}
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "list"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	s := out.String()
	if strings.Contains(s, "\x1b") {
		t.Fatalf("stdout must not contain ANSI: %q", s)
	}
	if !strings.Contains(s, "d1") || !strings.Contains(s, format.DefaultCompletedListStatusDone) {
		t.Fatalf("expected TSV row: %q", s)
	}
}

func TestList_OverdueTask_ShowsOVERDUE(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)

	past := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	tasks := []domain.Task{
		{ID: "late1", Description: "late work", CreatedAt: past, CompleteBy: past, IsCompleted: false},
	}
	if err := store.Save(absStore, tasks); err != nil {
		t.Fatal(err)
	}

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "list", "--incomplete"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr=%q)", err, errOut.String())
	}
	if errOut.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", errOut.String())
	}
	s := out.String()
	if !strings.Contains(s, "late1") || !strings.Contains(s, format.DefaultListStatusOverdue) {
		t.Fatalf("stdout want OVERDUE row: %q", s)
	}
}

func TestList_NO_COLOR_Overdue_ShowsOVERDUEInOutput(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)

	past := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	tasks := []domain.Task{
		{ID: "lateNC", Description: "late no color", CreatedAt: past, CompleteBy: past, IsCompleted: false},
	}
	if err := store.Save(absStore, tasks); err != nil {
		t.Fatal(err)
	}

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "list", "--incomplete"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr=%q)", err, errOut.String())
	}
	if errOut.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", errOut.String())
	}
	s := out.String()
	if strings.Contains(s, "\x1b") {
		t.Fatalf("stdout must not contain ANSI: %q", s)
	}
	if !strings.Contains(s, "lateNC") || !strings.Contains(s, format.DefaultListStatusOverdue) {
		t.Fatalf("stdout want OVERDUE row with NO_COLOR: %q", s)
	}
}

func TestList_LoadFailure_BadSchema_RoutesThroughHelper(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)
	if err := os.WriteFile(absStore, []byte(`{"schema_version":"99","tasks":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "list"})

	if err := rootCmd.Execute(); err == nil {
		t.Fatal("expected error")
	}
	es := errOut.String()
	for _, sub := range []string{"list:", "task store schema is unsupported"} {
		if !strings.Contains(es, sub) {
			t.Fatalf("stderr missing %q, got %q", sub, es)
		}
	}
	if out.Len() != 0 {
		t.Fatalf("stdout must be empty on load failure, got %q", out.String())
	}
}

func TestList_MissingStoreFile_ExitZero(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	absCfg, _ := writeAddTestConfig(t, tmp)
	// no tasks.json created — Load returns nil, nil

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "list"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr=%q)", err, errOut.String())
	}
	if errOut.Len() != 0 {
		t.Fatalf("stderr: %q", errOut.String())
	}
	assertUnifiedListEmptyStdoutF(t, out.String())
}

func TestList_Help_MentionsViews(t *testing.T) {
	resetRootCmdForTest(t)
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"list", "--help"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	s := out.String()
	for _, sub := range []string{"-i", "-c", "-o", "incomplete", "completed", "overdue"} {
		if !strings.Contains(s, sub) {
			t.Fatalf("list help should mention filter flags, missing %q: %q", sub, s)
		}
	}
	for _, sub := range []string{"DONE", "OPEN", "OVERDUE", "todo list", "ID", "SUMMARY", "[ ] todo done"} {
		if !strings.Contains(s, sub) {
			t.Fatalf("list help missing %q, got: %q", sub, s)
		}
	}
}
