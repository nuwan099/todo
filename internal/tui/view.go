package tui

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
	"github.com/simple-demo-app-for-bmad/todo/internal/format"
)

// STATUS column labels (NFR-A2: text is always present; lipgloss color is additive).
const (
	statusOpen    = "OPEN"
	statusOverdue = "OVERDUE"
	statusDone    = "DONE"
)

// Fixed column widths (runes). STATUS, ID, CREATED, and DUE are pinned so the
// DESCRIPTION column absorbs all remaining terminal width.
const (
	colStatusWidth  = 7  // "OVERDUE" is the widest status
	colIDWidth      = 8  // typical task ID length
	colCreatedWidth = 25 // "2026-04-19T17:00:00+05:30" = 25 chars
	colDueWidth     = 25 // same; "—" for no deadline
	colSep          = "  "
)

// minDescWidth is the minimum rune width for the DESCRIPTION column to be shown.
const minDescWidth = 5

// Lipgloss styles. lipgloss reads NO_COLOR and COLORTERM automatically via termenv,
// so setting NO_COLOR=1 disables color while STATUS text labels remain readable (NFR-A2).
var (
	styleOverdue  = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))          // ANSI red
	styleDone     = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))          // ANSI green
	styleSelected = lipgloss.NewStyle().Background(lipgloss.Color("237")).Bold(true) // dark bg + bold
	styleHeader   = lipgloss.NewStyle().Bold(true)
	styleColHdr   = lipgloss.NewStyle().Faint(true)
	styleHint     = lipgloss.NewStyle().Faint(true)
	styleStatus   = lipgloss.NewStyle().Foreground(lipgloss.Color("3")) // amber for transient status
)

// View implements tea.Model. It is a pure function of model state.
func (m Model) View() string {
	if m.showHelp {
		return m.renderHelp()
	}

	now := m.now()
	descW := m.descColumnWidth()

	var b strings.Builder

	// ── Header bar ────────────────────────────────────────────────────────────
	header := fmt.Sprintf(
		"todo tui  │  Filter: %-10s  │  %d row(s)",
		m.filter.Label(), len(m.rows),
	)
	b.WriteString(styleHeader.Render(header))
	b.WriteString("\n")

	// ── Column headers ────────────────────────────────────────────────────────
	b.WriteString(styleColHdr.Render(renderHeaderRow(descW)))
	b.WriteString("\n")

	// ── Task rows ─────────────────────────────────────────────────────────────
	vh := m.viewHeight()
	end := m.scrollOffset + vh
	if end > len(m.rows) {
		end = len(m.rows)
	}

	for i := m.scrollOffset; i < end; i++ {
		t := m.rows[i]
		line := renderTaskRow(t, now, descW)
		if i == m.cursor {
			// Selected row: invert/highlight. lipgloss Render strips trailing spaces from
			// some renderers, so pad to terminal width first for a full-width highlight.
			padded := line + strings.Repeat(" ", max(0, m.width-utf8.RuneCountInString(line)))
			line = styleSelected.Render(padded)
		} else {
			line = colorTaskRow(t, now, line)
		}
		b.WriteString(line)
		b.WriteString("\n")
	}

	// Blank lines to stabilize the status bar position.
	rendered := end - m.scrollOffset
	for i := rendered; i < vh; i++ {
		b.WriteString("\n")
	}

	// ── Status bar / hint line ────────────────────────────────────────────────
	if m.statusMsg != "" {
		b.WriteString(styleStatus.Render(m.statusMsg))
	} else {
		b.WriteString(styleHint.Render("↑/↓ nav  Space toggle  i/c/o/a filter  r reload  ? help  q quit"))
	}

	return b.String()
}

// renderHelp renders the full-screen help overlay (FR30, Story 6.5).
func (m Model) renderHelp() string {
	var b strings.Builder
	b.WriteString(styleHeader.Render("todo tui — key bindings"))
	b.WriteString("\n\n")

	bindings := []struct{ key, desc string }{
		{"↑ / ↓", "move cursor up / down"},
		{"PgUp / PgDn", "page up / page down"},
		{"Home / End", "jump to first / last row"},
		{"Space", "toggle task done ↔ incomplete (FR28)"},
		{"a", "show all tasks (default)"},
		{"i", "show incomplete only"},
		{"c", "show completed only"},
		{"o", "show overdue incomplete only"},
		{"r", "reload task list from disk"},
		{"?", "toggle this help overlay"},
		{"q / Esc / Ctrl+C", "quit (flushes autosave, releases lock)"},
	}
	for _, row := range bindings {
		b.WriteString(fmt.Sprintf("  %-22s  %s\n", row.key, row.desc))
	}
	b.WriteString("\n")
	b.WriteString(styleHint.Render("Press ? to return to the task list."))
	return b.String()
}

// descColumnWidth returns the rune budget for the DESCRIPTION column given the
// current terminal width. Returns 0 if the terminal is too narrow.
func (m Model) descColumnWidth() int {
	w := m.width
	if w <= 0 {
		w = 80
	}
	sepTotal := 4 * len(colSep) // four separators between 5 columns
	fixed := colStatusWidth + colIDWidth + colCreatedWidth + colDueWidth + sepTotal
	rem := w - fixed
	if rem < minDescWidth {
		return 0
	}
	return rem
}

// renderHeaderRow returns the fixed-width column header line.
func renderHeaderRow(descW int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%-*s%s%-*s%s", colStatusWidth, "STATUS", colSep, colIDWidth, "ID", colSep)
	if descW > 0 {
		fmt.Fprintf(&b, "%-*s%s", descW, "DESCRIPTION", colSep)
	}
	fmt.Fprintf(&b, "%-*s%s%-*s", colCreatedWidth, "CREATED (IST)", colSep, colDueWidth, "DUE (IST)")
	return b.String()
}

// renderTaskRow returns a plain (unstyled) row string for task t.
func renderTaskRow(t domain.Task, now time.Time, descW int) string {
	status := taskStatusLabel(t, now)
	id := padOrTrunc(t.ID, colIDWidth)
	created := padOrTrunc(format.FormatDisplayTime(t.CreatedAt), colCreatedWidth)
	due := padOrTrunc(dueDisplay(t), colDueWidth)

	var b strings.Builder
	fmt.Fprintf(&b, "%-*s%s%-*s%s", colStatusWidth, status, colSep, colIDWidth, id, colSep)
	if descW > 0 {
		desc := padOrTrunc(sanitize(t.Description), descW)
		fmt.Fprintf(&b, "%-*s%s", descW, desc, colSep)
	}
	fmt.Fprintf(&b, "%-*s%s%-*s", colCreatedWidth, created, colSep, colDueWidth, due)
	return b.String()
}

// colorTaskRow wraps line in lipgloss color based on task state.
// STATUS text is already present in line — color is purely additive (NFR-A2).
func colorTaskRow(t domain.Task, now time.Time, line string) string {
	if t.IsCompleted {
		return styleDone.Render(line)
	}
	if domain.IsOverdue(t, now) {
		return styleOverdue.Render(line)
	}
	return line
}

// taskStatusLabel returns the STATUS column value for display (OPEN/OVERDUE/DONE).
// Text is always present so NFR-A2 is satisfied without relying on color alone.
func taskStatusLabel(t domain.Task, now time.Time) string {
	if t.IsCompleted {
		return statusDone
	}
	if domain.IsOverdue(t, now) {
		return statusOverdue
	}
	return statusOpen
}

// dueDisplay returns the formatted complete-by string, or "—" when no deadline is set.
func dueDisplay(t domain.Task) string {
	if t.CompleteBy.IsZero() {
		return "—"
	}
	return format.FormatDisplayTime(t.CompleteBy)
}

// sanitize replaces control characters that would break the column layout.
func sanitize(s string) string {
	s = strings.ReplaceAll(s, "\t", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}

// padOrTrunc pads s to exactly width runes, or truncates to width-1 runes + "…".
func padOrTrunc(s string, width int) string {
	if width <= 0 {
		return ""
	}
	n := utf8.RuneCountInString(s)
	if n <= width {
		return s + strings.Repeat(" ", width-n)
	}
	runes := []rune(s)
	if width == 1 {
		return string(runes[:1])
	}
	return string(runes[:width-1]) + "…"
}
