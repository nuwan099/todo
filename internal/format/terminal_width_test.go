package format

import (
	"bytes"
	"os"
	"testing"
)

func TestColumnsFromEnv_InvalidIgnored(t *testing.T) {
	t.Setenv("COLUMNS", "not-a-number")
	if n := columnsFromEnv(); n != 0 {
		t.Fatalf("got %d, want 0", n)
	}
}

func TestColumnsFromEnv_Positive(t *testing.T) {
	t.Setenv("COLUMNS", " 132 ")
	if n := columnsFromEnv(); n != 132 {
		t.Fatalf("got %d, want 132", n)
	}
}

func TestResolveListWidthFrom_EnvOverrides(t *testing.T) {
	t.Setenv("COLUMNS", "99")
	if w := ResolveListWidthFrom(os.Stdout); w != 99 {
		t.Fatalf("got %d, want 99", w)
	}
}

func TestResolveListWidthFrom_NonFile_Default(t *testing.T) {
	t.Setenv("COLUMNS", "")
	if w := ResolveListWidthFrom(&bytes.Buffer{}); w != defaultTerminalCols {
		t.Fatalf("got %d, want %d", w, defaultTerminalCols)
	}
}
