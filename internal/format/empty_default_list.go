package format

import "strings"

// DefaultListEmptyAddExample is a copy-pastable example aligned with cmd/add (positional description + --complete-by RFC 3339).
const DefaultListEmptyAddExample = `todo add "My first task" --complete-by 2026-04-25T17:00:00Z`

func renderDefaultListEmpty(layout DefaultListLayout) string {
	switch layout {
	case DefaultListLayoutPlainF:
		return renderDefaultListEmptyPlainF()
	default:
		return renderDefaultListEmptyInteractiveBC()
	}
}

func renderDefaultListEmptyInteractiveBC() string {
	var b strings.Builder
	b.WriteString("No open tasks.\n\n")
	b.WriteString("Add one with:\n")
	b.WriteString("  ")
	b.WriteString(DefaultListEmptyAddExample)
	b.WriteString("\n")
	return b.String()
}

func renderDefaultListEmptyPlainF() string {
	return "No open tasks. Add: " + DefaultListEmptyAddExample + "\n"
}
