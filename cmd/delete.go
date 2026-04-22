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

var deleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete a task by id",
	Long: `delete permanently removes the task with the given id from the store.

If the id is not found, delete exits with a non-zero status and prints an error on stderr.`,
	Example: `  todo delete abcd1234`,
	Args:          cobra.ExactArgs(1),
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runDelete,
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}

func runDelete(cmd *cobra.Command, args []string) error {
	id := strings.TrimSpace(args[0])
	if id == "" {
		fmt.Fprintln(cmd.ErrOrStderr(), "delete: task id must not be empty")
		return errDeleteEmptyID
	}

	path, err := resolveConfigPath(cmd)
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "delete: %v\n", err)
		return err
	}
	cfg, err := config.Load(config.LoadOptions{ConfigPath: path})
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "delete: %v\n", err)
		return err
	}

	storePath := strings.TrimSpace(cfg.Storage.Path)
	tasks, err := store.Load(storePath)
	if err != nil {
		formatStoreLoadError(cmd.ErrOrStderr(), "delete", storePath, err)
		return err
	}
	if tasks == nil {
		tasks = []domain.Task{}
	}

	updated, err := domain.RemoveTaskByID(tasks, id)
	if err != nil {
		if errors.Is(err, domain.ErrTaskNotFound) {
			fmt.Fprintf(cmd.ErrOrStderr(), "delete: no task with id %q\n", id)
			return err
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "delete: %v\n", err)
		return err
	}

	if err := store.Save(storePath, updated); err != nil {
		formatStoreSaveError(cmd.ErrOrStderr(), "delete", storePath, err)
		return err
	}

	_, _ = WriteDeleteSuccess(cmd.OutOrStdout(), id)
	return nil
}

var errDeleteEmptyID = errors.New("delete: task id must not be empty")
