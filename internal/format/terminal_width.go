package format

import (
	"io"
	"os"
	"strconv"
	"strings"

	"golang.org/x/term"
)

// defaultTerminalCols is used when COLUMNS is unset and terminal size cannot be read (non-TTY, tests, pipes).
const defaultTerminalCols = 80

// ResolveListWidthFrom returns the effective terminal width for list rendering.
// Precedence:
//  1. COLUMNS environment variable, if it parses to a positive integer
//  2. golang.org/x/term GetSize on stdout when it is an *os.File and a terminal
//  3. defaultTerminalCols (~80 cols UX floor)
func ResolveListWidthFrom(stdout io.Writer) int {
	if n := columnsFromEnv(); n > 0 {
		return n
	}
	f, ok := stdout.(*os.File)
	if !ok {
		return defaultTerminalCols
	}
	fd := int(f.Fd())
	if !term.IsTerminal(fd) {
		return defaultTerminalCols
	}
	w, _, err := term.GetSize(fd)
	if err != nil || w <= 0 {
		return defaultTerminalCols
	}
	return w
}

func columnsFromEnv() int {
	s := strings.TrimSpace(os.Getenv("COLUMNS"))
	if s == "" {
		return 0
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return 0
	}
	return n
}
