package format

import (
	"strings"
	"testing"
	"time"

	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
)

func TestRenderUnifiedList_Empty_BC_NoANSI(t *testing.T) {
	s := RenderUnifiedList(nil, optsBC(fixedNow()))
	if strings.Contains(s, "\x1b") {
		t.Fatalf("empty unified must not contain ANSI: %q", s)
	}
	if !strings.Contains(s, "No tasks yet.") {
		t.Fatalf("want unified empty: %q", s)
	}
}

func TestRenderUnifiedList_MixedDoneOpenOverdue_BC_Colors(t *testing.T) {
	past := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	future := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	tasks := []domain.Task{
		{ID: "done1", Description: "d", CreatedAt: past, CompleteBy: past, IsCompleted: true},
		{ID: "open1", Description: "o", CreatedAt: past, CompleteBy: future, IsCompleted: false},
		{ID: "late1", Description: "l", CreatedAt: past, CompleteBy: past, IsCompleted: false},
	}
	s := RenderUnifiedList(tasks, optsBC(now))
	lines := strings.Split(strings.TrimSuffix(s, "\n"), "\n")
	if len(lines) < 5 {
		t.Fatalf("want header+sep+3 rows: %q", s)
	}
	if !strings.Contains(lines[2], "\x1b[32m") || !strings.Contains(lines[2], "DONE") {
		t.Fatalf("want green done row: %q", lines[2])
	}
	if strings.Contains(lines[3], "\x1b") {
		t.Fatalf("OPEN row should not use ANSI: %q", lines[3])
	}
	if !strings.Contains(lines[4], "\x1b[31m") || !strings.Contains(lines[4], "OVERDUE") {
		t.Fatalf("want red overdue row: %q", lines[4])
	}
}

func TestRenderUnifiedList_PlainF_NoANSI(t *testing.T) {
	now := fixedNow()
	tasks := []domain.Task{
		{ID: "done1", Description: "d", CreatedAt: now, CompleteBy: now, IsCompleted: true},
	}
	s := RenderUnifiedList(tasks, optsF(now))
	if strings.Contains(s, "\x1b") {
		t.Fatalf("plain F must not contain ANSI: %q", s)
	}
}
