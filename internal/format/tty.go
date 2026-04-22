package format

import (
	"os"

	"golang.org/x/term"
)

// UseInteractiveListLayout reports whether the default list should use the interactive B+C table.
// It returns false when NO_COLOR is set (any non-empty value) or when stdout is not a terminal.
// When stdout is not *os.File, callers should treat output as non-interactive (plain F-style).
func UseInteractiveListLayout(stdout *os.File, noColor bool) bool {
	if noColor || stdout == nil {
		return false
	}
	return term.IsTerminal(int(stdout.Fd()))
}
