package format

import (
	"strings"
	"testing"
	"time"

	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
)

func fixedNow() time.Time { return time.Date(2026, 4, 22, 12, 0, 0, 0, time.UTC) }

// testListWidth avoids truncating typical fixtures in unit tests (Story 3.5).
const testListWidth = 200

func optsBC(now time.Time) DefaultListOpts {
	return DefaultListOpts{Now: now, Layout: DefaultListLayoutInteractiveBC, TerminalWidth: testListWidth}
}

func optsF(now time.Time) DefaultListOpts {
	return DefaultListOpts{Now: now, Layout: DefaultListLayoutPlainF, TerminalWidth: testListWidth}
}

func TestRenderDefaultList_ZeroTasks_EmptyState_BC(t *testing.T) {
	s := RenderDefaultList(nil, optsBC(fixedNow()))
	if strings.Contains(s, "\x1b") {
		t.Fatalf("B+C empty state must not contain ANSI: %q", s)
	}
	for _, bad := range []string{"ID\tSTATUS", "SUMMARY", "--\t------"} {
		if strings.Contains(s, bad) {
			t.Fatalf("unexpected table fragment %q in empty output: %q", bad, s)
		}
	}
	if !strings.Contains(s, "No open tasks.") {
		t.Fatalf("want empty-state headline: %q", s)
	}
	if !strings.Contains(s, DefaultListEmptyAddExample) {
		t.Fatalf("want copy-pastable add example: %q", s)
	}
}

func TestRenderDefaultList_ZeroTasks_EmptyState_F(t *testing.T) {
	s := RenderDefaultList(nil, optsF(fixedNow()))
	if strings.Contains(s, "\x1b") {
		t.Fatalf("plain F output must not contain ANSI: %q", s)
	}
	trimmed := strings.TrimRight(s, "\n")
	lines := strings.Split(trimmed, "\n")
	if len(lines) != 1 {
		t.Fatalf("want exactly 1 line for zero tasks F, got %d: %q", len(lines), s)
	}
	if !strings.HasPrefix(lines[0], "No open tasks.") {
		t.Fatalf("unexpected F empty line: %q", lines[0])
	}
	if !strings.Contains(s, DefaultListEmptyAddExample) {
		t.Fatalf("want copy-pastable add example: %q", s)
	}
	if strings.Contains(s, "ID\tSTATUS\t[ ]") {
		t.Fatalf("did not want TSV header row: %q", s)
	}
}

func TestRenderDefaultList_OneRow_UsesFormatDisplayTime_BC(t *testing.T) {
	created := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	due := time.Date(2026, 4, 25, 17, 0, 0, 0, time.UTC)
	tasks := []domain.Task{
		{
			ID:          "abcd1234",
			Description: "buy milk",
			CreatedAt:   created,
			CompleteBy:  due,
			IsCompleted: false,
		},
	}
	now := time.Date(2026, 4, 22, 12, 0, 0, 0, time.UTC)
	s := RenderDefaultList(tasks, optsBC(now))
	if strings.Contains(s, "\x1b") {
		t.Fatalf("OPEN row BC output must not contain ANSI: %q", s)
	}
	wantCreated := FormatDisplayTime(created)
	wantDue := FormatDisplayTime(due)
	for _, sub := range []string{"ID", "STATUS", "[ ]", "CREATED", "DUE", "SUMMARY", "abcd1234", "OPEN", "[ ] todo done abcd1234", wantCreated, wantDue, "buy milk"} {
		if !strings.Contains(s, sub) {
			t.Fatalf("output missing %q:\n%s", sub, s)
		}
	}
}

func TestRenderDefaultList_OneRow_F_TSV(t *testing.T) {
	created := time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC)
	due := time.Date(2026, 4, 25, 17, 0, 0, 0, time.UTC)
	tasks := []domain.Task{
		{
			ID:          "abcd1234",
			Description: "buy milk",
			CreatedAt:   created,
			CompleteBy:  due,
			IsCompleted: false,
		},
	}
	now := time.Date(2026, 4, 22, 12, 0, 0, 0, time.UTC)
	s := RenderDefaultList(tasks, optsF(now))
	if strings.Contains(s, "\x1b") {
		t.Fatalf("plain F output must not contain ANSI: %q", s)
	}
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) < 2 {
		t.Fatalf("want header + row, got %q", s)
	}
	fields := strings.Split(lines[1], "\t")
	if len(fields) != 6 {
		t.Fatalf("want 6 TSV fields per row, got %d: %q", len(fields), s)
	}
	if fields[0] != "abcd1234" || fields[1] != "OPEN" || fields[2] != "[ ] todo done abcd1234" {
		t.Fatalf("unexpected TSV row: %v", fields)
	}
}

func TestRenderDefaultList_TabInDescription_Sanitized_BC(t *testing.T) {
	tasks := []domain.Task{
		{
			ID:          "x",
			Description: "a\tb",
			CreatedAt:   time.Unix(1, 0).UTC(),
			CompleteBy:  time.Unix(2, 0).UTC(),
		},
	}
	s := RenderDefaultList(tasks, optsBC(time.Unix(3, 0).UTC()))
	if strings.Contains(s, "a\tb") {
		t.Fatalf("raw tab in description leaked: %q", s)
	}
	if !strings.Contains(s, "a b") {
		t.Fatalf("expected spaces instead of tab in summary: %q", s)
	}
}

func TestRenderDefaultList_TabInDescription_Sanitized_F(t *testing.T) {
	tasks := []domain.Task{
		{
			ID:          "x",
			Description: "a\tb",
			CreatedAt:   time.Unix(1, 0).UTC(),
			CompleteBy:  time.Unix(2, 0).UTC(),
		},
	}
	s := RenderDefaultList(tasks, optsF(time.Unix(3, 0).UTC()))
	if strings.Contains(s, "a\tb") {
		t.Fatalf("raw tab in description leaked: %q", s)
	}
}

func TestRenderDefaultList_MixedOpenOverdue_BC(t *testing.T) {
	past := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	future := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	tasks := []domain.Task{
		{ID: "onTime", Description: "ok", CreatedAt: past, CompleteBy: future, IsCompleted: false},
		{ID: "late1", Description: "late", CreatedAt: past, CompleteBy: past, IsCompleted: false},
	}
	s := RenderDefaultList(tasks, optsBC(now))
	lines := strings.Split(strings.TrimSuffix(s, "\n"), "\n")
	if len(lines) < 4 {
		t.Fatalf("want header+sep+2 rows, got %d lines: %q", len(lines), s)
	}
	if strings.Contains(lines[0], "\x1b") || strings.Contains(lines[1], "\x1b") {
		t.Fatalf("header/separator must not use ANSI: %q", s)
	}
	if strings.Contains(lines[2], "\x1b") {
		t.Fatalf("OPEN row must not use ANSI: %q", lines[2])
	}
	if !strings.Contains(lines[3], "\x1b[31m") || !strings.Contains(lines[3], DefaultListStatusOverdue) {
		t.Fatalf("overdue row must be red and show OVERDUE: %q", lines[3])
	}
}

func TestRenderDefaultList_Overdue_UsesOVERDUEStatus_BC(t *testing.T) {
	pastDue := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	tasks := []domain.Task{
		{
			ID:          "late1",
			Description: "late task",
			CreatedAt:   pastDue,
			CompleteBy:  pastDue,
			IsCompleted: false,
		},
	}
	s := RenderDefaultList(tasks, optsBC(now))
	if !strings.Contains(s, DefaultListStatusOverdue) {
		t.Fatalf("want OVERDUE in output: %q", s)
	}
	if !strings.Contains(s, "\x1b[31m") || !strings.Contains(s, ANSIReset) {
		t.Fatalf("want red ANSI wrap on overdue BC row: %q", s)
	}
	if strings.Contains(s, "\tOPEN\t") {
		t.Fatalf("did not expect OPEN status for overdue row: %q", s)
	}
}

func TestMaxSummaryRunesBC_ReservesMinimumSummaryColumn(t *testing.T) {
	var w [5]int
	w[0] = 34
	// sum(col1–5) + padding = 34 + 10 = 44; R = 50 - 44 = 6 < 7 → no allocatable summary text
	if g := maxSummaryRunesBC(50, w); g != 0 {
		t.Fatalf("want 0 when remaining width < minSummaryColumnRunes, got %d", g)
	}
	// R = 7 → up to 7 runes for cell (matches column min)
	if g := maxSummaryRunesBC(51, w); g != 7 {
		t.Fatalf("want 7, got %d", g)
	}
}

func TestTruncateSummaryWithEllipsis(t *testing.T) {
	tests := []struct {
		in   string
		max  int
		want string
	}{
		{"hello", 10, "hello"},
		{"hello world this is long", 8, "hello..."},
		{"", 5, ""},
		{"abc", 2, ".."},
		{"café long text", 5, "ca..."},
	}
	for _, tt := range tests {
		got := truncateSummaryWithEllipsis(tt.in, tt.max)
		if got != tt.want {
			t.Fatalf("truncateSummaryWithEllipsis(%q, %d) = %q; want %q", tt.in, tt.max, got, tt.want)
		}
	}
}

func TestRenderDefaultList_NarrowWidth_TruncatesSummary_BC(t *testing.T) {
	// Short fixed columns (zero times → empty CREATED/DUE) so SUMMARY is squeezed at width 72.
	tasks := []domain.Task{
		{
			ID:          "x",
			Description: "this summary is far too long for a narrow terminal",
			CreatedAt:   time.Time{},
			CompleteBy:  time.Time{},
			IsCompleted: false,
		},
	}
	now := time.Date(2026, 4, 22, 12, 0, 0, 0, time.UTC)
	s := RenderDefaultList(tasks, DefaultListOpts{Now: now, Layout: DefaultListLayoutInteractiveBC, TerminalWidth: 72})
	if strings.Contains(s, "\x1b") {
		t.Fatalf("OPEN row BC must not contain ANSI: %q", s)
	}
	if !strings.Contains(s, "x") || !strings.Contains(s, "OPEN") {
		t.Fatalf("missing fixed columns: %q", s)
	}
	if !strings.Contains(s, "...") {
		t.Fatalf("expected ellipsis in narrow output: %q", s)
	}
	if strings.Contains(s, "this summary is far too long for a narrow terminal") {
		t.Fatalf("expected long description truncated: %q", s)
	}
}

func TestRenderDefaultList_NarrowWidth_TruncatesSummary_F(t *testing.T) {
	tasks := []domain.Task{
		{
			ID:          "x",
			Description: "this summary is far too long for a narrow terminal",
			CreatedAt:   time.Time{},
			CompleteBy:  time.Time{},
			IsCompleted: false,
		},
	}
	now := time.Date(2026, 4, 22, 12, 0, 0, 0, time.UTC)
	s := RenderDefaultList(tasks, DefaultListOpts{Now: now, Layout: DefaultListLayoutPlainF, TerminalWidth: 72})
	fields := strings.Split(strings.Split(strings.TrimRight(s, "\n"), "\n")[1], "\t")
	if len(fields) != 6 {
		t.Fatalf("want 6 TSV fields: %q", s)
	}
	if !strings.HasSuffix(fields[5], "...") {
		t.Fatalf("last field should end with ellipsis: %q", fields[5])
	}
}

func TestRenderDefaultList_Overdue_UsesOVERDUEStatus_F(t *testing.T) {
	pastDue := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	tasks := []domain.Task{
		{
			ID:          "late1",
			Description: "late task",
			CreatedAt:   pastDue,
			CompleteBy:  pastDue,
			IsCompleted: false,
		},
	}
	s := RenderDefaultList(tasks, optsF(now))
	if !strings.Contains(s, DefaultListStatusOverdue) {
		t.Fatalf("want OVERDUE in output: %q", s)
	}
	if strings.Contains(s, "\x1b") {
		t.Fatalf("plain F must not contain ANSI: %q", s)
	}
}
