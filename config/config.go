package config

import (
	"cmp"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
)

const rootFolder = ".draft"

type Config struct {
	LogLevel slog.Level
	Root     string
}

func (c Config) LogsDir() string { return filepath.Join(c.Root, "logs") }

func Load(getenv func(string) string) (Config, error) {
	var errs []error
	cfg := Config{}

	if err := cfg.LogLevel.UnmarshalText([]byte(cmp.Or(getenv("DRAFT_LOG_LEVEL"), "info"))); err != nil {
		errs = append(errs, fmt.Errorf("DRAFT_LOG_LEVEL: %w", err))
	}

	root, err := resolveRoot(getenv)
	if err != nil {
		errs = append(errs, err)
	}
	cfg.Root = root

	return cfg, errors.Join(errs...)
}

func resolveRoot(getenv func(string) string) (string, error) {
	if root := getenv("DRAFT_ROOT"); root != "" {
		if !filepath.IsAbs(root) {
			return "", fmt.Errorf("DRAFT_ROOT: %q is not an absolute path", root)
		}
		return filepath.Clean(root), nil
	}
	home := cmp.Or(getenv("HOME"), getenv("USERPROFILE"))
	if home == "" {
		return "", errors.New("DRAFT_ROOT is not set and neither HOME nor USERPROFILE is, so there is no place for the notebook")
	}
	return filepath.Join(home, rootFolder), nil
}
