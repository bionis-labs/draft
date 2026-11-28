package config_test

import (
	"log/slog"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bionis-labs/draft/config"
)

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestLoad_DefaultsToTheDotDraftFolderInHomeAndInfoLevel(t *testing.T) {
	cfg, err := config.Load(env(map[string]string{"HOME": "/home/user"}))

	require.NoError(t, err)
	require.Equal(t, filepath.Join("/home/user", ".draft"), cfg.Root)
	require.Equal(t, slog.LevelInfo, cfg.LogLevel)
	require.Equal(t, filepath.Join("/home/user", ".draft", "logs"), cfg.LogsDir())
}

func TestLoad_UsesUserprofileWhenThereIsNoHome(t *testing.T) {
	cfg, err := config.Load(env(map[string]string{"USERPROFILE": "/Users/win"}))

	require.NoError(t, err)
	require.Equal(t, filepath.Join("/Users/win", ".draft"), cfg.Root)
}

func TestLoad_TheRootOverrideWinsAndIsCleaned(t *testing.T) {
	cfg, err := config.Load(env(map[string]string{"HOME": "/home/user", "DRAFT_ROOT": "/tmp/draft-test/", "DRAFT_LOG_LEVEL": "debug"}))

	require.NoError(t, err)
	require.Equal(t, filepath.Clean("/tmp/draft-test"), cfg.Root)
	require.Equal(t, slog.LevelDebug, cfg.LogLevel)
}

func TestLoad_ReportsEveryProblemAtOnce(t *testing.T) {
	_, err := config.Load(env(map[string]string{"DRAFT_LOG_LEVEL": "loud", "DRAFT_ROOT": "relative/dir"}))

	require.ErrorContains(t, err, "DRAFT_LOG_LEVEL")
	require.ErrorContains(t, err, "DRAFT_ROOT")
}

func TestLoad_FailsClosedWithNoPlaceForTheNotebook(t *testing.T) {
	_, err := config.Load(env(nil))

	require.ErrorContains(t, err, "no place for the notebook")
}
