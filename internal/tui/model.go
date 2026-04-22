// Package tui implements the interactive full-screen TUI for `todo tui` (Epic 6, FR26–FR31).
//
// Architecture constraints (from architecture.md §Architecture Delta — Epic 6):
//   - All mutations go through internal/domain functions and autosave.Runner.ReplaceTasks.
//   - store.Save is never called directly from this package.
//   - Times are displayed via internal/format/time.go (FormatDisplayTime).
//   - STATUS labels (OPEN/OVERDUE/DONE) render as text on every visible row; lipgloss
//     color is additive decoration only (NFR-A2).
package tui

import (
	"time"

	"github.com/simple-demo-app-for-bmad/todo/internal/autosave"
	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
)

// Filter controls which tasks are visible in the TUI list (FR29).
type Filter int

const (
	FilterAll        Filter = iota // a — show all tasks (default)
	FilterIncomplete               // i — incomplete only (semantics of list -i)
	FilterCompleted                // c — completed only (semantics of list -c)
	FilterOverdue                  // o — overdue incomplete only (semantics of list -o)
)

// Label returns a short human-readable label for the active filter (shown in header).
func (f Filter) Label() string {
	switch f {
	case FilterIncomplete:
		return "Incomplete"
	case FilterCompleted:
		return "Completed"
	case FilterOverdue:
		return "Overdue"
	default:
		return "All"
	}
}

// Model is the bubbletea application model for the interactive TUI.
// It is a value type; Update returns a new copy on every message.
type Model struct {
	// allTasks is the authoritative in-memory task list (from store + any mutations).
	allTasks []domain.Task
	// rows is the filtered, sorted slice currently visible in the table.
	rows []domain.Task

	cursor       int
	scrollOffset int
	filter       Filter
	showHelp     bool
	statusMsg    string // transient one-line status (reload result, errors, etc.)

	width  int
	height int

	runner    *autosave.Runner
	storePath string // used by the reload tea.Cmd (FR30)

	keys keyMap
	now  func() time.Time // injectable clock; defaults to time.Now
}

// tasksLoadedMsg carries the result of an async store.Load (r key reload, FR30).
type tasksLoadedMsg struct {
	tasks []domain.Task
	err   error
}

// NewModel constructs the initial Model from a task list loaded by the caller.
//
// runner must be non-nil and already started (cmd/tui.go starts it before calling
// NewModel). storePath is used for the reload command (r key).
func NewModel(tasks []domain.Task, runner *autosave.Runner, storePath string) Model {
	m := Model{
		runner:    runner,
		storePath: storePath,
		keys:      defaultKeys(),
		now:       time.Now,
	}
	m.allTasks = cloneTasks(tasks)
	m.rows = applyFilter(m.allTasks, m.filter, m.now())
	return m
}

// withClock replaces the clock function. Used in unit tests to inject a fixed time.
func (m Model) withClock(fn func() time.Time) Model {
	m.now = fn
	return m
}

// applyFilter delegates to the domain visibility layer (no filtering logic here, FR29).
func applyFilter(tasks []domain.Task, f Filter, now time.Time) []domain.Task {
	switch f {
	case FilterIncomplete:
		return domain.IncompleteTasks(tasks)
	case FilterCompleted:
		return domain.CompletedTasks(tasks)
	case FilterOverdue:
		return domain.OverdueIncompleteTasks(tasks, now)
	default:
		return domain.AllTasksSorted(tasks)
	}
}

// viewHeight returns how many task rows fit in the current terminal height.
// Reserves 3 lines: header bar + column headers + status bar.
func (m Model) viewHeight() int {
	h := m.height - 3
	if h < 1 {
		return 1
	}
	return h
}

// adjustScroll updates scrollOffset so the cursor is always within the visible window.
func (m *Model) adjustScroll() {
	vh := m.viewHeight()
	if m.cursor < m.scrollOffset {
		m.scrollOffset = m.cursor
	} else if m.cursor >= m.scrollOffset+vh {
		m.scrollOffset = m.cursor - vh + 1
	}
	if m.scrollOffset < 0 {
		m.scrollOffset = 0
	}
}

// cloneTasks returns a shallow copy of the slice (same contract as autosave.Runner internals).
func cloneTasks(src []domain.Task) []domain.Task {
	if src == nil {
		return nil
	}
	dst := make([]domain.Task, len(src))
	copy(dst, src)
	return dst
}
