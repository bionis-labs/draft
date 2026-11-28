package autostart_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bionis-labs/draft/domain"
	"github.com/bionis-labs/draft/drivers/autostart"
)

func TestLauncher_OnAMacItWritesALaunchAgentThatRunsTheAppAtLogin(t *testing.T) {
	home := t.TempDir()
	launcher := autostart.New(home, "/Apps/Draft & Co/draft", "darwin")
	off, err := launcher.Enabled(t.Context())
	require.NoError(t, err)
	require.False(t, off)

	require.NoError(t, launcher.Set(t.Context(), true))

	data, err := os.ReadFile(filepath.Join(home, "Library", "LaunchAgents", "com.bionislabs.draft.plist"))
	require.NoError(t, err)
	require.Contains(t, string(data), "<string>/Apps/Draft &amp; Co/draft</string>")
	require.Contains(t, string(data), "<key>RunAtLoad</key>\n\t<true/>")
	on, err := launcher.Enabled(t.Context())
	require.NoError(t, err)
	require.True(t, on)

	require.NoError(t, launcher.Set(t.Context(), false))
	require.NoError(t, launcher.Set(t.Context(), false))
	off, err = launcher.Enabled(t.Context())
	require.NoError(t, err)
	require.False(t, off)
}

func TestLauncher_AMovedAppReadsAsOffSoTurningItOnPointsAtTheNewPlace(t *testing.T) {
	home := t.TempDir()
	require.NoError(t, autostart.New(home, "/old/draft", "darwin").Set(t.Context(), true))
	moved := autostart.New(home, "/new/draft", "darwin")

	on, err := moved.Enabled(t.Context())
	require.NoError(t, err)
	require.False(t, on)
	require.NoError(t, moved.Set(t.Context(), true))
	on, err = moved.Enabled(t.Context())
	require.NoError(t, err)
	require.True(t, on)
}

func TestLauncher_OnLinuxItWritesAnAutostartEntry(t *testing.T) {
	home := t.TempDir()
	launcher := autostart.New(home, "/opt/draft/draft", "linux")

	require.NoError(t, launcher.Set(t.Context(), true))

	data, err := os.ReadFile(filepath.Join(home, ".config", "autostart", "draft.desktop"))
	require.NoError(t, err)
	require.Contains(t, string(data), `Exec="/opt/draft/draft"`)
}

func TestLauncher_AnUnsupportedSystemSaysSoWhenAskedToTurnOn(t *testing.T) {
	launcher := autostart.New(t.TempDir(), "draft.exe", "windows")

	on, err := launcher.Enabled(t.Context())
	require.NoError(t, err)
	require.False(t, on)
	require.NoError(t, launcher.Set(t.Context(), false))
	require.ErrorIs(t, launcher.Set(t.Context(), true), domain.ErrInvalid)
}
