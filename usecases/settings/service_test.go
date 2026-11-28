package settings_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bionis-labs/draft/domain"
	"github.com/bionis-labs/draft/usecases/settings"
)

type fakePrefs struct {
	look    domain.Look
	center  domain.Shortcut
	slab    domain.Shortcut
	readErr error
	saveErr error
}

func (f *fakePrefs) SummonShortcuts(context.Context) (domain.Shortcut, domain.Shortcut, error) {
	if f.readErr != nil {
		return domain.Shortcut{}, domain.Shortcut{}, f.readErr
	}
	if f.center.IsZero() {
		return domain.Shortcut{}, domain.Shortcut{}, domain.ErrNotFound
	}
	return f.center, f.slab, nil
}

func (f *fakePrefs) SetSummonShortcuts(_ context.Context, center, slab domain.Shortcut) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.center, f.slab = center, slab
	return nil
}

type fakeAutostart struct {
	on  bool
	err error
}

func (f *fakeAutostart) Enabled(context.Context) (bool, error) { return f.on, f.err }

func (f *fakeAutostart) Set(_ context.Context, on bool) error {
	if f.err != nil {
		return f.err
	}
	f.on = on
	return nil
}

func (f *fakePrefs) DefaultLook(context.Context) (domain.Look, error) {
	if f.readErr != nil {
		return domain.Look{}, f.readErr
	}
	if f.look.IsZero() {
		return domain.Look{}, domain.ErrNotFound
	}
	return f.look, nil
}

func (f *fakePrefs) SetDefaultLook(_ context.Context, look domain.Look) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.look = look
	return nil
}

func TestDefaultLook_IsTheInitialLookUntilOneIsChosen(t *testing.T) {
	look, err := settings.New(&fakePrefs{}, nil).DefaultLook(t.Context())

	require.NoError(t, err)
	require.Equal(t, "obsidian", look)
}

func TestSetDefaultLook_SavesItAndReadsBack(t *testing.T) {
	prefs := &fakePrefs{}
	service := settings.New(prefs, nil)

	saved, err := service.SetDefaultLook(t.Context(), " Cyber ")
	require.NoError(t, err)
	require.Equal(t, "cyber", saved)
	require.Equal(t, domain.Cyber, prefs.look)

	read, err := service.DefaultLook(t.Context())
	require.NoError(t, err)
	require.Equal(t, "cyber", read)
}

func TestSetDefaultLook_AnUnknownLookIsInvalidAndNothingChanges(t *testing.T) {
	prefs := &fakePrefs{look: domain.Paper}

	_, err := settings.New(prefs, nil).SetDefaultLook(t.Context(), "not a look")

	require.ErrorIs(t, err, domain.ErrInvalid)
	require.Equal(t, domain.Paper, prefs.look)
}

func TestDefaultLook_AReadFailureIsReportedNotHiddenBehindTheInitialLook(t *testing.T) {
	prefs := &fakePrefs{readErr: errors.New("state unreadable")}

	_, err := settings.New(prefs, nil).DefaultLook(t.Context())

	require.ErrorContains(t, err, "state unreadable")
}

func TestSetDefaultLook_ReportsASaveFailure(t *testing.T) {
	prefs := &fakePrefs{saveErr: errors.New("disk full")}

	_, err := settings.New(prefs, nil).SetDefaultLook(t.Context(), "paper")

	require.ErrorContains(t, err, "disk full")
}

func TestSummonShortcuts_AreTheDefaultsUntilOneIsChosen(t *testing.T) {
	summon, err := settings.New(&fakePrefs{}, nil).SummonShortcuts(t.Context())

	require.NoError(t, err)
	require.Equal(t, settings.Summon{Center: "Alt+D", Slab: "Alt+Shift+D"}, summon)
}

func TestSetSummonShortcut_ChangesOneViewAndKeepsTheOther(t *testing.T) {
	prefs := &fakePrefs{}
	service := settings.New(prefs, nil)

	summon, err := service.SetSummonShortcut(t.Context(), settings.SetShortcutInput{Which: settings.Center, Shortcut: "cmd+shift+space"})

	require.NoError(t, err)
	require.Equal(t, settings.Summon{Center: "Cmd+Shift+Space", Slab: "Alt+Shift+D"}, summon)
	require.Equal(t, "Cmd+Shift+Space", prefs.center.String())
	require.Equal(t, "Alt+Shift+D", prefs.slab.String())
	read, err := service.SummonShortcuts(t.Context())
	require.NoError(t, err)
	require.Equal(t, summon, read)
}

func TestSetSummonShortcut_RefusesABadChordAnUnknownViewAndTheSameChordTwice(t *testing.T) {
	prefs := &fakePrefs{}
	service := settings.New(prefs, nil)

	_, bad := service.SetSummonShortcut(t.Context(), settings.SetShortcutInput{Which: settings.Center, Shortcut: "D"})
	_, view := service.SetSummonShortcut(t.Context(), settings.SetShortcutInput{Which: "left", Shortcut: "Alt+X"})
	_, same := service.SetSummonShortcut(t.Context(), settings.SetShortcutInput{Which: settings.Slab, Shortcut: "alt+d"})

	require.ErrorIs(t, bad, domain.ErrInvalid)
	require.ErrorIs(t, view, domain.ErrInvalid)
	require.ErrorIs(t, same, domain.ErrInvalid)
	require.True(t, prefs.center.IsZero())
}

func TestResetSummonShortcuts_GoesBackToTheDefaults(t *testing.T) {
	service := settings.New(&fakePrefs{}, nil)
	_, err := service.SetSummonShortcut(t.Context(), settings.SetShortcutInput{Which: settings.Center, Shortcut: "Cmd+Shift+Space"})
	require.NoError(t, err)

	summon, err := service.ResetSummonShortcuts(t.Context())

	require.NoError(t, err)
	require.Equal(t, settings.Summon{Center: "Alt+D", Slab: "Alt+Shift+D"}, summon)
}

func TestLaunchAtLogin_ReadsAndSetsThroughThePort(t *testing.T) {
	autostart := &fakeAutostart{}
	service := settings.New(&fakePrefs{}, autostart)

	on, err := service.SetLaunchAtLogin(t.Context(), true)
	require.NoError(t, err)
	require.True(t, on)
	read, err := service.LaunchAtLogin(t.Context())
	require.NoError(t, err)
	require.True(t, read)

	autostart.err = errors.New("no permission")
	_, failed := service.SetLaunchAtLogin(t.Context(), false)
	require.ErrorContains(t, failed, "no permission")
}
