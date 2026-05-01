package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/simple-demo-app-for-bmad/todo/internal/store"
	"github.com/spf13/cobra"
)

// resetAllHelpFlagsForTest clears lazily-added --help flag state on every command. Required
// after any test runs a subcommand with --help so the next Execute does not print help again.
func resetAllHelpFlagsForTest(t *testing.T, cmds ...*cobra.Command) {
	t.Helper()
	for _, c := range cmds {
		if c == nil {
			continue
		}
		if f := c.Flags().Lookup("help"); f != nil {
			_ = f.Value.Set("false")
			f.Changed = false
		}
	}
}

func resetRootCmdForTest(t *testing.T) {
	t.Helper()
	// Wide enough for default list fixtures (Story 3.5); narrow-width behavior is covered in internal/format tests.
	t.Setenv("COLUMNS", "200")
	stdinInteractive = defaultStdinInteractive
	rootCmd.SetArgs(nil)
	resetAllHelpFlagsForTest(t,
		rootCmd, addCmd, listCmd, doneCmd, deleteCmd, completedCmd, configCmd, watchCmd, versionCmd,
		completionCmd, completionPowerShellCmd, purgeCmd, serveCmd,
	)
	if f := rootCmd.PersistentFlags().Lookup("config"); f != nil {
		_ = f.Value.Set(f.DefValue)
		f.Changed = false
	}
	if f := configCmd.Flags().Lookup("check-store"); f != nil {
		_ = f.Value.Set("false")
		f.Changed = false
	}
	if f := purgeCmd.Flags().Lookup("force"); f != nil {
		_ = f.Value.Set("false")
		f.Changed = false
	}
	for _, name := range []string{"incomplete", "completed", "overdue"} {
		if f := listCmd.Flags().Lookup(name); f != nil {
			_ = f.Value.Set("false")
			f.Changed = false
		}
	}
}

func TestRootHelp_PrintsUsageToStdout(t *testing.T) {
	resetRootCmdForTest(t)
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--help"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	s := out.String()
	if strings.TrimSpace(s) == "" {
		t.Fatal("expected non-empty stdout")
	}
	if !strings.Contains(s, "todo") {
		t.Fatalf("expected usage to mention todo, got: %q", s)
	}
	if !strings.Contains(s, "lock") {
		t.Fatalf("expected help to document store locking, got: %q", s)
	}
	if !strings.Contains(s, "conflict") {
		t.Fatalf("expected help to use the word 'conflict', got: %q", s)
	}
	if !strings.Contains(s, "watch") {
		t.Fatalf("expected help to list watch command, got: %q", s)
	}
	if !strings.Contains(s, "completion") {
		t.Fatalf("expected help to list completion command, got: %q", s)
	}
	if !strings.Contains(s, "add") {
		t.Fatalf("expected help to list add command, got: %q", s)
	}
	if !strings.Contains(s, "list") {
		t.Fatalf("expected help to list list command, got: %q", s)
	}
	for _, sub := range []string{"done", "completed", "config", "version", "todo/config.toml", "UserConfigDir"} {
		if !strings.Contains(s, sub) {
			t.Fatalf("expected help to mention %q, got: %q", sub, s)
		}
	}
	for _, sub := range []string{"stdout", "stderr", "Exit code 0"} {
		if !strings.Contains(s, sub) {
			t.Fatalf("AC #4: root help must document stream/exit contract %q, got: %q", sub, s)
		}
	}
}

func TestConfig_Help_MentionsStdoutFields(t *testing.T) {
	resetRootCmdForTest(t)
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"config", "--help"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	s := out.String()
	for _, sub := range []string{"config_file:", "storage.path:", "check-store", "UserConfigDir"} {
		if !strings.Contains(s, sub) {
			t.Fatalf("config help missing %q, got: %q", sub, s)
		}
	}
}

func TestVersion_Help_MentionsStdout(t *testing.T) {
	resetRootCmdForTest(t)
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"version", "--help"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	s := out.String()
	if !strings.Contains(s, "stdout") {
		t.Fatalf("version help should mention stdout, got: %q", s)
	}
}

func TestVersionCommand_PrintsVersionToStdout(t *testing.T) {
	resetRootCmdForTest(t)
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"version"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if !strings.Contains(out.String(), Version) {
		t.Fatalf("expected %q in stdout, got %q", Version, out.String())
	}
	if errOut.Len() != 0 {
		t.Fatalf("version success must leave stderr empty, got %q", errOut.String())
	}
}

func TestConfigCommand_MissingFile_StderrNonZero(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	missing := filepath.Join(tmp, "missing.toml")
	absMissing, err := filepath.Abs(missing)
	if err != nil {
		t.Fatal(err)
	}
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absMissing, "config"})

	if err := rootCmd.Execute(); err == nil {
		t.Fatal("expected error")
	}
	if strings.TrimSpace(errOut.String()) == "" {
		t.Fatal("expected non-empty stderr")
	}
}

func TestConfigCommand_ValidTOMLStdout(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	store := filepath.Join(tmp, "tasks.json")
	absStore, err := filepath.Abs(store)
	if err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(tmp, "config.toml")
	content := "autosave_interval_seconds = 0\n\n[storage]\npath = \"" + filepath.ToSlash(absStore) + "\"\n"
	if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	absCfg, err := filepath.Abs(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "config"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if errOut.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", errOut.String())
	}
	s := out.String()
	if !strings.Contains(s, "config_file:") || !strings.Contains(s, "storage.path:") {
		t.Fatalf("unexpected stdout: %q", s)
	}
}

func TestConfigCommand_CheckStore_BadSchema_StderrNonZero(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	storeFile := filepath.Join(tmp, "tasks.json")
	absStore, err := filepath.Abs(storeFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(storeFile, []byte(`{"schema_version":"bad","tasks":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(tmp, "config.toml")
	content := "autosave_interval_seconds = 0\n\n[storage]\npath = \"" + filepath.ToSlash(absStore) + "\"\n"
	if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	absCfg, err := filepath.Abs(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "config", "--check-store"})

	if err := rootCmd.Execute(); err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(errOut.String(), "config:") {
		t.Fatalf("expected config error on stderr, got %q", errOut.String())
	}
	if out.Len() != 0 {
		t.Fatalf("AC #1: failed --check-store must NOT emit stdout, got %q", out.String())
	}
}

func TestConfigCommand_CheckStore_LegitimatelyEmpty_Success(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	storeFile := filepath.Join(tmp, "tasks.json")
	absStore, err := filepath.Abs(storeFile)
	if err != nil {
		t.Fatal(err)
	}
	// Valid envelope with zero tasks: FR15 boundary — must NOT be reported as a failure.
	if err := os.WriteFile(storeFile, []byte(`{"schema_version":"1","tasks":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(tmp, "config.toml")
	content := "autosave_interval_seconds = 0\n\n[storage]\npath = \"" + filepath.ToSlash(absStore) + "\"\n"
	if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	absCfg, err := filepath.Abs(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "config", "--check-store"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute: want success on empty-but-valid store, got %v (stderr=%q)", err, errOut.String())
	}
	if errOut.Len() != 0 {
		t.Fatalf("expected empty stderr for legitimate-empty store, got %q", errOut.String())
	}
}

func TestConfigCommand_CheckStore_BadSchema_HelperWording(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	storeFile := filepath.Join(tmp, "tasks.json")
	absStore, err := filepath.Abs(storeFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(storeFile, []byte(`{"schema_version":"99","tasks":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(tmp, "config.toml")
	content := "autosave_interval_seconds = 0\n\n[storage]\npath = \"" + filepath.ToSlash(absStore) + "\"\n"
	if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	absCfg, err := filepath.Abs(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "config", "--check-store"})

	if err := rootCmd.Execute(); err == nil {
		t.Fatal("expected error")
	}
	es := errOut.String()
	for _, sub := range []string{"config:", "task store schema is unsupported", `"99"`, "back up the file"} {
		if !strings.Contains(es, sub) {
			t.Fatalf("missing %q in stderr: %q", sub, es)
		}
	}
}

func TestConfigCommand_CheckStore_ExclusiveLockHeld_StderrNonZero(t *testing.T) {
	resetRootCmdForTest(t)
	tmp := t.TempDir()
	storeFile := filepath.Join(tmp, "tasks.json")
	absStore, err := filepath.Abs(storeFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(storeFile, []byte(`{"schema_version":"1","tasks":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	h, err := store.TryExclusiveLock(absStore)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = h.Unlock() }()

	cfgPath := filepath.Join(tmp, "config.toml")
	content := "autosave_interval_seconds = 0\n\n[storage]\npath = \"" + filepath.ToSlash(absStore) + "\"\n"
	if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	absCfg, err := filepath.Abs(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--config", absCfg, "config", "--check-store"})

	if err := rootCmd.Execute(); err == nil {
		t.Fatal("expected error")
	}
	es := errOut.String()
	if !strings.Contains(es, "config:") || !strings.Contains(es, "lock") {
		t.Fatalf("expected lock message on stderr, got %q", es)
	}
}

func TestRoot_UnknownSubcommand_StderrNonEmpty(t *testing.T) {
	resetRootCmdForTest(t)
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"this-subcommand-does-not-exist"})

	if err := rootCmd.Execute(); err == nil {
		t.Fatal("expected error for unknown subcommand")
	}
	if out.Len() != 0 {
		t.Fatalf("expected no stdout on unknown subcommand (errors belong on stderr), got %q", out.String())
	}
	if strings.TrimSpace(errOut.String()) == "" {
		t.Fatal("expected non-empty stderr for unknown subcommand")
	}
}

func TestRoot_UnknownPersistentFlag_StderrNonEmpty(t *testing.T) {
	resetRootCmdForTest(t)
	out := new(bytes.Buffer)
	errOut := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	rootCmd.SetArgs([]string{"--not-a-real-root-flag"})

	if err := rootCmd.Execute(); err == nil {
		t.Fatal("expected error for unknown flag")
	}
	// Cobra may print full usage to stdout on unknown flags; the diagnostic line is on stderr.
	if strings.TrimSpace(errOut.String()) == "" {
		t.Fatal("expected non-empty stderr for unknown root flag")
	}
}
