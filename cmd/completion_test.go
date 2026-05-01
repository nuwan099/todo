package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestCompletion_PowerShell_ScriptUsesBuiltinCompleter(t *testing.T) {
	resetRootCmdForTest(t)
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"completion", "powershell"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if errOut.Len() != 0 {
		t.Fatalf("expected empty stderr on success, got %q", errOut.String())
	}
	s := out.String()
	// Runtime completions come from the hidden __completeNoDesc command (same tree as --help).
	for _, sub := range []string{cobra.ShellCompNoDescRequestCmd, "Register-ArgumentCompleter", "todo"} {
		if !strings.Contains(s, sub) {
			t.Fatalf("expected generated script to mention %q, got snippet (first 400 chars): %q", sub, truncateForErr(s, 400))
		}
	}
}

func TestCompletion_PowerShell_Help(t *testing.T) {
	resetRootCmdForTest(t)
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"completion", "powershell", "--help"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if !strings.Contains(out.String(), "PowerShell") {
		t.Fatalf("expected powershell --help to describe PowerShell, got: %q", out.String())
	}
}

func shellCompleteLines(t *testing.T, args ...string) string {
	t.Helper()
	resetRootCmdForTest(t)
	resetAddCmdForTest(t)
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs(args)
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute(%v): %v stderr=%q", args, err, errOut.String())
	}
	// Cobra v1.10+ writes "Completion ended with directive: ..." to stderr during completion
	// calls; filter it out before asserting silence so tests aren't brittle to Cobra internals.
	errLines := strings.Split(errOut.String(), "\n")
	var unexpectedErr []string
	for _, line := range errLines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && !strings.HasPrefix(trimmed, "Completion ended with directive:") {
			unexpectedErr = append(unexpectedErr, line)
		}
	}
	if len(unexpectedErr) > 0 {
		t.Errorf("shellCompleteLines(%v): unexpected stderr output: %q", args, strings.Join(unexpectedErr, "\n"))
	}
	raw := out.String()
	var b strings.Builder
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, ":") {
			break
		}
		if line != "" {
			b.WriteString(line)
			b.WriteByte(' ')
		}
	}
	return b.String()
}

func TestCompletion_BuiltinRootSubcommands(t *testing.T) {
	got := shellCompleteLines(t, cobra.ShellCompNoDescRequestCmd, "")
	for _, sub := range []string{"add", "list", "config", "done", "delete", "completed", "watch", "purge", "version", "completion"} {
		if !strings.Contains(got, sub) {
			t.Fatalf("root completions should include %q, got %q", sub, got)
		}
	}
}

func TestCompletion_BuiltinAddFlags(t *testing.T) {
	got := shellCompleteLines(t, cobra.ShellCompNoDescRequestCmd, "add", "--")
	for _, sub := range []string{"--config", "--complete-by"} {
		if !strings.Contains(got, sub) {
			t.Fatalf("add flag completions should include %q, got %q", sub, got)
		}
	}
}

func TestCompletion_BuiltinConfigFlags(t *testing.T) {
	got := shellCompleteLines(t, cobra.ShellCompNoDescRequestCmd, "config", "--")
	if !strings.Contains(got, "--check-store") {
		t.Fatalf("config flag completions should include --check-store, got %q", got)
	}
}

func TestCompletion_BuiltinPurgeFlags(t *testing.T) {
	got := shellCompleteLines(t, cobra.ShellCompNoDescRequestCmd, "purge", "--")
	if !strings.Contains(got, "--force") {
		t.Fatalf("purge flag completions should include --force, got %q", got)
	}
}

func truncateForErr(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", "\\n")
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
