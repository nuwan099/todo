package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/simple-demo-app-for-bmad/todo/internal/autosave"
	"github.com/simple-demo-app-for-bmad/todo/internal/config"
	"github.com/simple-demo-app-for-bmad/todo/internal/store"
	"github.com/spf13/cobra"
)

var watchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Run until interrupted; periodically autosaves unsaved in-memory task changes per config",
	Long: `watch loads the task store and runs until you press Ctrl+C (SIGINT).

Config resolution matches other commands (default <UserConfigDir>/todo/config.toml or --config);
see todo --help and todo config for paths.

Periodic saves use autosave_interval_seconds from the config file. When the value is 0,
no timer runs; the process still blocks until interrupted (autosave disabled).

Saves use the same atomic write and lock behavior as other commands. For typical store sizes
on a developer-class Windows machine, each save should complete in well under 500 ms; very
large files could take longer—if saves begin to stall the session, reduce task volume or
increase autosave_interval_seconds.

During each periodic save, the store advisory lock is held for the duration of that write;
other todo commands that need the same store can fail with a lock error while a save is in progress.

Errors and recovery: load and save failures are written to stderr with the store path and a
suggested next step, and the process exits non-zero. Recoverable save failures during a tick
(another instance holds the lock, transient permission errors, etc.) are logged to stderr and
retried on the next tick — the in-memory state stays "dirty" so no edits are silently lost. After
too many consecutive recoverable failures the loop bails out and exits non-zero. On Ctrl+C, if
there are unsaved changes, watch performs one best-effort final save before exiting.`,
	Args:          cobra.NoArgs,
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runWatch,
}

func init() {
	rootCmd.AddCommand(watchCmd)
}

func runWatch(cmd *cobra.Command, args []string) error {
	path, err := resolveConfigPath(cmd)
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "watch: %v\n", err)
		return err
	}
	cfg, err := config.Load(config.LoadOptions{ConfigPath: path})
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "watch: %v\n", err)
		return err
	}

	storePath := strings.TrimSpace(cfg.Storage.Path)
	tasks, err := store.Load(storePath)
	if err != nil {
		formatStoreLoadError(cmd.ErrOrStderr(), "watch", storePath, err)
		return err
	}

	interval := time.Duration(cfg.AutosaveIntervalSeconds) * time.Second
	errStream := cmd.ErrOrStderr()
	logger := func(format string, args ...any) {
		fmt.Fprintf(errStream, "watch: "+format+"\n", args...)
	}
	runner := autosave.NewRunner(storePath, interval, tasks, autosave.WithErrorLogger(logger))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	fmt.Fprintf(cmd.OutOrStdout(), "watch: loaded store %q; autosave_interval_seconds=%d (0=off). Press Ctrl+C to stop.\n", storePath, cfg.AutosaveIntervalSeconds)

	err = runner.Run(ctx)
	if errors.Is(err, context.Canceled) {
		fmt.Fprintf(cmd.OutOrStdout(), "watch: stopped.\n")
		return nil
	}
	if err != nil {
		formatStoreSaveError(cmd.ErrOrStderr(), "watch", storePath, err)
		return err
	}
	return nil
}
