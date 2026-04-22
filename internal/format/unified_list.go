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

func unifiedStatusCell(t domain.Task, now time.Time) string {
	if t.IsCompleted {
		return DefaultCompletedListStatusDone
	}
	return statusCell(t, now)
}

func unifiedAffordanceCell(t domain.Task) string {
	if t.IsCompleted {
		return completedListAffordanceCell()
	}
	return defaultListAffordanceCell(t.ID)
}

func columnWidthsUnifiedFive(tasks []domain.Task, now time.Time) [5]int {
	headers := [5]string{"ID", "STATUS", "[ ]", "CREATED", "DUE"}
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
			unifiedStatusCell(t, now),
			unifiedAffordanceCell(t),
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

// RenderUnifiedList prints all tasks (complete and incomplete) in one table. Interactive BC
// uses green for completed rows and red for overdue incomplete rows; OPEN rows are unstyled.
func RenderUnifiedList(tasks []domain.Task, opts DefaultListOpts) string {
	if len(tasks) == 0 {
		return renderUnifiedListEmpty(opts.Layout)
	}
	tw := opts.TerminalWidth
	if tw <= 0 {
		tw = defaultTerminalCols
	}
	opts.TerminalWidth = tw
	switch opts.Layout {
	case DefaultListLayoutPlainF:
		return renderUnifiedListPlainF(tasks, opts)
	default:
		return renderUnifiedListInteractiveBC(tasks, opts)
	}
}

func renderUnifiedListInteractiveBC(tasks []domain.Task, opts DefaultListOpts) string {
	now := opts.Now
	tw := opts.TerminalWidth
	widths := columnWidthsUnifiedFive(tasks, now)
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
			unifiedStatusCell(t, now),
			unifiedAffordanceCell(t),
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
	return colorUnifiedBCLines(s, tasks, now)
}

func colorUnifiedBCLines(s string, tasks []domain.Task, now time.Time) string {
	trimmed := strings.TrimSuffix(s, "\n")
	lines := strings.Split(trimmed, "\n")
	if len(lines) < 2+len(tasks) {
		return s
	}
	for i := range tasks {
		idx := 2 + i
		if idx >= len(lines) {
			break
		}
		t := tasks[i]
		switch {
		case t.IsCompleted:
			lines[idx] = ANSIFgGreen + lines[idx] + ANSIReset
		case domain.IsOverdue(t, now):
			lines[idx] = ANSIFgRed + lines[idx] + ANSIReset
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

func renderUnifiedListPlainF(tasks []domain.Task, opts DefaultListOpts) string {
	now := opts.Now
	tw := opts.TerminalWidth
	var b strings.Builder
	b.WriteString("ID\tSTATUS\t[ ]\tCREATED\tDUE\tSUMMARY\n")
	for _, t := range tasks {
		raw := sanitizeSummaryCell(t.Description)
		st := unifiedStatusCell(t, now)
		aff := unifiedAffordanceCell(t)
		maxSum := maxSummaryRunesPlainF(tw,
			t.ID,
			st,
			aff,
			FormatDisplayTime(t.CreatedAt),
			FormatDisplayTime(t.CompleteBy),
		)
		sum := truncateSummaryWithEllipsis(raw, maxSum)
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%s\t%s\n",
			t.ID,
			st,
			aff,
			FormatDisplayTime(t.CreatedAt),
			FormatDisplayTime(t.CompleteBy),
			sum,
		)
	}
	return b.String()
}
