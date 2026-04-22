package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var completionCmd = &cobra.Command{
	Use:           "completion",
	Short:         "Generate shell completion scripts",
	SilenceErrors: true,
	SilenceUsage:  true,
	Long: `Write shell completion scripts for todo to stdout. Evaluate or redirect as shown below.

PowerShell (primary on Windows) — load for the current session:
  Invoke-Expression (todo completion powershell | Out-String)

Full setup, persistence to $PROFILE, and cmd.exe notes: see README.md.`,
}

var completionPowerShellCmd = &cobra.Command{
	Use:   "powershell",
	Short: "Generate PowerShell completion script",
	Long: `Prints a PowerShell script that registers tab completion for the todo executable.
Typical one-shot load in the current session:
  Invoke-Expression (todo completion powershell | Out-String)

The script is generated from the same command tree as todo --help (subcommands and flags).`,
	Args:          cobra.NoArgs,
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := rootCmd.GenPowerShellCompletion(cmd.OutOrStdout()); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "completion powershell: %v\n", err)
			return err
		}
		return nil
	},
}

func init() {
	completionCmd.AddCommand(completionPowerShellCmd)
	rootCmd.AddCommand(completionCmd)
}
