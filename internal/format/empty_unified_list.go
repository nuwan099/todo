package format

import "strings"

func renderUnifiedListEmpty(layout DefaultListLayout) string {
	switch layout {
	case DefaultListLayoutPlainF:
		return renderUnifiedListEmptyPlainF()
	default:
		return renderUnifiedListEmptyInteractiveBC()
	}
}

func renderUnifiedListEmptyInteractiveBC() string {
	var b strings.Builder
	b.WriteString("No tasks yet.\n\n")
	b.WriteString("Add one with:\n")
	b.WriteString("  ")
	b.WriteString(DefaultListEmptyAddExample)
	b.WriteString("\n")
	return b.String()
}

func renderUnifiedListEmptyPlainF() string {
	return "No tasks yet. Add: " + DefaultListEmptyAddExample + "\n"
}
