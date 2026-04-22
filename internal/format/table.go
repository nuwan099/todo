package format

import (
	"bytes"
	"fmt"
	"strings"
	"text/tabwriter"
	"time"
	"unicode/utf8"

	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
)

// DefaultListStatusOpen is the STATUS column value for incomplete, not-yet-overdue tasks.
const DefaultListStatusOpen = "OPEN"

// DefaultListStatusOverdue is the STATUS column value when [domain.IsOverdue] is true.
const DefaultListStatusOverdue = "OVERDUE"

// summaryEllipsis is appended when SUMMARY is truncated (Story 3.5 / UX-DR11).
const summaryEllipsis = "..."

// tabwriterColumnGaps is the number of padding regions between 6 columns in [text/tabwriter.Writer] (padding=2).
const tabwriterColumnGaps = 5

// tabwriterPad is the minimum padding runes between tabwriter columns (must match NewWriter(..., 2, ' ', 0)).
const tabwriterPad = 2

// minSummaryColumnRunes is the minimum width of the SUMMARY column in B+C output: header "SUMMARY" and
// separator "-------" are both 7 runes, so the tabwriter sixth column is never narrower than this.
const minSummaryColumnRunes = 7

// DefaultListLayout selects interactive B+C table vs plain F-style (TSV) output.
type DefaultListLayout int

const (
	// DefaultListLayoutInteractiveBC is the primary terminal table: header, "--" separator, tabwriter-aligned rows.
	DefaultListLayoutInteractiveBC DefaultListLayout = iota
	// DefaultListLayoutPlainF is pipe/script friendly: single header line, tab-separated rows, no separator row.
	DefaultListLayoutPlainF
)

// DefaultListOpts configures default list rendering.
type DefaultListOpts struct {
	Now           time.Time
	Layout        DefaultListLayout
	TerminalWidth int // max line width; 0 means defaultTerminalCols. Set by cmd/list via ResolveListWidthFrom.
}

// RenderDefaultList builds the default list for incomplete tasks (already filtered, e.g. IncompleteTasks).
// Layout selects B+C interactive table vs F-style TSV; Now is the reference instant for overdue (typically time.Now().UTC()).
// Zero tasks: neutral empty-state message on stdout (see renderDefaultListEmpty); no table headers.
func RenderDefaultList(tasks []domain.Task, opts DefaultListOpts) string {
	if len(tasks) == 0 {
		return renderDefaultListEmpty(opts.Layout)
	}
	tw := opts.TerminalWidth
	if tw <= 0 {
		tw = defaultTerminalCols
	}
	opts.TerminalWidth = tw
	switch opts.Layout {
	case DefaultListLayoutPlainF:
		return renderDefaultListPlainF(tasks, opts)
	default:
		return renderDefaultListInteractiveBC(tasks, opts)
	}
}

func statusCell(t domain.Task, now time.Time) string {
	if domain.IsOverdue(t, now) {
		return DefaultListStatusOverdue
	}
	return DefaultListStatusOpen
}

// defaultListAffordanceCell is the per-row completion hint (Story 3.4): checkbox metaphor plus copy-pastable command.
func defaultListAffordanceCell(taskID string) string {
	return "[ ] todo done " + taskID
}

func columnWidthsFirstFive(tasks []domain.Task, now time.Time) [5]int {
	headers := [5]string{"ID", "STATUS", "[ ]", "CREATED", "DUE"}
	// Separator row (same as render) participates in tabwriter column widths.
	sep := [5]string{"--", "------", "---", "-------", "---"}
	var w [5]int
	for i := range headers {
		w[i] = utf8.RuneCountInString(headers[i])
		if rw := utf8.RuneCountInString(sep[i]); rw > w[i] {
			w[i] = rw
		}
	}
	for _, t := range tasks {
		cells := [5]string{
			t.ID,
			statusCell(t, now),
			defaultListAffordanceCell(t.ID),
			FormatDisplayTime(t.CreatedAt),
			FormatDisplayTime(t.CompleteBy),
		}
		for i := range cells {
			rw := utf8.RuneCountInString(cells[i])
			if rw > w[i] {
				w[i] = rw
			}
		}
	}
	return w
}

func maxSummaryRunesBC(terminalWidth int, colWidths [5]int) int {
	sum := 0
	for _, cw := range colWidths {
		sum += cw
	}
	sum += tabwriterColumnGaps * tabwriterPad
	R := terminalWidth - sum
	if R < 0 {
		return 0
	}
	// Budget R is the maximum width of column 6. That column is at least minSummaryColumnRunes wide due to
	// header/separator rows; only then can longer summary text widen it further.
	if R < minSummaryColumnRunes {
		return 0
	}
	return R
}

func maxSummaryRunesPlainF(terminalWidth int, id, status, afford, created, due string) int {
	fields := []string{id, status, afford, created, due}
	sum := 0
	for _, f := range fields {
		sum += utf8.RuneCountInString(f)
		sum += 1 // tab after each of the five prefix fields (last tab precedes SUMMARY)
	}
	n := terminalWidth - sum
	if n < 0 {
		return 0
	}
	return n
}

// truncateSummaryWithEllipsis trims s to fit maxRunes display cells, appending summaryEllipsis when shortened.
// Uses rune boundaries. If maxRunes is too small to show any content plus ellipsis, only a prefix of the ellipsis may show.
func truncateSummaryWithEllipsis(s string, maxRunes int) string {
	if maxRunes <= 0 {
		return ""
	}
	runes := []rune(s)
	ell := []rune(summaryEllipsis)
	ellLen := len(ell)
	if len(runes) <= maxRunes {
		return s
	}
	if maxRunes <= ellLen {
		return string(ell[:maxRunes])
	}
	keep := maxRunes - ellLen
	return string(runes[:keep]) + summaryEllipsis
}

func renderDefaultListInteractiveBC(tasks []domain.Task, opts DefaultListOpts) string {
	now := opts.Now
	tw := opts.TerminalWidth
	widths := columnWidthsFirstFive(tasks, now)
	maxSum := maxSummaryRunesBC(tw, widths)

	var buf bytes.Buffer
	w := tabwriter.NewWriter(&buf, 0, 0, tabwriterPad, ' ', 0)
	fmt.Fprintln(w, "ID\tSTATUS\t[ ]\tCREATED\tDUE\tSUMMARY")
	fmt.Fprintln(w, "--\t------\t---\t-------\t---\t-------")
	for _, t := range tasks {
		raw := sanitizeSummaryCell(t.Description)
		sum := truncateSummaryWithEllipsis(raw, maxSum)
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n",
			t.ID,
			statusCell(t, now),
			defaultListAffordanceCell(t.ID),
			FormatDisplayTime(t.CreatedAt),
			FormatDisplayTime(t.CompleteBy),
			sum,
		)
	}
	_ = w.Flush()
	s := buf.String()
	if s != "" && !strings.HasSuffix(s, "\n") {
		s += "\n"
	}
	return colorOverdueBCLines(s, tasks, now)
}

// colorOverdueBCLines wraps each overdue task data line in red after tabwriter output so escape
// sequences are not counted as column width. Header and separator lines are unchanged.
func colorOverdueBCLines(s string, tasks []domain.Task, now time.Time) string {
	trimmed := strings.TrimSuffix(s, "\n")
	lines := strings.Split(trimmed, "\n")
	if len(lines) < 2+len(tasks) {
		return s
	}
	for i := range tasks {
		if !domain.IsOverdue(tasks[i], now) {
			continue
		}
		idx := 2 + i
		if idx >= len(lines) {
			break
		}
		lines[idx] = ANSIFgRed + lines[idx] + ANSIReset
	}
	return strings.Join(lines, "\n") + "\n"
}

func renderDefaultListPlainF(tasks []domain.Task, opts DefaultListOpts) string {
	now := opts.Now
	tw := opts.TerminalWidth
	var b strings.Builder
	b.WriteString("ID\tSTATUS\t[ ]\tCREATED\tDUE\tSUMMARY\n")
	for _, t := range tasks {
		raw := sanitizeSummaryCell(t.Description)
		maxSum := maxSummaryRunesPlainF(tw,
			t.ID,
			statusCell(t, now),
			defaultListAffordanceCell(t.ID),
			FormatDisplayTime(t.CreatedAt),
			FormatDisplayTime(t.CompleteBy),
		)
		sum := truncateSummaryWithEllipsis(raw, maxSum)
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%s\t%s\n",
			t.ID,
			statusCell(t, now),
			defaultListAffordanceCell(t.ID),
			FormatDisplayTime(t.CreatedAt),
			FormatDisplayTime(t.CompleteBy),
			sum,
		)
	}
	return b.String()
}

func sanitizeSummaryCell(s string) string {
	s = strings.ReplaceAll(s, "\t", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}
