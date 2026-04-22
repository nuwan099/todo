package cmd

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
	"github.com/simple-demo-app-for-bmad/todo/internal/store"
)

func TestDelete_HappyPath_RemovesTask(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)

	ts := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	futureDue := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	tasks := []domain.Task{
		{ID: "keepme", Description: "stay", CreatedAt: ts, CompleteBy: futureDue, IsCompleted: false},
		{ID: "gone01", Description: "remove", CreatedAt: ts, CompleteBy: futureDue, IsCompleted: false},
	}
	if err := store.Save(absStore, tasks); err != nil {
		t.Fatal(err)
	}

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "delete", "gone01"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v (stderr=%q)", err, errOut.String())
	}
	if errOut.Len() != 0 {
		t.Fatalf("stderr: %q", errOut.String())
	}
	if got := out.String(); got != "Deleted task gone01.\n" {
		t.Fatalf("stdout: got %q", got)
	}

	reloaded, err := store.Load(absStore)
	if err != nil {
		t.Fatal(err)
	}
	if len(reloaded) != 1 || reloaded[0].ID != "keepme" {
		t.Fatalf("store: %+v", reloaded)
	}
}

func TestDelete_UnknownID_Stderr(t *testing.T) {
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
	rootCmd.SetArgs([]string{"--config", absCfg, "delete", "nope"})

	if err := rootCmd.Execute(); err == nil {
		t.Fatal("expected error")
	}
	es := errOut.String()
	if !strings.Contains(es, "delete:") || !strings.Contains(es, `no task with id "nope"`) {
		t.Fatalf("stderr: %q", es)
	}
	if out.Len() != 0 {
		t.Fatalf("stdout must be empty: %q", out.String())
	}
}

func TestDelete_EmptyStore_NotFound(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	absCfg, absStore := writeAddTestConfig(t, tmp)
	if err := store.Save(absStore, []domain.Task{}); err != nil {
		t.Fatal(err)
	}

	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "delete", "any"})

	if err := rootCmd.Execute(); err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(errOut.String(), `no task with id "any"`) {
		t.Fatalf("stderr: %q", errOut.String())
	}
	if out.Len() != 0 {
		t.Fatalf("stdout: %q", out.String())
	}
}
