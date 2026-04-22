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

func TestCompleted_Help_MentionsLayoutAndExample(t *testing.T) {
	resetRootCmdForTest(t)
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"completed", "--help"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	s := out.String()
	for _, sub := range []string{"todo completed", format.DefaultCompletedListStatusDone, "[x]", "SUMMARY", "OPEN", "OVERDUE"} {
		if !strings.Contains(s, sub) {
			t.Fatalf("completed help missing %q, got: %q", sub, s)
		}
	}
}

func assertCompletedEmptyStdoutF(t *testing.T, s string) {
	t.Helper()
	trimmed := strings.TrimRight(s, "\n")
	lines := strings.Split(trimmed, "\n")
	if len(lines) != 1 {
		t.Fatalf("want exactly 1 stdout line for empty completed (F-style), got %d: %q", len(lines), s)
	}
	if strings.Contains(s, "No open tasks.") {
		t.Fatalf("must not use default list empty copy: %q", s)
	}
	if !strings.HasPrefix(lines[0], "No completed tasks yet.") {
		t.Fatalf("unexpected empty-state line: %q", lines[0])
	}
	for _, sub := range []string{"todo list", "todo done"} {
		if !strings.Contains(s, sub) {
			t.Fatalf("stdout missing %q: %q", sub, s)
		}
	}
}

func TestCompleted_MixedStore_ShowsOnlyCompleted(t *testing.T) {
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
	rootCmd.SetArgs([]string{"--config", absCfg, "completed"})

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
	if strings.Contains(s, "open1111") || strings.Contains(s, "still open") {
		t.Fatalf("stdout should not list open task: %q", s)
	}
	for _, h := range []string{"ID", "STATUS", "[ ]", "CREATED", "DUE", "SUMMARY"} {
		if !strings.Contains(s, h) {
			t.Fatalf("stdout missing header %q: %q", h, s)
		}
	}
	if !strings.Contains(s, format.DefaultCompletedListStatusDone) || !strings.Contains(s, "[x]") {
		t.Fatalf("stdout want DONE + [x]: %q", s)
	}
}

func TestCompleted_AllOpen_EmptyStateMessage(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)

	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	futureDue := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	tasks := []domain.Task{
		{ID: "open1", Description: "a", CreatedAt: ts, CompleteBy: futureDue, IsCompleted: false},
	}
	if err := store.Save(absStore, tasks); err != nil {
		t.Fatal(err)
	}

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "completed"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	assertCompletedEmptyStdoutF(t, out.String())
}

func TestCompleted_NO_COLOR_StillPlainFOnBuffer(t *testing.T) {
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
	rootCmd.SetArgs([]string{"--config", absCfg, "completed"})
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

func TestCompleted_LoadFailure_BadSchema_RoutesThroughHelper(t *testing.T) {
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
	rootCmd.SetArgs([]string{"--config", absCfg, "completed"})

	if err := rootCmd.Execute(); err == nil {
		t.Fatal("expected error")
	}
	es := errOut.String()
	for _, sub := range []string{"completed:", "task store schema is unsupported"} {
		if !strings.Contains(es, sub) {
			t.Fatalf("stderr missing %q, got %q", sub, es)
		}
	}
	if out.Len() != 0 {
		t.Fatalf("stdout must be empty on load failure, got %q", out.String())
	}
}
