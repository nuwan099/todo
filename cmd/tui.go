package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/simple-demo-app-for-bmad/todo/internal/autosave"
	"github.com/simple-demo-app-for-bmad/todo/internal/config"
	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
	"github.com/simple-demo-app-for-bmad/todo/internal/store"
	"github.com/simple-demo-app-for-bmad/todo/internal/tui"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// errNotATTY is the sentinel returned when stdout is not a terminal (FR31, NFR-A3).
var errNotATTY = errors.New("tui: interactive mode requires a TTY")

var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "Open the interactive full-screen task browser",
	Long: `tui opens a full-screen task browser you control entirely with the keyboard.

Navigation:
  ↑ / ↓          move up / down one row
  PgUp / PgDn    jump a page up / down
  Home / End      jump to the first / last row

Actions:
  Space           toggle the selected task between done and incomplete
  r               reload tasks from disk

Filter:
  a               all tasks (default)
  i               incomplete tasks only
  c               completed tasks only
  o               overdue tasks only

Other:
  ?               show / hide the key-binding overlay
  q / Esc         save and quit

Notes:
  tui requires an interactive terminal. Running it piped or redirected will
  print an error and exit — no partial output is written.

  Set NO_COLOR=1 to disable colors. Status labels (OPEN / OVERDUE / DONE)
  are always shown as text regardless of color settings.

  Any changes you make are saved automatically in the background.
  Quitting always flushes unsaved changes before the window closes.`,
	Args:          cobra.NoArgs,
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runTUI,
}

func init() {
	rootCmd.AddCommand(tuiCmd)
}

func runTUI(cmd *cobra.Command, args []string) error {
	// ── 1. TTY guard (FR31, NFR-A3) ──────────────────────────────────────────
	// Bubbletea requires a real terminal on stdout; piped/redirected invocations
	// must fail fast with a clear message and no partial TUI output.
	if !term.IsTerminal(int(os.Stdout.Fd())) {
		fmt.Fprintln(cmd.ErrOrStderr(),
			"tui: interactive mode requires a TTY; stdout is not a terminal.\n"+
				"     Run `todo tui` directly in a terminal, not piped or redirected.")
		return errNotATTY
	}

	// ── 2. Config ─────────────────────────────────────────────────────────────
	path, err := resolveConfigPath(cmd)
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "tui: %v\n", err)
		return err
	}
	cfg, err := config.Load(config.LoadOptions{ConfigPath: path})
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "tui: %v\n", err)
		return err
	}

	storePath := strings.TrimSpace(cfg.Storage.Path)

	// ── 3. Load task list ─────────────────────────────────────────────────────
	tasks, err := store.Load(storePath)
	if err != nil {
		formatStoreLoadError(cmd.ErrOrStderr(), "tui", storePath, err)
		return err
	}
	if tasks == nil {
		tasks = []domain.Task{}
	}

	// ── 4. Start autosave runner ──────────────────────────────────────────────
	// Identical lifecycle to cmd/watch.go: runner runs in a goroutine; the TUI's
	// main goroutine blocks in bubbletea; on TUI exit we cancel the context which
	// triggers runner.flushOnShutdown (no dirty state is abandoned).
	interval := time.Duration(cfg.AutosaveIntervalSeconds) * time.Second
	errStream := cmd.ErrOrStderr()
	logger := func(format string, fmtArgs ...any) {
		fmt.Fprintf(errStream, "tui: "+format+"\n", fmtArgs...)
	}
	runner := autosave.NewRunner(storePath, interval, tasks, autosave.WithErrorLogger(logger))

	ctx, cancel := context.WithCancel(context.Background())
	runnerDone := make(chan error, 1)
	go func() {
		runnerDone <- runner.Run(ctx)
	}()

	// ── 5. Run bubbletea ──────────────────────────────────────────────────────
	model := tui.NewModel(tasks, runner, storePath)
	prog := tea.NewProgram(
		model,
		tea.WithAltScreen(),    // full-screen mode; restores previous terminal content on exit
		tea.WithOutput(os.Stdout),
		tea.WithInput(os.Stdin),
	)
	if _, progErr := prog.Run(); progErr != nil {
		cancel()
		<-runnerDone
		fmt.Fprintf(cmd.ErrOrStderr(), "tui: %v\n", progErr)
		return progErr
	}

	// ── 6. Flush and cleanup ──────────────────────────────────────────────────
	// Cancel the runner context → triggers flushOnShutdown → one final store.Save.
	cancel()
	if runErr := <-runnerDone; runErr != nil && !errors.Is(runErr, context.Canceled) {
		formatStoreSaveError(cmd.ErrOrStderr(), "tui", storePath, runErr)
		return runErr
	}
	return nil
}
