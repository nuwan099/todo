package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/simple-demo-app-for-bmad/todo/internal/config"
	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
	"github.com/simple-demo-app-for-bmad/todo/internal/store"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var purgeForce bool

// stdinInteractive reports whether purge should prompt on a terminal. Tests may
// replace it to simulate interactive confirmation with a buffer-backed stdin.
var stdinInteractive = defaultStdinInteractive

func defaultStdinInteractive(cmd *cobra.Command) bool {
	in := cmd.InOrStdin()
	f, ok := in.(*os.File)
	if !ok {
		return false
	}
	return term.IsTerminal(int(f.Fd()))
}

// errPurgeNonInteractive is returned when stdin is not a TTY and --force was not set.
var errPurgeNonInteractive = errors.New("purge: stdin is not a terminal (use --force or run interactively)")

var purgeCmd = &cobra.Command{
	Use:   "purge",
	Short: "Destructive: remove all tasks from the store",
	Long: `purge deletes every task in the JSON store at [storage].path — destructive and irreversible unless you restore the file from a backup.

Interactive terminal: prints a [y/N] confirmation before changing the file. Default is No — press Enter or type n to abort without changes.

Non-interactive (stdin is not a terminal, e.g. pipes or scripts): refuses to run unless you pass --force so automated runs cannot wipe data by accident.

Recovery: there is no built-in rollback. Restore the task file from Windows File History, shadow copies, or any backup you keep of the absolute path printed by todo config (use the same --config as purge).

Writes use the same atomic temp→sync→rename path and exclusive lock as other commands.`,
	Example: `  todo purge
  todo purge --force`,
	Args:          cobra.NoArgs,
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runPurge,
}

func init() {
	purgeCmd.Flags().BoolVar(&purgeForce, "force", false, "skip confirmation (required when stdin is not a terminal)")
	rootCmd.AddCommand(purgeCmd)
}

func readPurgeConfirmation(cmd *cobra.Command) (yes bool, err error) {
	fmt.Fprintf(cmd.ErrOrStderr(), "This will permanently delete ALL tasks. Type 'yes' or 'y' to continue [y/N]: ")
	sc := bufio.NewScanner(cmd.InOrStdin())
	if !sc.Scan() {
		if scanErr := sc.Err(); scanErr != nil {
			return false, scanErr
		}
		return false, nil
	}
	s := strings.ToLower(strings.TrimSpace(sc.Text()))
	switch s {
	case "y", "yes":
		return true, nil
	default:
		return false, nil
	}
}

func runPurge(cmd *cobra.Command, args []string) error {
	path, err := resolveConfigPath(cmd)
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "purge: %v\n", err)
		return err
	}
	cfg, err := config.Load(config.LoadOptions{ConfigPath: path})
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "purge: %v\n", err)
		return err
	}

	storePath := strings.TrimSpace(cfg.Storage.Path)
	tasks, err := store.Load(storePath)
	if err != nil {
		formatStoreLoadError(cmd.ErrOrStderr(), "purge", storePath, err)
		return err
	}
	if tasks == nil {
		tasks = []domain.Task{}
	}
	if len(tasks) == 0 {
		_, _ = WritePurgeEmpty(cmd.OutOrStdout())
		return nil
	}

	if !purgeForce {
		if !stdinInteractive(cmd) {
			fmt.Fprintln(cmd.ErrOrStderr(), "purge: cannot prompt for confirmation (stdin is not a terminal). Use --force to remove all tasks without a prompt, or run todo purge from an interactive terminal.")
			return errPurgeNonInteractive
		}
		ok, err := readPurgeConfirmation(cmd)
		if err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "purge: %v\n", err)
			return err
		}
		if !ok {
			fmt.Fprintln(cmd.ErrOrStderr(), "purge: cancelled (no changes made).")
			return nil
		}
	}

	if err := store.Save(storePath, nil); err != nil {
		formatStoreSaveError(cmd.ErrOrStderr(), "purge", storePath, err)
		return err
	}
	_, _ = WritePurgeSuccess(cmd.OutOrStdout())
	return nil
}
