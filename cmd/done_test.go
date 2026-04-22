package cmd

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
	"github.com/simple-demo-app-for-bmad/todo/internal/store"
)

func TestDone_Help_MentionsAffordanceAndExample(t *testing.T) {
	resetRootCmdForTest(t)
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"done", "--help"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	s := out.String()
	for _, sub := range []string{"[ ] todo done", "todo done open1111"} {
		if !strings.Contains(s, sub) {
			t.Fatalf("done help missing %q, got: %q", sub, s)
		}
	}
}

func TestDone_HappyPath_MarksCompleted(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)

	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	futureDue := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	tasks := []domain.Task{
		{ID: "open1111", Description: "still open", CreatedAt: ts, CompleteBy: futureDue, IsCompleted: false},
	}
	if err := store.Save(absStore, tasks); err != nil {
		t.Fatal(err)
	}

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "done", "open1111"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr=%q)", err, errOut.String())
	}
	if errOut.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", errOut.String())
	}
	if got := out.String(); got != "Marked task open1111 done.\n" {
		t.Fatalf("stdout: got %q", got)
	}

	reloaded, err := store.Load(absStore)
	if err != nil {
		t.Fatal(err)
	}
	if len(reloaded) != 1 || !reloaded[0].IsCompleted {
		t.Fatalf("store: %+v", reloaded)
	}
}

func TestDone_UnknownID_Stderr(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)
	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	if err := store.Save(absStore, []domain.Task{
		{ID: "only", Description: "x", CreatedAt: ts, CompleteBy: ts, IsCompleted: false},
	}); err != nil {
		t.Fatal(err)
	}

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "done", "nope"})

	if err := rootCmd.Execute(); err == nil {
		t.Fatal("expected error")
	}
	es := errOut.String()
	if !strings.Contains(es, "done:") || !strings.Contains(es, `no task with id "nope"`) {
		t.Fatalf("stderr: %q", es)
	}
	if out.Len() != 0 {
		t.Fatalf("stdout must be empty: %q", out.String())
	}
}

func TestDone_AlreadyCompleted_Stderr(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)
	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	if err := store.Save(absStore, []domain.Task{
		{ID: "x", Description: "y", CreatedAt: ts, CompleteBy: ts, IsCompleted: true},
	}); err != nil {
		t.Fatal(err)
	}

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "done", "x"})

	if err := rootCmd.Execute(); err == nil {
		t.Fatal("expected error")
	}
	es := errOut.String()
	if !strings.Contains(es, "done:") || !strings.Contains(es, `already completed`) {
		t.Fatalf("stderr: %q", es)
	}
	if out.Len() != 0 {
		t.Fatalf("stdout must be empty: %q", out.String())
	}
}

func TestDone_EmptyID_Stderr(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)
	if err := os.WriteFile(absStore, []byte(`{"schema_version":"1","tasks":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "done", ""})

	if err := rootCmd.Execute(); err == nil {
		t.Fatal("expected error")
	}
	es := errOut.String()
	if !strings.Contains(es, "done:") || !strings.Contains(es, "must not be empty") {
		t.Fatalf("stderr: %q", es)
	}
}
