package cmd

import (
	"errors"
	"fmt"
	"strings"

	"github.com/simple-demo-app-for-bmad/todo/internal/config"
	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
	"github.com/simple-demo-app-for-bmad/todo/internal/store"
	"github.com/spf13/cobra"
)

var doneCmd = &cobra.Command{
	Use:   "done <id>",
	Short: "Mark an incomplete task as completed by id",
	Long: `done sets is_completed to true for the task with the given id and saves the store.

If the id is not found, or the task is already completed, done exits with a non-zero
status and prints an error on stderr (messages differ so you can tell the cases apart).

The incomplete list (todo list --incomplete) shows each row with a "[ ] todo done <id>" hint
in the affordance column; copy-paste the command fragment to complete a task from the work surface.`,
	Example: `  todo done open1111`,
	Args:          cobra.ExactArgs(1),
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runDone,
}

func init() {
	rootCmd.AddCommand(doneCmd)
}

func runDone(cmd *cobra.Command, args []string) error {
	id := strings.TrimSpace(args[0])
	if id == "" {
		fmt.Fprintln(cmd.ErrOrStderr(), "done: task id must not be empty")
		return errDoneEmptyID
	}

	path, err := resolveConfigPath(cmd)
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "done: %v\n", err)
		return err
	}
	cfg, err := config.Load(config.LoadOptions{ConfigPath: path})
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "done: %v\n", err)
		return err
	}

	storePath := strings.TrimSpace(cfg.Storage.Path)
	tasks, err := store.Load(storePath)
	if err != nil {
		formatStoreLoadError(cmd.ErrOrStderr(), "done", storePath, err)
		return err
	}
	if tasks == nil {
		tasks = []domain.Task{}
	}

	updated, err := domain.CompleteTaskByID(tasks, id)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrTaskNotFound):
			fmt.Fprintf(cmd.ErrOrStderr(), "done: no task with id %q\n", id)
			return err
		case errors.Is(err, domain.ErrTaskAlreadyCompleted):
			fmt.Fprintf(cmd.ErrOrStderr(), "done: task %q is already completed\n", id)
			return err
		default:
			fmt.Fprintf(cmd.ErrOrStderr(), "done: %v\n", err)
			return err
		}
	}

	if err := store.Save(storePath, updated); err != nil {
		formatStoreSaveError(cmd.ErrOrStderr(), "done", storePath, err)
		return err
	}

	_, _ = WriteDoneSuccess(cmd.OutOrStdout(), id)
	return nil
}

var errDoneEmptyID = errors.New("done: task id must not be empty")
