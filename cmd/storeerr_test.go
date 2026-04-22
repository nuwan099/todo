package cmd

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"testing"

	"github.com/simple-demo-app-for-bmad/todo/internal/store"
)

func TestFormatStoreLoadError_Branches(t *testing.T) {
	t.Parallel()
	const op = "watch"
	const path = `C:\data\tasks.json`

	// %q quotes (and escapes) the path. Tests must check for the same encoded form
	// the helper produces, not the raw literal path.
	quotedPath := fmt.Sprintf("%q", path)

	cases := []struct {
		name       string
		err        error
		wantSubs   []string
		wantQuoted bool
	}{
		{
			name:       "lock_contention",
			err:        store.ErrStoreLocked,
			wantSubs:   []string{op + ":", "another instance", "lock", "close the other process or retry"},
			wantQuoted: true,
		},
		{
			name:       "empty_path",
			err:        store.ErrEmptyStorePath,
			wantSubs:   []string{op + ":", "task store path is empty", "[storage] path"},
			wantQuoted: false,
		},
		{
			name:       "invalid_path",
			err:        store.ErrInvalidStorePath,
			wantSubs:   []string{op + ":", "invalid task store path", "must include a directory"},
			wantQuoted: true,
		},
		{
			name:       "schema_version",
			err:        store.SchemaVersionError{Got: "99"},
			wantSubs:   []string{op + ":", "task store schema is unsupported", `"99"`, `"` + store.CurrentSchemaVersion + `"`, "back up the file"},
			wantQuoted: true,
		},
		{
			name:       "permission",
			err:        fmt.Errorf("read tasks.json: %w", fs.ErrPermission),
			wantSubs:   []string{op + ":", "cannot read task store", "check file permissions"},
			wantQuoted: true,
		},
		{
			// Default branch follows the Task 1 literal template:
			// `<op>: <err> (path=<path>); inspect or restore the task store before retrying.`
			// — no read/write verb, the wrapped err already conveys the action.
			name:       "default_io",
			err:        errors.New("disk on fire"),
			wantSubs:   []string{op + ":", "disk on fire", "(path=", "inspect or restore the task store before retrying."},
			wantQuoted: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var buf bytes.Buffer
			formatStoreLoadError(&buf, op, path, tc.err)
			out := buf.String()
			if !strings.HasSuffix(out, "\n") {
				t.Fatalf("want trailing newline, got %q", out)
			}
			for _, sub := range tc.wantSubs {
				if !strings.Contains(out, sub) {
					t.Fatalf("missing %q in output: %q", sub, out)
				}
			}
			if tc.wantQuoted && !strings.Contains(out, quotedPath) {
				t.Fatalf("expected %%q-quoted path %s in output: %q", quotedPath, out)
			}
		})
	}
}

func TestFormatStoreSaveError_UsesWriteVerb(t *testing.T) {
	t.Parallel()
	const op = "autosave"
	const path = `C:\data\tasks.json`

	// Use the permission branch — that is the only branch that still differentiates
	// read vs write verbs after the Task 1 default-template alignment.
	var buf bytes.Buffer
	formatStoreSaveError(&buf, op, path, fmt.Errorf("write tasks.json: %w", fs.ErrPermission))
	out := buf.String()
	if !strings.Contains(out, "cannot write task store") {
		t.Fatalf("save helper must use 'write' verb on permission errors, got %q", out)
	}
	if strings.Contains(out, "cannot read task store") {
		t.Fatalf("save helper must NOT say 'read', got %q", out)
	}
	if !strings.HasPrefix(out, op+":") {
		t.Fatalf("missing op prefix: %q", out)
	}
}

func TestFormatStoreErrors_NilErr_NoOutput(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	formatStoreLoadError(&buf, "watch", `C:\a\tasks.json`, nil)
	if buf.Len() != 0 {
		t.Fatalf("nil load err must produce no output, got %q", buf.String())
	}
	buf.Reset()
	formatStoreSaveError(&buf, "watch", `C:\a\tasks.json`, nil)
	if buf.Len() != 0 {
		t.Fatalf("nil save err must produce no output, got %q", buf.String())
	}
}

func TestFormatStoreSaveError_LockContention_SameWordingAcrossOps(t *testing.T) {
	t.Parallel()
	var bufA, bufB bytes.Buffer
	formatStoreSaveError(&bufA, "watch", `C:\a\tasks.json`, store.ErrStoreLocked)
	formatStoreSaveError(&bufB, "config", `C:\a\tasks.json`, store.ErrStoreLocked)
	a := strings.TrimPrefix(bufA.String(), "watch")
	b := strings.TrimPrefix(bufB.String(), "config")
	if a != b {
		t.Fatalf("lock wording must be identical across ops:\n  watch:  %q\n  config: %q", a, b)
	}
}
