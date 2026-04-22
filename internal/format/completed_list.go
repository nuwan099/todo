package format

import (
	"bytes"
	"fmt"
	"strings"
	"text/tabwriter"
	"unicode/utf8"

	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
)

// DefaultCompletedListStatusDone is the STATUS column value for completed tasks in [RenderCompletedList].
const DefaultCompletedListStatusDone = "DONE"

func completedListAffordanceCell() string { return "[x]" }

// columnWidthsCompletedFive mirrors [columnWidthsFirstFive] for the completed-only view: fixed DONE + [x] cells.
func columnWidthsCompletedFive(tasks []domain.Task) [5]int {
	headers := [5]string{"ID", "STATUS", "[ ]", "CREATED", "DUE"}
	sep := [5]string{"--", "------", "---", "-------", "---"}
	status := DefaultCompletedListStatusDone
	aff := completedListAffordanceCell()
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
			status,
			aff,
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

// RenderCompletedList builds the completed-only table (tasks already filtered, e.g. [domain.CompletedTasks]).
// Layout and width behavior match [RenderDefaultList].
func RenderCompletedList(tasks []domain.Task, opts DefaultListOpts) string {
	if len(tasks) == 0 {
		return renderCompletedListEmpty(opts.Layout)
	}
	tw := opts.TerminalWidth
	if tw <= 0 {
		tw = defaultTerminalCols
	}
	opts.TerminalWidth = tw
	switch opts.Layout {
	case DefaultListLayoutPlainF:
		return renderCompletedListPlainF(tasks, opts)
	default:
		return renderCompletedListInteractiveBC(tasks, opts)
	}
}

func renderCompletedListInteractiveBC(tasks []domain.Task, opts DefaultListOpts) string {
	tw := opts.TerminalWidth
	widths := columnWidthsCompletedFive(tasks)
	maxSum := maxSummaryRunesBC(tw, widths)

	var buf bytes.Buffer
	w := tabwriter.NewWriter(&buf, 0, 0, tabwriterPad, ' ', 0)
	fmt.Fprintln(w, "ID\tSTATUS\t[ ]\tCREATED\tDUE\tSUMMARY")
	fmt.Fprintln(w, "--\t------\t---\t-------\t---\t-------")
	status := DefaultCompletedListStatusDone
	aff := completedListAffordanceCell()
	for _, t := range tasks {
		raw := sanitizeSummaryCell(t.Description)
		sum := truncateSummaryWithEllipsis(raw, maxSum)
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n",
			t.ID,
			status,
			aff,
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
	return colorDoneBCLines(s, len(tasks))
}

// colorDoneBCLines wraps each data row in green after tabwriter output (all rows are done tasks).
func colorDoneBCLines(s string, nTasks int) string {
	if nTasks == 0 {
		return s
	}
	trimmed := strings.TrimSuffix(s, "\n")
	lines := strings.Split(trimmed, "\n")
	if len(lines) < 2+nTasks {
		return s
	}
	for i := 0; i < nTasks; i++ {
		idx := 2 + i
		if idx >= len(lines) {
			break
		}
		lines[idx] = ANSIFgGreen + lines[idx] + ANSIReset
	}
	return strings.Join(lines, "\n") + "\n"
}

func renderCompletedListPlainF(tasks []domain.Task, opts DefaultListOpts) string {
	tw := opts.TerminalWidth
	var b strings.Builder
	b.WriteString("ID\tSTATUS\t[ ]\tCREATED\tDUE\tSUMMARY\n")
	status := DefaultCompletedListStatusDone
	aff := completedListAffordanceCell()
	for _, t := range tasks {
		raw := sanitizeSummaryCell(t.Description)
		maxSum := maxSummaryRunesPlainF(tw,
			t.ID,
			status,
			aff,
			FormatDisplayTime(t.CreatedAt),
			FormatDisplayTime(t.CompleteBy),
		)
		sum := truncateSummaryWithEllipsis(raw, maxSum)
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%s\t%s\n",
			t.ID,
			status,
			aff,
			FormatDisplayTime(t.CreatedAt),
			FormatDisplayTime(t.CompleteBy),
			sum,
		)
	}
	return b.String()
}
