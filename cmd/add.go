package cmd

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/simple-demo-app-for-bmad/todo/internal/config"
	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
	"github.com/simple-demo-app-for-bmad/todo/internal/format"
	"github.com/simple-demo-app-for-bmad/todo/internal/store"
	"github.com/spf13/cobra"
)

// addCompleteBy backs the --complete-by flag (RFC 3339 or EOB). Reset between tests
// via resetAddCmdForTest in cmd/add_test.go.
var addCompleteBy string

var addCmd = &cobra.Command{
	Use:   "add <description>",
	Short: "Add a new task with a complete-by deadline",
	Long: `add appends a new task to the task store at storage.path from the resolved config file.

The description is the positional argument (quote multi-word descriptions in PowerShell).
--complete-by is required. Use an RFC 3339 timestamp such as 2026-04-25T17:00:00Z (UTC) or
2026-04-25T17:00:00-04:00 (explicit offset), or the sentinel EOB (case-insensitive) for
today at 17:00 IST — Indian Standard Time, Asia/Kolkata ("end of business" on that calendar day in IST). Successful invocations write to the
store using the same atomic save and exclusive lock as other commands; on lock conflict
the command exits non-zero without retrying (see root help for concurrency details).

Config defaults to <UserConfigDir>/todo/config.toml unless --config is set; see todo config for resolved paths.`,
	Example: "  " + format.DefaultListEmptyAddExample,
	Args:          cobra.ExactArgs(1),
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runAdd,
}

func init() {
	addCmd.Flags().StringVar(&addCompleteBy, "complete-by", "", "required deadline: RFC 3339 (e.g. 2026-04-25T17:00:00Z) or EOB for today 17:00 IST")
	rootCmd.AddCommand(addCmd)
}

func runAdd(cmd *cobra.Command, args []string) error {
	// Validate flag and description BEFORE any store I/O so a bad invocation
	// never opens a file or holds a lock (AC #3 — "no on-disk side effects").
	if strings.TrimSpace(addCompleteBy) == "" {
		fmt.Fprintln(cmd.ErrOrStderr(), "add: --complete-by is required (RFC 3339, e.g. 2026-04-25T17:00:00Z, or EOB for today 17:00 IST)")
		return errMissingCompleteBy
	}
	deadline, err := domain.ParseCompleteBy(addCompleteBy, time.Now())
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "add: invalid --complete-by %q: %v (expected RFC 3339 or EOB)\n", addCompleteBy, err)
		return fmt.Errorf("add: invalid --complete-by %q: %w", addCompleteBy, err)
	}
	if strings.TrimSpace(args[0]) == "" {
		fmt.Fprintln(cmd.ErrOrStderr(), "add: description must not be empty")
		return domain.ErrEmptyDescription
	}

	path, err := resolveConfigPath(cmd)
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "add: %v\n", err)
		return err
	}
	cfg, err := config.Load(config.LoadOptions{ConfigPath: path})
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "add: %v\n", err)
		return err
	}

	storePath := strings.TrimSpace(cfg.Storage.Path)

	tasks, err := store.Load(storePath)
	if err != nil {
		formatStoreLoadError(cmd.ErrOrStderr(), "add", storePath, err)
		return err
	}

	task, err := domain.NewTask(domain.NewIDGenerator(), args[0], deadline, time.Now(), tasks)
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "add: %v\n", err)
		return err
	}

	tasks = append(tasks, task)
	if err := store.Save(storePath, tasks); err != nil {
		formatStoreSaveError(cmd.ErrOrStderr(), "add", storePath, err)
		return err
	}

	_, _ = WriteAddSuccess(cmd.OutOrStdout(), task.ID,
		format.FormatDisplayTime(task.CreatedAt),
		format.FormatDisplayTime(task.CompleteBy),
	)
	return nil
}

// errMissingCompleteBy is returned (after the user-facing line is written) when the
// --complete-by flag was omitted. The stderr message has already been printed by the
// time it bubbles out of runAdd; it exists so Cobra returns a non-nil error and the
// process exits non-zero.
var errMissingCompleteBy = errors.New("add: --complete-by is required")
