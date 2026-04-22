package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestValidateStoragePath(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	validStore, err := filepath.Abs(filepath.Join(tmp, "store.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateStoragePath(validStore); err != nil {
		t.Fatalf("valid path: %v", err)
	}
	if err := ValidateStoragePath(`relative-only.json`); err == nil {
		t.Fatal("expected error for relative path")
	}
	if err := ValidateStoragePath(validStore + `\..` + `\x`); err == nil {
		t.Fatal("expected error for dot-dot")
	}
	if err := ValidateStoragePath(""); err == nil {
		t.Fatal("expected error for empty")
	}
	if runtime.GOOS == "windows" {
		if err := ValidateStoragePath(`\\.\C:`); err == nil {
			t.Fatal("expected error for path without file component")
		}
	}
}

func TestLoad_ValidTOML(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	storePath := filepath.Join(tmp, "tasks.json")
	absStore, err := filepath.Abs(storePath)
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
	cfg, err := Load(LoadOptions{ConfigPath: absCfg})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	got := filepath.Clean(strings.TrimSpace(cfg.Storage.Path))
	want := filepath.Clean(absStore)
	if got != want {
		t.Fatalf("storage path: got %q want %q", got, want)
	}
	if cfg.AutosaveIntervalSeconds != 0 {
		t.Fatalf("autosave: %d", cfg.AutosaveIntervalSeconds)
	}
}

func TestLoad_InvalidTOML(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "bad.toml")
	if err := os.WriteFile(cfgPath, []byte("not toml [[["), 0o600); err != nil {
		t.Fatal(err)
	}
	absCfg, err := filepath.Abs(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Load(LoadOptions{ConfigPath: absCfg})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoad_MissingFile(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	missing := filepath.Join(tmp, "nope.toml")
	absPath, err := filepath.Abs(missing)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Load(LoadOptions{ConfigPath: absPath})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoad_BadStoragePath(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "config.toml")
	content := "autosave_interval_seconds = 1\n\n[storage]\npath = \"relative-only.json\"\n"
	if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	absCfg, err := filepath.Abs(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Load(LoadOptions{ConfigPath: absCfg})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestValidate_NegativeAutosave(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	storePath := filepath.Join(tmp, "tasks.json")
	absStore, err := filepath.Abs(storePath)
	if err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(tmp, "config.toml")
	content := "autosave_interval_seconds = -1\n\n[storage]\npath = \"" + filepath.ToSlash(absStore) + "\"\n"
	if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	absCfg, err := filepath.Abs(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Load(LoadOptions{ConfigPath: absCfg})
	if err == nil {
		t.Fatal("expected error")
	}
}
