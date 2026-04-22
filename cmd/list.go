package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/simple-demo-app-for-bmad/todo/internal/config"
	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
	"github.com/simple-demo-app-for-bmad/todo/internal/format"
	"github.com/simple-demo-app-for-bmad/todo/internal/store"
	"github.com/spf13/cobra"
)

var listIncomplete, listCompleted, listOverdue bool

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List tasks (all by default; filter with -i, -c, or -o)",
	Long: `With no filter flags, list prints every task — completed and incomplete — to stdout in
one table (ID, STATUS, third column, CREATED, DUE, SUMMARY). STATUS is DONE, OPEN, or OVERDUE;
the third column shows [x] for completed rows or "[ ] todo done <id>" for incomplete rows.
On a color-capable interactive terminal, completed rows may appear green, overdue incomplete
rows red, and OPEN rows unstyled; text labels remain authoritative.

  -i / --incomplete   only tasks not yet completed (same OPEN/OVERDUE table as before).
  -c / --completed    only completed tasks (same as "todo completed").
  -o / --overdue      only incomplete tasks that are overdue at the current time.

At most one of -i, -c, and -o may be set.

When the chosen view has no rows, list prints a short message on stdout (not stderr); exit code is 0.

Long SUMMARY text is truncated with "..." only after fixed columns. Line width comes from the
COLUMNS environment variable if set to a positive integer; otherwise, on an interactive terminal,
from the console width; if unknown, a default of 80 columns is used.

On an interactive terminal (stdout is a TTY and NO_COLOR is unset), output uses a B+C-style
column table. When stdout is not a terminal (e.g. piped) or NO_COLOR is set, output is
tab-separated (F-style) for scripts and logs.`,
	Example: `  todo list
  todo list -i
  todo list -c
  todo list -o
  todo --config C:\Users\you\AppData\Roaming\todo\config.toml list`,
	Args:          cobra.NoArgs,
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runList,
}

func init() {
	listCmd.Flags().BoolVarP(&listIncomplete, "incomplete", "i", false, "list only incomplete (open) tasks")
	listCmd.Flags().BoolVarP(&listCompleted, "completed", "c", false, "list only completed tasks")
	listCmd.Flags().BoolVarP(&listOverdue, "overdue", "o", false, "list only overdue incomplete tasks")
	listCmd.MarkFlagsMutuallyExclusive("incomplete", "completed", "overdue")
	rootCmd.AddCommand(listCmd)
}

func runList(cmd *cobra.Command, args []string) error {
	path, err := resolveConfigPath(cmd)
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "list: %v\n", err)
		return err
	}
	cfg, err := config.Load(config.LoadOptions{ConfigPath: path})
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "list: %v\n", err)
		return err
	}

	storePath := strings.TrimSpace(cfg.Storage.Path)
	tasks, err := store.Load(storePath)
	if err != nil {
		formatStoreLoadError(cmd.ErrOrStderr(), "list", storePath, err)
		return err
	}
	if tasks == nil {
		tasks = []domain.Task{}
	}

	now := time.Now().UTC()
	out := cmd.OutOrStdout()
	lineWidth := format.ResolveListWidthFrom(out)
	noColor := os.Getenv("NO_COLOR") != ""
	layout := format.DefaultListLayoutPlainF
	if f, ok := out.(*os.File); ok {
		if format.UseInteractiveListLayout(f, noColor) {
			layout = format.DefaultListLayoutInteractiveBC
		}
	}
	opts := format.DefaultListOpts{Now: now, Layout: layout, TerminalWidth: lineWidth}

	switch {
	case listIncomplete:
		fmt.Fprint(out, format.RenderDefaultList(domain.IncompleteTasks(tasks), opts))
	case listCompleted:
		fmt.Fprint(out, format.RenderCompletedList(domain.CompletedTasks(tasks), opts))
	case listOverdue:
		overdue := domain.OverdueIncompleteTasks(tasks, now)
		if len(overdue) == 0 {
			fmt.Fprint(out, format.RenderOverdueListEmpty(layout))
		} else {
			fmt.Fprint(out, format.RenderDefaultList(overdue, opts))
		}
	default:
		fmt.Fprint(out, format.RenderUnifiedList(domain.AllTasksSorted(tasks), opts))
	}
	return nil
}
