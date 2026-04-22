package tui

import (
	"errors"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/simple-demo-app-for-bmad/todo/internal/autosave"
	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
)

// ── Helpers ──────────────────────────────────────────────────────────────────

// fixedNow is a stable instant used in all tests to make overdue checks deterministic.
var fixedNow = time.Date(2026, 4, 22, 12, 0, 0, 0, time.UTC)

func fixedClock() time.Time { return fixedNow }

// nopRunner returns an autosave.Runner that accepts ReplaceTasks calls without
// starting any goroutine. Tests must not call runner.Run; they only need ReplaceTasks.
func nopRunner(tasks []domain.Task) *autosave.Runner {
	return autosave.NewRunner("/dev/null", 0, tasks)
}

// makeModel returns a test model with a fixed clock and the given tasks.
func makeModel(tasks []domain.Task) Model {
	m := NewModel(tasks, nopRunner(tasks), "/dev/null")
	return m.withClock(fixedClock)
}

// sendKey sends a synthetic key message to the model and returns the updated model.
func sendKey(m Model, k string) Model {
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
	if k == " " {
		msg = tea.KeyMsg{Type: tea.KeySpace}
	}
	next, _ := m.Update(msg)
	return next.(Model)
}

// sendSpecialKey handles non-rune keys like Up, Down, PgUp, etc.
func sendSpecialKey(m Model, t tea.KeyType) Model {
	msg := tea.KeyMsg{Type: t}
	next, _ := m.Update(msg)
	return next.(Model)
}

// testTasks returns a small mixed task set: 2 incomplete (one overdue), 1 completed.
func testTasks() []domain.Task {
	past := fixedNow.Add(-time.Hour)   // overdue
	future := fixedNow.Add(time.Hour)  // not yet due
	now := fixedNow.Add(-time.Second * 5)

	return []domain.Task{
		{ID: "aaa11111", Description: "Overdue task", CreatedAt: now, CompleteBy: past, IsCompleted: false},
		{ID: "bbb22222", Description: "Open task", CreatedAt: now, CompleteBy: future, IsCompleted: false},
		{ID: "ccc33333", Description: "Done task", CreatedAt: now, CompleteBy: future, IsCompleted: true},
	}
}

// ── Init ─────────────────────────────────────────────────────────────────────

func TestInit_ReturnsNil(t *testing.T) {
	m := makeModel(testTasks())
	cmd := m.Init()
	if cmd != nil {
		t.Error("Init: expected nil cmd")
	}
}

// ── WindowSize ────────────────────────────────────────────────────────────────

func TestUpdate_WindowSize(t *testing.T) {
	m := makeModel(testTasks())
	next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	nm := next.(Model)
	if nm.width != 120 || nm.height != 40 {
		t.Errorf("WindowSizeMsg: want width=120 height=40, got width=%d height=%d", nm.width, nm.height)
	}
}

// ── Cursor navigation (FR27) ──────────────────────────────────────────────────

func TestCursorDown(t *testing.T) {
	m := makeModel(testTasks())
	// Filter=All → 3 rows
	if m.cursor != 0 {
		t.Fatalf("initial cursor should be 0, got %d", m.cursor)
	}
	m2 := sendSpecialKey(m, tea.KeyDown)
	if m2.cursor != 1 {
		t.Errorf("Down: expected cursor=1, got %d", m2.cursor)
	}
}

func TestCursorUp_Clamp(t *testing.T) {
	m := makeModel(testTasks())
	// Already at top — Up should stay at 0.
	m2 := sendSpecialKey(m, tea.KeyUp)
	if m2.cursor != 0 {
		t.Errorf("Up at top: expected cursor=0, got %d", m2.cursor)
	}
}

func TestCursorDown_Clamp(t *testing.T) {
	m := makeModel(testTasks())
	// 3 rows, move past the end.
	m = sendSpecialKey(m, tea.KeyDown)
	m = sendSpecialKey(m, tea.KeyDown)
	m2 := sendSpecialKey(m, tea.KeyDown)
	if m2.cursor != 2 {
		t.Errorf("Down at bottom: expected cursor=2, got %d", m2.cursor)
	}
}

func TestHomeEnd(t *testing.T) {
	m := makeModel(testTasks())
	m = sendSpecialKey(m, tea.KeyDown)
	m = sendSpecialKey(m, tea.KeyDown)

	m2 := sendSpecialKey(m, tea.KeyHome)
	if m2.cursor != 0 {
		t.Errorf("Home: expected cursor=0, got %d", m2.cursor)
	}
	m3 := sendSpecialKey(m2, tea.KeyEnd)
	if m3.cursor != 2 {
		t.Errorf("End: expected cursor=2 (last), got %d", m3.cursor)
	}
}

// ── Filter switching (FR29) ────────────────────────────────────────────────────

func TestFilter_Incomplete(t *testing.T) {
	m := makeModel(testTasks())
	m2 := sendKey(m, "i")
	if m2.filter != FilterIncomplete {
		t.Errorf("i key: expected FilterIncomplete, got %v", m2.filter)
	}
	// testTasks has 2 incomplete tasks
	if len(m2.rows) != 2 {
		t.Errorf("FilterIncomplete: expected 2 rows, got %d", len(m2.rows))
	}
}

func TestFilter_Completed(t *testing.T) {
	m := makeModel(testTasks())
	m2 := sendKey(m, "c")
	if m2.filter != FilterCompleted {
		t.Errorf("c key: expected FilterCompleted, got %v", m2.filter)
	}
	if len(m2.rows) != 1 {
		t.Errorf("FilterCompleted: expected 1 row, got %d", len(m2.rows))
	}
}

func TestFilter_Overdue(t *testing.T) {
	m := makeModel(testTasks())
	m2 := sendKey(m, "o")
	if m2.filter != FilterOverdue {
		t.Errorf("o key: expected FilterOverdue, got %v", m2.filter)
	}
	if len(m2.rows) != 1 {
		t.Errorf("FilterOverdue: expected 1 overdue row, got %d", len(m2.rows))
	}
}

func TestFilter_All(t *testing.T) {
	m := makeModel(testTasks())
	// Switch to incomplete first, then back to all.
	m = sendKey(m, "i")
	m2 := sendKey(m, "a")
	if m2.filter != FilterAll {
		t.Errorf("a key: expected FilterAll, got %v", m2.filter)
	}
	if len(m2.rows) != 3 {
		t.Errorf("FilterAll: expected 3 rows, got %d", len(m2.rows))
	}
}

func TestFilter_CursorClampedWhenListShrinks(t *testing.T) {
	m := makeModel(testTasks())
	// Move cursor to row 2 (Done task in FilterAll).
	m = sendSpecialKey(m, tea.KeyDown)
	m = sendSpecialKey(m, tea.KeyDown)
	if m.cursor != 2 {
		t.Fatalf("precondition: cursor=2, got %d", m.cursor)
	}
	// Switch to FilterIncomplete (only 2 rows) — cursor must be clamped to 1.
	m2 := sendKey(m, "i")
	if m2.cursor > len(m2.rows)-1 {
		t.Errorf("cursor not clamped after filter switch: cursor=%d rows=%d", m2.cursor, len(m2.rows))
	}
}

// ── Space-to-toggle (FR28) ────────────────────────────────────────────────────

func TestToggle_IncompleteToComplete(t *testing.T) {
	tasks := testTasks()
	m := makeModel(tasks)
	// Cursor=0 → "aaa11111" (overdue, incomplete).
	m2 := sendKey(m, " ")
	// The task should now be completed in allTasks.
	var found bool
	for _, task := range m2.allTasks {
		if task.ID == "aaa11111" {
			found = true
			if !task.IsCompleted {
				t.Errorf("Toggle incomplete→done: IsCompleted should be true")
			}
		}
	}
	if !found {
		t.Error("Toggle: task aaa11111 not found in allTasks after toggle")
	}
}

func TestToggle_CompleteToIncomplete(t *testing.T) {
	tasks := testTasks()
	m := makeModel(tasks)
	// Switch to FilterCompleted so the done task is at cursor 0.
	m = sendKey(m, "c")
	if len(m.rows) == 0 {
		t.Fatal("FilterCompleted: expected at least one row")
	}
	// cursor=0 → "ccc33333" (done).
	m2 := sendKey(m, " ")
	var found bool
	for _, tsk := range m2.allTasks {
		if tsk.ID == "ccc33333" {
			found = true
			if tsk.IsCompleted {
				t.Errorf("Toggle done→incomplete: IsCompleted should be false")
			}
		}
	}
	if !found {
		t.Error("Toggle: task ccc33333 not found in allTasks after toggle")
	}
}

func TestToggle_EmptyList_NoOp(t *testing.T) {
	m := makeModel(nil)
	m2 := sendKey(m, " ")
	// Should not panic; model is unchanged.
	if len(m2.allTasks) != 0 {
		t.Error("Toggle on empty list: allTasks should remain empty")
	}
}

// ── Help overlay (FR30) ────────────────────────────────────────────────────────

func TestHelp_Toggle(t *testing.T) {
	m := makeModel(testTasks())
	if m.showHelp {
		t.Fatal("showHelp should start false")
	}
	m2 := sendKey(m, "?")
	if !m2.showHelp {
		t.Error("? key: showHelp should be true")
	}
	m3 := sendKey(m2, "?")
	if m3.showHelp {
		t.Error("? key again: showHelp should be false")
	}
}

// ── Quit (FR30) ───────────────────────────────────────────────────────────────

func TestQuit_q(t *testing.T) {
	m := makeModel(testTasks())
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	if cmd == nil {
		t.Fatal("q key: expected tea.Quit cmd, got nil")
	}
	msg := cmd()
	if _, ok := msg.(tea.QuitMsg); !ok {
		t.Errorf("q key: expected tea.QuitMsg, got %T", msg)
	}
}

func TestQuit_Esc(t *testing.T) {
	m := makeModel(testTasks())
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if cmd == nil {
		t.Fatal("Esc key: expected tea.Quit cmd, got nil")
	}
	msg := cmd()
	if _, ok := msg.(tea.QuitMsg); !ok {
		t.Errorf("Esc key: expected tea.QuitMsg, got %T", msg)
	}
}

func TestQuit_CtrlC(t *testing.T) {
	m := makeModel(testTasks())
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatal("Ctrl+C: expected tea.Quit cmd, got nil")
	}
	msg := cmd()
	if _, ok := msg.(tea.QuitMsg); !ok {
		t.Errorf("Ctrl+C: expected tea.QuitMsg, got %T", msg)
	}
}

// ── Reload (FR30) ──────────────────────────────────────────────────────────────

func TestReload_ErrorSetsStatusMsg(t *testing.T) {
	m := makeModel(testTasks())
	// Simulate a failed reload by injecting a tasksLoadedMsg with an error.
	errMsg := errors.New("disk full")
	next, _ := m.Update(tasksLoadedMsg{err: errMsg})
	nm := next.(Model)
	if nm.statusMsg == "" {
		t.Error("reload error: statusMsg should be set")
	}
}

func TestReload_SuccessUpdatesAllTasks(t *testing.T) {
	m := makeModel(testTasks())
	newTasks := []domain.Task{
		{ID: "zzz99999", Description: "Fresh task", CreatedAt: fixedNow, IsCompleted: false},
	}
	next, _ := m.Update(tasksLoadedMsg{tasks: newTasks})
	nm := next.(Model)
	if len(nm.allTasks) != 1 {
		t.Errorf("reload success: expected 1 task, got %d", len(nm.allTasks))
	}
	if nm.allTasks[0].ID != "zzz99999" {
		t.Errorf("reload success: unexpected task ID %q", nm.allTasks[0].ID)
	}
	if nm.statusMsg == "" {
		t.Error("reload success: statusMsg should indicate count")
	}
}

// ── Filter label ──────────────────────────────────────────────────────────────

func TestFilterLabel(t *testing.T) {
	cases := []struct {
		f    Filter
		want string
	}{
		{FilterAll, "All"},
		{FilterIncomplete, "Incomplete"},
		{FilterCompleted, "Completed"},
		{FilterOverdue, "Overdue"},
	}
	for _, c := range cases {
		if got := c.f.Label(); got != c.want {
			t.Errorf("Filter(%d).Label() = %q, want %q", c.f, got, c.want)
		}
	}
}
