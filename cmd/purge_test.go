package cmd

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
	"github.com/simple-demo-app-for-bmad/todo/internal/store"
	"github.com/spf13/cobra"
)

func resetPurgeCmdForTest(t *testing.T) {
	t.Helper()
	if f := purgeCmd.Flags().Lookup("force"); f != nil {
		_ = f.Value.Set("false")
		f.Changed = false
	}
	if f := purgeCmd.Flags().Lookup("help"); f != nil {
		_ = f.Value.Set("false")
		f.Changed = false
	}
}

func TestPurge_Help_MentionsRiskAndForce(t *testing.T) {
	resetRootCmdForTest(t)
	resetPurgeCmdForTest(t)
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"purge", "--help"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	s := out.String()
	for _, sub := range []string{"destructive", "--force", "terminal", "backup", "purge"} {
		if !strings.Contains(s, sub) {
			t.Fatalf("purge help missing %q, got: %q", sub, s)
		}
	}
}

func TestPurge_EmptyStore_StdoutNoError(t *testing.T) {
	resetRootCmdForTest(t)
	resetPurgeCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)
	if err := os.WriteFile(absStore, []byte(`{"schema_version":"1","tasks":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetIn(strings.NewReader(""))
	rootCmd.SetArgs([]string{"--config", absCfg, "purge"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr=%q)", err, errOut.String())
	}
	if got := out.String(); got != "No tasks to purge.\n" {
		t.Fatalf("stdout: got %q", got)
	}
}

func TestPurge_NonInteractiveNoForce_Stderr(t *testing.T) {
	resetRootCmdForTest(t)
	resetPurgeCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)
	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	if err := store.Save(absStore, []domain.Task{
		{ID: "a", Description: "x", CreatedAt: ts, CompleteBy: ts, IsCompleted: false},
	}); err != nil {
		t.Fatal(err)
	}
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetIn(strings.NewReader(""))
	rootCmd.SetArgs([]string{"--config", absCfg, "purge"})
	if err := rootCmd.Execute(); err == nil {
		t.Fatal("expected error")
	}
	es := errOut.String()
	if !strings.Contains(es, "purge:") || !strings.Contains(es, "--force") {
		t.Fatalf("stderr: %q", es)
	}
	if out.Len() != 0 {
		t.Fatalf("stdout must be empty: %q", out.String())
	}
}

func TestPurge_Force_SkipsPromptEvenIfInteractive(t *testing.T) {
	resetRootCmdForTest(t)
	resetPurgeCmdForTest(t)
	old := stdinInteractive
	stdinInteractive = func(*cobra.Command) bool { return true }
	t.Cleanup(func() { stdinInteractive = old })

	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)
	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	if err := store.Save(absStore, []domain.Task{
		{ID: "z", Description: "x", CreatedAt: ts, CompleteBy: ts, IsCompleted: false},
	}); err != nil {
		t.Fatal(err)
	}
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	// Empty stdin — would fail prompt if --force did not skip it.
	rootCmd.SetIn(strings.NewReader(""))
	rootCmd.SetArgs([]string{"--config", absCfg, "purge", "--force"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr=%q)", err, errOut.String())
	}
	if out.String() != "Purged all tasks.\n" {
		t.Fatalf("stdout: %q", out.String())
	}
}

func TestPurge_Force_ClearsStore(t *testing.T) {
	resetRootCmdForTest(t)
	resetPurgeCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)
	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	if err := store.Save(absStore, []domain.Task{
		{ID: "a", Description: "x", CreatedAt: ts, CompleteBy: ts, IsCompleted: false},
	}); err != nil {
		t.Fatal(err)
	}
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetIn(strings.NewReader(""))
	rootCmd.SetArgs([]string{"--config", absCfg, "purge", "--force"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr=%q)", err, errOut.String())
	}
	if out.String() != "Purged all tasks.\n" {
		t.Fatalf("stdout: %q", out.String())
	}
	reloaded, err := store.Load(absStore)
	if err != nil {
		t.Fatal(err)
	}
	if len(reloaded) != 0 {
		t.Fatalf("want empty store, got %+v", reloaded)
	}
}

func TestPurge_InteractiveDecline_NoChange(t *testing.T) {
	resetRootCmdForTest(t)
	resetPurgeCmdForTest(t)
	old := stdinInteractive
	stdinInteractive = func(*cobra.Command) bool { return true }
	t.Cleanup(func() { stdinInteractive = old })

	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)
	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	if err := store.Save(absStore, []domain.Task{
		{ID: "keepme", Description: "x", CreatedAt: ts, CompleteBy: ts, IsCompleted: false},
	}); err != nil {
		t.Fatal(err)
	}
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetIn(strings.NewReader("n\n"))
	rootCmd.SetArgs([]string{"--config", absCfg, "purge"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr=%q)", err, errOut.String())
	}
	if out.Len() != 0 {
		t.Fatalf("expected no stdout on cancel, got %q", out.String())
	}
	if !strings.Contains(errOut.String(), "cancelled") {
		t.Fatalf("expected cancelled on stderr, got %q", errOut.String())
	}
	reloaded, err := store.Load(absStore)
	if err != nil {
		t.Fatal(err)
	}
	if len(reloaded) != 1 || reloaded[0].ID != "keepme" {
		t.Fatalf("store should be unchanged, got %+v", reloaded)
	}
}

func TestPurge_InteractiveEnter_Cancelled(t *testing.T) {
	resetRootCmdForTest(t)
	resetPurgeCmdForTest(t)
	old := stdinInteractive
	stdinInteractive = func(*cobra.Command) bool { return true }
	t.Cleanup(func() { stdinInteractive = old })

	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)
	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	if err := store.Save(absStore, []domain.Task{
		{ID: "keep", Description: "x", CreatedAt: ts, CompleteBy: ts, IsCompleted: false},
	}); err != nil {
		t.Fatal(err)
	}
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetIn(strings.NewReader("\n"))
	rootCmd.SetArgs([]string{"--config", absCfg, "purge"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	reloaded, err := store.Load(absStore)
	if err != nil {
		t.Fatal(err)
	}
	if len(reloaded) != 1 {
		t.Fatalf("expected cancel on Enter, got %+v", reloaded)
	}
}

func TestPurge_InteractiveYes_Clears(t *testing.T) {
	resetRootCmdForTest(t)
	resetPurgeCmdForTest(t)
	old := stdinInteractive
	stdinInteractive = func(*cobra.Command) bool { return true }
	t.Cleanup(func() { stdinInteractive = old })

	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)
	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	if err := store.Save(absStore, []domain.Task{
		{ID: "gone", Description: "x", CreatedAt: ts, CompleteBy: ts, IsCompleted: false},
	}); err != nil {
		t.Fatal(err)
	}
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetIn(strings.NewReader("yes\n"))
	rootCmd.SetArgs([]string{"--config", absCfg, "purge"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr=%q)", err, errOut.String())
	}
	if out.String() != "Purged all tasks.\n" {
		t.Fatalf("stdout: %q", out.String())
	}
	reloaded, err := store.Load(absStore)
	if err != nil {
		t.Fatal(err)
	}
	if len(reloaded) != 0 {
		t.Fatalf("want empty, got %+v", reloaded)
	}
}

func TestPurge_ExclusiveLockHeld_Stderr(t *testing.T) {
	resetRootCmdForTest(t)
	resetPurgeCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)
	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	if err := store.Save(absStore, []domain.Task{
		{ID: "x", Description: "y", CreatedAt: ts, CompleteBy: ts, IsCompleted: false},
	}); err != nil {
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
	rootCmd.SetIn(strings.NewReader(""))
	rootCmd.SetArgs([]string{"--config", absCfg, "purge", "--force"})
	if err := rootCmd.Execute(); err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(errOut.String(), "purge:") {
		t.Fatalf("expected purge error on stderr, got %q", errOut.String())
	}
	if out.Len() != 0 {
		t.Fatalf("stdout must be empty on lock failure, got %q", out.String())
	}
}
