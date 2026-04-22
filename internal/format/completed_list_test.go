package format

import (
	"strings"
	"testing"
	"time"

	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
)

func TestRenderCompletedList_ZeroTasks_EmptyState_BC(t *testing.T) {
	s := RenderCompletedList(nil, optsBC(fixedNow()))
	if strings.Contains(s, "\x1b") {
		t.Fatalf("completed empty BC must not contain ANSI: %q", s)
	}
	for _, bad := range []string{"ID\tSTATUS", "SUMMARY", "--\t------"} {
		if strings.Contains(s, bad) {
			t.Fatalf("unexpected table fragment %q in empty output: %q", bad, s)
		}
	}
	if strings.Contains(s, "No open tasks.") {
		t.Fatalf("must not reuse default list empty copy: %q", s)
	}
	if !strings.Contains(s, "No completed tasks yet.") {
		t.Fatalf("want completed empty headline: %q", s)
	}
	if !strings.Contains(s, "todo list") || !strings.Contains(s, "todo done") {
		t.Fatalf("want list/done hints: %q", s)
	}
}

func TestRenderCompletedList_ZeroTasks_EmptyState_F(t *testing.T) {
	s := RenderCompletedList(nil, optsF(fixedNow()))
	trimmed := strings.TrimRight(s, "\n")
	lines := strings.Split(trimmed, "\n")
	if len(lines) != 1 {
		t.Fatalf("want exactly 1 line for zero completed F, got %d: %q", len(lines), s)
	}
	if strings.Contains(s, "No open tasks.") {
		t.Fatalf("must not reuse default list empty copy: %q", s)
	}
	if !strings.Contains(s, "No completed tasks yet.") {
		t.Fatalf("want completed empty headline: %q", s)
	}
}

func TestRenderCompletedList_OneRow_BC(t *testing.T) {
	now := fixedNow()
	tasks := []domain.Task{
		{
			ID:          "c1",
			Description: "done thing",
			CreatedAt:   now,
			CompleteBy:  now,
			IsCompleted: true,
		},
	}
	s := RenderCompletedList(tasks, optsBC(now))
	if !strings.Contains(s, "\x1b[32m") || !strings.Contains(s, ANSIReset) {
		t.Fatalf("want green ANSI wrap on done BC row: %q", s)
	}
	if !strings.Contains(s, "c1") || !strings.Contains(s, "done thing") {
		t.Fatalf("want row content: %q", s)
	}
	if !strings.Contains(s, DefaultCompletedListStatusDone) || !strings.Contains(s, "[x]") {
		t.Fatalf("want DONE and [x]: %q", s)
	}
	if strings.Contains(s, "OVERDUE") || strings.Contains(s, DefaultListStatusOpen) {
		t.Fatalf("unexpected incomplete status in completed view: %q", s)
	}
}

func TestRenderCompletedList_NarrowWidth_TruncatesSummary_BC(t *testing.T) {
	now := time.Date(2026, 4, 22, 12, 0, 0, 0, time.UTC)
	long := strings.Repeat("x", 120)
	tasks := []domain.Task{
		{
			ID:          "wide1",
			Description: long,
			CreatedAt:   now,
			CompleteBy:  now,
			IsCompleted: true,
		},
	}
	// IST timestamps widen CREATED/DUE vs UTC "Z"; use a wider terminal so SUMMARY still truncates with ellipsis.
	s := RenderCompletedList(tasks, DefaultListOpts{Now: now, Layout: DefaultListLayoutInteractiveBC, TerminalWidth: 100})
	if !strings.Contains(s, "\x1b[32m") {
		t.Fatalf("want green ANSI on BC completed row: %q", s)
	}
	if !strings.Contains(s, "wide1") || !strings.Contains(s, summaryEllipsis) {
		t.Fatalf("want id preserved and ellipsis for long summary: %q", s)
	}
}

func TestRenderCompletedList_NarrowWidth_TruncatesSummary_PlainF(t *testing.T) {
	now := time.Date(2026, 4, 22, 12, 0, 0, 0, time.UTC)
	long := strings.Repeat("x", 120)
	tasks := []domain.Task{
		{
			ID:          "wide1",
			Description: long,
			CreatedAt:   now,
			CompleteBy:  now,
			IsCompleted: true,
		},
	}
	s := RenderCompletedList(tasks, DefaultListOpts{Now: now, Layout: DefaultListLayoutPlainF, TerminalWidth: 100})
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) < 2 {
		t.Fatalf("want header + row: %q", s)
	}
	fields := strings.Split(lines[1], "\t")
	if len(fields) != 6 {
		t.Fatalf("want 6 TSV fields: %q", s)
	}
	if !strings.Contains(s, "wide1") {
		t.Fatalf("want id preserved: %q", s)
	}
	if !strings.HasSuffix(fields[5], summaryEllipsis) {
		t.Fatalf("last field should end with ellipsis: got %q", fields[5])
	}
	if strings.Contains(s, long) {
		t.Fatalf("expected long description truncated: %q", s)
	}
}
