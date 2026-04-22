package format

import "strings"

// RenderOverdueListEmpty is printed when list --overdue matches zero overdue tasks.
func RenderOverdueListEmpty(layout DefaultListLayout) string {
	switch layout {
	case DefaultListLayoutPlainF:
		return "No overdue tasks. Open work: todo list -i — all tasks: todo list\n"
	default:
		var b strings.Builder
		b.WriteString("No overdue tasks.\n\n")
		b.WriteString("See open work:\n")
		b.WriteString("  todo list -i\n\n")
		b.WriteString("See all tasks:\n")
		b.WriteString("  todo list\n")
		return b.String()
	}
}
