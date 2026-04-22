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

var completedCmd = &cobra.Command{
	Use:   "completed",
	Short: "List completed tasks only (day review)",
	Long: `completed prints only tasks marked done to stdout — the same column layout as list
(ID, STATUS, "[ ]" header slot, CREATED, DUE, SUMMARY). STATUS shows DONE; the third column
shows [x] for completed rows (list uses OPEN/OVERDUE and "[ ] todo done <id>" in that slot).

The same completed-only view is "todo list -c" or "todo list --completed"; "list" and
"completed" are interchangeable for that view. Use "todo list -i" for open work only.

When there are no completed tasks, completed prints a short neutral message on stdout
(not stderr); exit code is 0.

On an interactive terminal (stdout is a TTY and NO_COLOR is unset), output uses the
B+C-style column table. When stdout is not a terminal or NO_COLOR is set, output is
tab-separated (F-style) for scripts and logs. Long SUMMARY text is truncated like list.`,
	Example: `  todo completed`,
	Args:          cobra.NoArgs,
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runCompleted,
}

func init() {
	rootCmd.AddCommand(completedCmd)
}

func runCompleted(cmd *cobra.Command, args []string) error {
	path, err := resolveConfigPath(cmd)
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "completed: %v\n", err)
		return err
	}
	cfg, err := config.Load(config.LoadOptions{ConfigPath: path})
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "completed: %v\n", err)
		return err
	}

	storePath := strings.TrimSpace(cfg.Storage.Path)
	tasks, err := store.Load(storePath)
	if err != nil {
		formatStoreLoadError(cmd.ErrOrStderr(), "completed", storePath, err)
		return err
	}
	if tasks == nil {
		tasks = []domain.Task{}
	}

	completed := domain.CompletedTasks(tasks)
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
	fmt.Fprint(out, format.RenderCompletedList(completed, format.DefaultListOpts{Now: now, Layout: layout, TerminalWidth: lineWidth}))
	return nil
}
