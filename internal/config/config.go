// Package config loads and validates TOML configuration for the todo CLI.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/viper"
)

// Config holds operational settings loaded from TOML (snake_case keys).
type Config struct {
	Storage struct {
		Path string `mapstructure:"path"`
	} `mapstructure:"storage"`
	AutosaveIntervalSeconds int `mapstructure:"autosave_interval_seconds"`
}

// LoadOptions configures [Load].
type LoadOptions struct {
	ConfigPath string
}

// DefaultConfigPath returns the default path: UserConfigDir()/todo/config.toml.
func DefaultConfigPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	p := filepath.Join(dir, "todo", "config.toml")
	if err := ValidateConfigPath(p); err != nil {
		return "", err
	}
	return p, nil
}

// ValidateConfigPath validates a filesystem path for the TOML config file (must be absolute, NFR-S2).
func ValidateConfigPath(p string) error {
	return validateAbsolutePath(p)
}

// ValidateStoragePath validates storage.path (task store file path).
func ValidateStoragePath(raw string) error {
	return validateAbsolutePath(strings.TrimSpace(raw))
}

func validateAbsolutePath(p string) error {
	s := strings.TrimSpace(p)
	if s == "" {
		return errors.New("path is empty")
	}
	if hasUnsafeDotDot(s) {
		return errors.New("path must not contain '..'")
	}
	clean := filepath.Clean(s)
	if strings.Contains(clean, "..") {
		return errors.New("path must not contain '..'")
	}
	if !filepath.IsAbs(clean) {
		return errors.New("path must be absolute")
	}
	if runtime.GOOS == "windows" {
		vol := filepath.VolumeName(clean)
		rest := strings.TrimPrefix(clean, vol)
		rest = strings.TrimRight(rest, `\`)
		if rest == "" || rest == "." {
			return errors.New("path must include a file component")
		}
	}
	base := filepath.Base(clean)
	if base == "." || base == "/" || base == "" {
		return errors.New("path must include a file component")
	}
	return nil
}

func hasUnsafeDotDot(s string) bool {
	t := strings.TrimSpace(s)
	if strings.HasPrefix(t, "..") {
		return true
	}
	return strings.Contains(s, `\..`) || strings.Contains(s, `/..`)
}

// Validate checks decoded values (storage.path, autosave interval).
func (c *Config) Validate() error {
	if err := ValidateStoragePath(c.Storage.Path); err != nil {
		return fmt.Errorf("storage.path: %w", err)
	}
	if c.AutosaveIntervalSeconds < 0 {
		return errors.New("autosave_interval_seconds must not be negative")
	}
	return nil
}

// Load reads and validates the TOML config file at opts.ConfigPath.
func Load(opts LoadOptions) (*Config, error) {
	if strings.TrimSpace(opts.ConfigPath) == "" {
		return nil, errors.New("config path is required")
	}
	if err := ValidateConfigPath(opts.ConfigPath); err != nil {
		return nil, fmt.Errorf("invalid config file path: %w", err)
	}
	v := viper.New()
	v.SetConfigFile(opts.ConfigPath)
	v.SetConfigType("toml")
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config %s: %w", opts.ConfigPath, err)
	}
	var c Config
	if err := v.Unmarshal(&c); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return &c, nil
}
