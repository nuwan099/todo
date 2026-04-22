package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/simple-demo-app-for-bmad/todo/internal/config"
	"github.com/simple-demo-app-for-bmad/todo/internal/store"
	"github.com/spf13/cobra"
)

var checkStore bool

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Show resolved configuration after loading and validating the config file",
	Long: `config loads the TOML file using the same path rules as other commands: --config if set,
otherwise the default <UserConfigDir>/todo/config.toml.

On success it prints lines to stdout (implementation truth):
  config_file: <absolute path of the loaded TOML>
  storage.path: <absolute path of the task JSON from [storage]>
  autosave_interval_seconds: <int from file>

With --check-store, the command also loads the JSON when it exists and fails on invalid schema
or corrupt JSON (stderr + non-zero exit).

Use this to confirm paths before running add, list, done, or completed.`,
	Args:          cobra.NoArgs,
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE:          runConfig,
}

func init() {
	configCmd.Flags().BoolVar(&checkStore, "check-store", false, "if set, load the task store file when it exists and fail on invalid schema or corrupt JSON")
}

func runConfig(cmd *cobra.Command, args []string) error {
	path, err := resolveConfigPath(cmd)
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "config: %v\n", err)
		return err
	}
	cfg, err := config.Load(config.LoadOptions{ConfigPath: path})
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "config: %v\n", err)
		return err
	}
	storePath := strings.TrimSpace(cfg.Storage.Path)

	// Per AC #1 (FR15): when --check-store is set, run the store check BEFORE emitting
	// any stdout for this invocation so a failed check never produces stdout-then-stderr
	// output that could be misread as success.
	if checkStore {
		if storePath == "" {
			formatStoreLoadError(cmd.ErrOrStderr(), "config", "", store.ErrEmptyStorePath)
			return store.ErrEmptyStorePath
		}
		if _, err := os.Stat(storePath); err != nil {
			if !os.IsNotExist(err) {
				formatStoreLoadError(cmd.ErrOrStderr(), "config", storePath, err)
				return err
			}
			// Missing file — legitimately empty per FR15; same semantics as store.Load on missing file.
		} else if _, err := store.Load(storePath); err != nil {
			formatStoreLoadError(cmd.ErrOrStderr(), "config", storePath, err)
			return err
		}
	}

	fmt.Fprintf(cmd.OutOrStdout(), "config_file: %s\n", path)
	fmt.Fprintf(cmd.OutOrStdout(), "storage.path: %s\n", storePath)
	fmt.Fprintf(cmd.OutOrStdout(), "autosave_interval_seconds: %d\n", cfg.AutosaveIntervalSeconds)
	return nil
}

func resolveConfigPath(cmd *cobra.Command) (string, error) {
	pf := cmd.Root().PersistentFlags()
	if pf.Changed("config") {
		p, err := pf.GetString("config")
		if err != nil {
			return "", err
		}
		p = strings.TrimSpace(p)
		if p == "" {
			return "", fmt.Errorf("empty --config")
		}
		return filepath.Clean(p), nil
	}
	return config.DefaultConfigPath()
}
