package format

import "strings"

func renderCompletedListEmpty(layout DefaultListLayout) string {
	switch layout {
	case DefaultListLayoutPlainF:
		return renderCompletedListEmptyPlainF()
	default:
		return renderCompletedListEmptyInteractiveBC()
	}
}

func renderCompletedListEmptyInteractiveBC() string {
	var b strings.Builder
	b.WriteString("No completed tasks yet.\n\n")
	b.WriteString("See open work:\n")
	b.WriteString("  todo list -i\n\n")
	b.WriteString("Mark a task finished:\n")
	b.WriteString("  todo done <id>\n")
	return b.String()
}

func renderCompletedListEmptyPlainF() string {
	return "No completed tasks yet. Open: todo list -i — mark done: todo done <id>\n"
}
