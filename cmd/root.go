package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Version is the application version (single source of truth for CLI output).
var Version = "0.1.0-dev"

// configFile is the optional path to the TOML config (persistent root flag).
var configFile string

var rootCmd = &cobra.Command{
	Use:     "todo",
	Short:   "Local task list CLI (MVP)",
	Long: `todo is a personal task list CLI. Tasks are stored in a JSON file on disk.

Commands:
  add         Create a new task with a description and a deadline
  list        Show tasks — all by default; use -i, -c, or -o to filter
  done        Mark a task completed
  delete      Remove a task
  completed   Show completed tasks only
  serve       Start the HTTP REST API server (and embedded web UI)
  tui         Open the interactive full-screen task browser
  purge       Delete every task (asks for confirmation; use --force to skip)
  watch       Keep running and autosave changes in the background
  config      Show the resolved config file and storage paths
  version     Show the application version
  completion  Generate shell tab-completion scripts

Configuration:
  Default config: %AppData%\todo\config.toml
  Override:       todo --config C:\path\to\config.toml <command>
  Run "todo config" to see the resolved file and storage paths.

Only one todo process can hold the store lock at a time.
If two commands run simultaneously, the second exits immediately with a lock conflict error.

Results print to stdout; errors print to stderr.
Exit code 0 means success; non-zero means something went wrong.

For PowerShell tab completion, run: todo completion powershell`,
	Version: Version,
	Run: func(cmd *cobra.Command, args []string) {
		if err := cmd.Usage(); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "%v\n", err)
			os.Exit(1)
		}
	},
}

// Execute runs the root command (entry point from main).
// Subcommands use SilenceErrors so user-facing lines are written in RunE via ErrOrStderr
// before returning; Cobra still surfaces parse/usage failures on stderr when appropriate.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&configFile, "config", "", `path to TOML config file (default: UserConfigDir()/todo/config.toml)`)
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(configCmd)
}
