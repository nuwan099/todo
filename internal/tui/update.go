package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
	"github.com/simple-demo-app-for-bmad/todo/internal/store"
)

// Init implements tea.Model. No startup commands needed.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model. It is a pure function over (Model, tea.Msg) → (Model, tea.Cmd).
// No I/O is performed here except via returned tea.Cmd functions (reload command).
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.adjustScroll()
		return m, nil

	case tasksLoadedMsg:
		if msg.err != nil {
			m.statusMsg = fmt.Sprintf("Reload failed: %v", msg.err)
		} else {
			m.allTasks = cloneTasks(msg.tasks)
			m.rows = applyFilter(m.allTasks, m.filter, m.now())
			// Clamp cursor in case the list shrank.
			if len(m.rows) == 0 {
				m.cursor = 0
			} else if m.cursor >= len(m.rows) {
				m.cursor = len(m.rows) - 1
			}
			m.adjustScroll()
			m.statusMsg = fmt.Sprintf("Reloaded %d task(s) from disk.", len(m.allTasks))
			// Inform the autosave runner of the freshly loaded state (marks clean).
			m.runner.ReplaceTasks(m.allTasks)
		}
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	return m, nil
}

// handleKey dispatches key messages. Quit and help take priority; navigation
// and mutations follow.
func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Quit takes priority over everything (FR30).
	if key.Matches(msg, m.keys.Quit) {
		return m, tea.Quit
	}

	// Toggle help overlay (FR30).
	if key.Matches(msg, m.keys.Help) {
		m.showHelp = !m.showHelp
		return m, nil
	}

	// Navigation (FR27).
	if key.Matches(msg, m.keys.Up) {
		if m.cursor > 0 {
			m.cursor--
			m.adjustScroll()
		}
		m.statusMsg = ""
		return m, nil
	}
	if key.Matches(msg, m.keys.Down) {
		if m.cursor < len(m.rows)-1 {
			m.cursor++
			m.adjustScroll()
		}
		m.statusMsg = ""
		return m, nil
	}
	if key.Matches(msg, m.keys.PageUp) {
		m.cursor -= m.viewHeight()
		if m.cursor < 0 {
			m.cursor = 0
		}
		m.adjustScroll()
		m.statusMsg = ""
		return m, nil
	}
	if key.Matches(msg, m.keys.PageDown) {
		m.cursor += m.viewHeight()
		if last := len(m.rows) - 1; m.cursor > last {
			m.cursor = last
		}
		if m.cursor < 0 {
			m.cursor = 0
		}
		m.adjustScroll()
		m.statusMsg = ""
		return m, nil
	}
	if key.Matches(msg, m.keys.Home) {
		m.cursor = 0
		m.adjustScroll()
		m.statusMsg = ""
		return m, nil
	}
	if key.Matches(msg, m.keys.End) {
		if last := len(m.rows) - 1; last >= 0 {
			m.cursor = last
		}
		m.adjustScroll()
		m.statusMsg = ""
		return m, nil
	}

	// Space — toggle completion state (FR28).
	if key.Matches(msg, m.keys.Toggle) {
		m = m.toggleSelectedTask()
		return m, nil
	}

	// Filter switching (FR29) — delegates to domain visibility layer via applyFilter.
	if key.Matches(msg, m.keys.FilterAll) {
		return m.applyFilterKey(FilterAll), nil
	}
	if key.Matches(msg, m.keys.FilterIncomplete) {
		return m.applyFilterKey(FilterIncomplete), nil
	}
	if key.Matches(msg, m.keys.FilterCompleted) {
		return m.applyFilterKey(FilterCompleted), nil
	}
	if key.Matches(msg, m.keys.FilterOverdue) {
		return m.applyFilterKey(FilterOverdue), nil
	}

	// Reload from disk (FR30). Returns a tea.Cmd that calls store.Load asynchronously.
	if key.Matches(msg, m.keys.Reload) {
		storePath := m.storePath
		return m, func() tea.Msg {
			tasks, err := store.Load(storePath)
			if err != nil {
				return tasksLoadedMsg{err: err}
			}
			if tasks == nil {
				tasks = []domain.Task{}
			}
			return tasksLoadedMsg{tasks: tasks}
		}
	}

	return m, nil
}

// applyFilterKey changes the active filter, recomputes visible rows, and clamps the cursor.
func (m Model) applyFilterKey(f Filter) Model {
	m.filter = f
	m.rows = applyFilter(m.allTasks, m.filter, m.now())
	if len(m.rows) == 0 {
		m.cursor = 0
	} else if m.cursor >= len(m.rows) {
		m.cursor = len(m.rows) - 1
	}
	m.adjustScroll()
	m.statusMsg = ""
	return m
}

// toggleSelectedTask completes or un-completes the task under the cursor (FR28).
// Mutations are applied to allTasks by ID, then propagated via autosave.Runner.ReplaceTasks.
// No store.Save call is made here; the autosave runner owns persistence.
func (m Model) toggleSelectedTask() Model {
	if len(m.rows) == 0 || m.cursor < 0 || m.cursor >= len(m.rows) {
		return m
	}
	selectedID := m.rows[m.cursor].ID
	for i, t := range m.allTasks {
		if t.ID != selectedID {
			continue
		}
		if t.IsCompleted {
			m.allTasks[i] = domain.Uncomplete(t)
		} else {
			m.allTasks[i] = domain.Complete(t)
		}
		break
	}
	// Inform the runner of the updated slice (marks dirty for next autosave tick).
	m.runner.ReplaceTasks(m.allTasks)
	// Recompute visible rows under the current filter.
	m.rows = applyFilter(m.allTasks, m.filter, m.now())
	// Keep cursor valid after the row may have left the filtered view.
	if len(m.rows) == 0 {
		m.cursor = 0
	} else if m.cursor >= len(m.rows) {
		m.cursor = len(m.rows) - 1
	}
	m.adjustScroll()
	return m
}
