package desktop_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/bionis-labs/draft/domain"
	"github.com/bionis-labs/draft/drivers/desktop"
	"github.com/bionis-labs/draft/drivers/filestore"
	"github.com/bionis-labs/draft/drivers/memory"
	"github.com/bionis-labs/draft/usecases/capture"
	"github.com/bionis-labs/draft/usecases/files"
	"github.com/bionis-labs/draft/usecases/notebook"
	"github.com/bionis-labs/draft/usecases/settings"
	"github.com/bionis-labs/draft/usecases/themes"
	"github.com/bionis-labs/draft/usecases/transform"
	"github.com/bionis-labs/draft/usecases/trash"
)

type countingIDs struct{ next int }

func (c *countingIDs) NewID() string {
	c.next++
	return fmt.Sprintf("page-%d", c.next)
}

type unreadableDisk struct{}

func (unreadableDisk) Read(context.Context, domain.FilePath) (domain.Body, error) {
	return domain.Body{}, domain.ErrNotFound
}

type brokenStore struct {
	*memory.Store
	saveErr error
}

func (b brokenStore) Save(ctx context.Context, page domain.Page) error {
	if b.saveErr != nil {
		return b.saveErr
	}
	return b.Store.Save(ctx, page)
}

type notebookStore interface {
	capture.Pages
	notebook.Pages
	files.Pages
	trash.Pages
	settings.Preferences
}

func newPages(store notebookStore, logs *bytes.Buffer) *desktop.Pages {
	ids := &countingIDs{}
	var disk files.Disk = unreadableDisk{}
	if readable, ok := store.(files.Disk); ok {
		disk = readable
	}
	return desktop.NewPages(desktop.Options{
		Capture:   capture.New(store, ids),
		Notebook:  notebook.New(store),
		Trash:     trash.New(store, func() time.Time { return time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC) }),
		Files:     files.New(store, disk, ids),
		Settings:  settings.New(store, &fakeLogin{}),
		Transform: transform.New(ids, func() time.Time { return time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC) }),
		Logger:    slog.New(slog.NewTextHandler(logs, nil)),
	})
}

func TestPages_ANewPageTakesItsFirstLineAsTitleAndAppearsInTheList(t *testing.T) {
	pages := newPages(memory.NewStore(), &bytes.Buffer{})

	created, err := pages.NewPage(t.Context())
	require.NoError(t, err)
	edited, err := pages.Edit(t.Context(), created.ID, "Tomar notas\nsecond line")
	require.NoError(t, err)
	listed, err := pages.List(t.Context())

	require.NoError(t, err)
	require.Equal(t, "Tomar notas\nsecond line", edited.Body)
	require.Equal(t, []desktop.Summary{{ID: created.ID, Title: edited.Title, Syntax: "plain", Preview: "Tomar notas\nsecond line"}}, listed)
	require.NotEmpty(t, edited.Title)
}

func TestPages_AnEmptyNotebookListsAnEmptySliceNotNull(t *testing.T) {
	pages := newPages(memory.NewStore(), &bytes.Buffer{})

	listed, err := pages.List(t.Context())

	require.NoError(t, err)
	require.NotNil(t, listed)
	require.Empty(t, listed)
}

func TestPages_PinAndUnpinFlipTheMarker(t *testing.T) {
	pages := newPages(memory.NewStore(), &bytes.Buffer{})
	created, err := pages.NewPage(t.Context())
	require.NoError(t, err)

	pinned, err := pages.Pin(t.Context(), created.ID)
	require.NoError(t, err)
	unpinned, err := pages.Unpin(t.Context(), created.ID)
	require.NoError(t, err)

	require.True(t, pinned.Pinned)
	require.False(t, unpinned.Pinned)
}

func TestPages_DestroyMovesAPageToTheDestroyedListAndRestoreBringsItBack(t *testing.T) {
	pages := newPages(memory.NewStore(), &bytes.Buffer{})
	created, err := pages.NewPage(t.Context())
	require.NoError(t, err)

	require.NoError(t, pages.Destroy(t.Context(), created.ID))
	listed, err := pages.List(t.Context())
	require.NoError(t, err)
	destroyed, err := pages.Destroyed(t.Context())
	require.NoError(t, err)

	require.Empty(t, listed)
	require.Len(t, destroyed, 1)
	require.Equal(t, created.ID, destroyed[0].ID)
	require.Positive(t, destroyed[0].DaysLeft)

	require.NoError(t, pages.Restore(t.Context(), created.ID))
	restored, err := pages.List(t.Context())
	require.NoError(t, err)
	require.Len(t, restored, 1)
}

func TestPages_SetLookStoresTheLookAndClearsItWhenEmpty(t *testing.T) {
	pages := newPages(memory.NewStore(), &bytes.Buffer{})
	created, err := pages.NewPage(t.Context())
	require.NoError(t, err)

	cyber, err := pages.SetLook(t.Context(), created.ID, "cyber")
	require.NoError(t, err)
	cleared, err := pages.SetLook(t.Context(), created.ID, "")
	require.NoError(t, err)

	require.Equal(t, "cyber", cyber.Look)
	require.Empty(t, cleared.Look)
}

func TestPages_FailuresReadAsShortMessagesForThePerson(t *testing.T) {
	pages := newPages(memory.NewStore(), &bytes.Buffer{})
	created, err := pages.NewPage(t.Context())
	require.NoError(t, err)

	_, missing := pages.Edit(t.Context(), "no-such-page", "x")
	_, badID := pages.Edit(t.Context(), "Not A Valid ID", "x")
	_, badLook := pages.SetLook(t.Context(), created.ID, "not a look")
	_, badBody := pages.Edit(t.Context(), created.ID, "has a \x00 nul")
	_, badPath := pages.OpenFile(t.Context(), "relative/file.txt")

	require.EqualError(t, missing, "That page no longer exists.")
	require.EqualError(t, badID, "The page id may only hold lowercase letters, digits and dashes.")
	require.EqualError(t, badLook, "The look is not a name of lowercase letters, digits and hyphens.")
	require.EqualError(t, badBody, "The body contains a NUL byte.")
	require.EqualError(t, badPath, "The file path is not absolute.")
}

func TestPages_AConflictReadsAsATryAgainMessage(t *testing.T) {
	store := brokenStore{Store: memory.NewStore(), saveErr: fmt.Errorf("save: %w", domain.ErrConflict)}
	pages := newPages(store, &bytes.Buffer{})

	_, err := pages.NewPage(t.Context())

	require.EqualError(t, err, "That page changed somewhere else. Try again.")
}

func TestPages_UnexpectedFailuresAreLoggedAndReturnedAsAGenericMessageWithoutTheBody(t *testing.T) {
	store := brokenStore{Store: memory.NewStore()}
	logs := &bytes.Buffer{}
	pages := newPages(store, logs)
	created, err := pages.NewPage(t.Context())
	require.NoError(t, err)
	store.saveErr = errors.New("disk is full")
	broken := newPages(store, logs)

	_, err = broken.Edit(t.Context(), created.ID, "private words")

	require.EqualError(t, err, "Something went wrong. Your pages are untouched.")
	require.Contains(t, logs.String(), "error=")
	require.Contains(t, logs.String(), "disk is full")
	require.NotContains(t, logs.String(), "private words")
}

func TestSlabBounds(t *testing.T) {
	tests := []struct {
		name string
		work application.Rect
		want application.Rect
	}{
		{
			name: "attaches to the right edge below the menu bar at full height",
			work: application.Rect{X: 0, Y: 38, Width: 1512, Height: 900},
			want: application.Rect{X: 1132, Y: 38, Width: 380, Height: 900},
		},
		{
			name: "respects a work area that starts left of the origin",
			work: application.Rect{X: -1920, Y: 25, Width: 1920, Height: 1055},
			want: application.Rect{X: -380, Y: 25, Width: 380, Height: 1055},
		},
		{
			name: "never grows wider than a narrow work area",
			work: application.Rect{X: 10, Y: 0, Width: 300, Height: 600},
			want: application.Rect{X: 10, Y: 0, Width: 300, Height: 600},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, desktop.SlabBounds(tc.work))
		})
	}
}

func TestPages_ReadReturnsTheSavedTextOfAnEarlierSession(t *testing.T) {
	store := memory.NewStore()
	first := newPages(store, &bytes.Buffer{})
	created, err := first.NewPage(t.Context())
	require.NoError(t, err)
	_, err = first.Edit(t.Context(), created.ID, "ayer\nlo que anoté")
	require.NoError(t, err)

	later := newPages(store, &bytes.Buffer{})
	page, err := later.Read(t.Context(), created.ID)

	require.NoError(t, err)
	require.Equal(t, "ayer\nlo que anoté", page.Body)
	require.Equal(t, "ayer", page.Title)
}

func TestPages_ReadOfAMissingPageReadsAsAShortMessage(t *testing.T) {
	pages := newPages(memory.NewStore(), &bytes.Buffer{})

	_, err := pages.Read(t.Context(), "missing")

	require.Error(t, err)
	require.NotContains(t, err.Error(), "missing:")
}

func TestCenterBounds(t *testing.T) {
	tests := []struct {
		name string
		work application.Rect
		want application.Rect
	}{
		{
			name: "sits in the middle of the work area",
			work: application.Rect{X: 0, Y: 38, Width: 1512, Height: 900},
			want: application.Rect{X: 436, Y: 218, Width: 640, Height: 540},
		},
		{
			name: "follows a work area that starts left of the origin",
			work: application.Rect{X: -1920, Y: 25, Width: 1920, Height: 1055},
			want: application.Rect{X: -1344, Y: 236, Width: 768, Height: 633},
		},
		{
			name: "stops growing on a very large screen",
			work: application.Rect{X: 0, Y: 0, Width: 3000, Height: 1600},
			want: application.Rect{X: 1060, Y: 420, Width: 880, Height: 760},
		},
		{
			name: "never grows past a small work area",
			work: application.Rect{X: 10, Y: 20, Width: 400, Height: 300},
			want: application.Rect{X: 10, Y: 20, Width: 400, Height: 300},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, desktop.CenterBounds(tc.work))
		})
	}
}

func TestBoundsFor_ChoosesThePlacement(t *testing.T) {
	work := application.Rect{Width: 1512, Height: 900}

	require.Equal(t, desktop.CenterBounds(work), desktop.BoundsFor(desktop.Center, work))
	require.Equal(t, desktop.SlabBounds(work), desktop.BoundsFor(desktop.Slab, work))
}

func TestPages_TheDefaultLookStartsObsidianAndTakesAChoice(t *testing.T) {
	pages := newPages(memory.NewStore(), &bytes.Buffer{})

	initial, err := pages.DefaultLook(t.Context())
	require.NoError(t, err)
	require.Equal(t, "obsidian", initial)

	saved, err := pages.SetDefaultLook(t.Context(), "paper")
	require.NoError(t, err)
	require.Equal(t, "paper", saved)

	_, err = pages.SetDefaultLook(t.Context(), "not a look")
	require.Error(t, err)
	require.Contains(t, err.Error(), "look")
}

func TestPages_FormatsRunThroughTheBindingAndReadAsShortMessagesWhenTheyFail(t *testing.T) {
	pages := newPages(memory.NewStore(), &bytes.Buffer{})

	require.NotEmpty(t, pages.Formats(t.Context()))

	result, err := pages.RunFormat(t.Context(), "sort-lines", "b\na\n")
	require.NoError(t, err)
	require.Equal(t, "a\nb\n", result.Text)

	_, err = pages.RunFormat(t.Context(), "format-json", "{")
	require.Error(t, err)
	require.Contains(t, err.Error(), "JSON")
}

func TestPages_DetectLanguageSetSyntaxFindAndDuplicate(t *testing.T) {
	pages := newPages(memory.NewStore(), &bytes.Buffer{})
	created, err := pages.NewPage(t.Context())
	require.NoError(t, err)
	edited, err := pages.Edit(t.Context(), created.ID, "{\"id\": 1}")
	require.NoError(t, err)

	require.Equal(t, "json", pages.DetectLanguage(t.Context(), "", edited.Body))

	summary, err := pages.SetSyntax(t.Context(), created.ID, "code")
	require.NoError(t, err)
	require.Equal(t, "code", summary.Syntax)

	found, err := pages.Find(t.Context(), "id")
	require.NoError(t, err)
	require.Len(t, found, 1)
	require.Equal(t, "{\"id\": 1}", found[0].Preview)

	copied, err := pages.Duplicate(t.Context(), created.ID)
	require.NoError(t, err)
	require.NotEqual(t, created.ID, copied.ID)
	require.Equal(t, "code", copied.Syntax)
}

func TestPages_AFilePageReportsItsLinkAndCanTakeTheDiskOrOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.go")
	require.NoError(t, os.WriteFile(path, []byte("one\n"), 0o644))
	store, err := filestore.Open(t.TempDir())
	require.NoError(t, err)
	pages := newPages(store, &bytes.Buffer{})
	opened, err := pages.OpenFile(t.Context(), path)
	require.NoError(t, err)
	require.Equal(t, "linked", opened.Link)

	require.NoError(t, os.WriteFile(path, []byte("elsewhere\n"), 0o644))
	changed, err := pages.Read(t.Context(), opened.ID)
	require.NoError(t, err)
	require.Equal(t, "changed", changed.Link)

	taken, err := pages.TakeDisk(t.Context(), opened.ID)
	require.NoError(t, err)
	require.Equal(t, "elsewhere\n", taken.Body)

	require.NoError(t, os.Remove(path))
	gone, err := pages.Read(t.Context(), opened.ID)
	require.NoError(t, err)
	require.Equal(t, "gone", gone.Link)

	written, err := pages.Overwrite(t.Context(), opened.ID, "back\n")
	require.NoError(t, err)
	require.Equal(t, "linked", written.Link)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "back\n", string(data))
}

func TestPages_AFilePagesEditsStayUnsavedUntilSaveFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.go")
	require.NoError(t, os.WriteFile(path, []byte("one\n"), 0o644))
	store, err := filestore.Open(t.TempDir())
	require.NoError(t, err)
	pages := newPages(store, &bytes.Buffer{})
	opened, err := pages.OpenFile(t.Context(), path)
	require.NoError(t, err)
	require.False(t, opened.Unsaved)

	edited, err := pages.Edit(t.Context(), opened.ID, "two\n")
	require.NoError(t, err)
	require.True(t, edited.Unsaved)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "one\n", string(data))

	saved, err := pages.SaveFile(t.Context(), opened.ID, "two\n")
	require.NoError(t, err)
	require.False(t, saved.Unsaved)
	data, err = os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "two\n", string(data))
}

func TestEvery_RunsTheTaskOnEveryTickUntilTheContextEnds(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	ran := make(chan struct{}, 8)
	done := make(chan struct{})

	go func() {
		desktop.Every(ctx, 5*time.Millisecond, func() { ran <- struct{}{} })
		close(done)
	}()
	<-ran
	<-ran
	stop()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("repeat did not stop")
	}
}

func TestPages_MovePageReordersTheListAndKeepsPinnedPagesOnTop(t *testing.T) {
	pages := newPages(memory.NewStore(), &bytes.Buffer{})
	first, err := pages.NewPage(t.Context())
	require.NoError(t, err)
	second, err := pages.NewPage(t.Context())
	require.NoError(t, err)
	third, err := pages.NewPage(t.Context())
	require.NoError(t, err)

	moved, err := pages.MovePage(t.Context(), third.ID, -1)

	require.NoError(t, err)
	require.Equal(t, []string{first.ID, third.ID, second.ID}, []string{moved[0].ID, moved[1].ID, moved[2].ID})
	_, missing := pages.MovePage(t.Context(), "no-such-page", 1)
	require.EqualError(t, missing, "That page no longer exists.")
}

type noThemes struct{}

func (noThemes) List(context.Context) ([]domain.Theme, []themes.Problem, error) {
	theme, err := domain.NewTheme(domain.ThemeSpec{ID: "zinc", Name: "Zinc", Colors: map[string]string{"bg": "#101010"}})
	return []domain.Theme{theme}, []themes.Problem{{File: "bad.json", Reason: "colors.bg is not a #rrggbb color"}}, err
}

func TestPages_ThemesListsWhatTheSourceHoldsAndWhatItCouldNotRead(t *testing.T) {
	pages := desktop.NewPages(desktop.Options{Themes: themes.New(noThemes{}), Logger: slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))})

	list, err := pages.Themes(t.Context())

	require.NoError(t, err)
	require.Equal(t, []desktop.Theme{{ID: "zinc", Name: "Zinc", Base: "obsidian", Colors: map[string]string{"bg": "#101010"}}}, list.Themes)
	require.Equal(t, []desktop.ThemeProblem{{File: "bad.json", Reason: "colors.bg is not a #rrggbb color"}}, list.Problems)
}

type fakeLogin struct{ on bool }

func (f *fakeLogin) Enabled(context.Context) (bool, error) { return f.on, nil }

func (f *fakeLogin) Set(_ context.Context, on bool) error {
	f.on = on
	return nil
}

func TestPages_SummonShortcutsStartAtTheDefaultsAndChangeOneAtATime(t *testing.T) {
	pages := newPages(memory.NewStore(), &bytes.Buffer{})

	start, err := pages.SummonShortcuts(t.Context())
	require.NoError(t, err)
	require.Equal(t, desktop.Summon{Center: "Alt+D", Slab: "Alt+Shift+D"}, start)

	changed, err := pages.SetSummonShortcut(t.Context(), "center", "cmd+shift+space")
	require.NoError(t, err)
	require.Equal(t, desktop.Summon{Center: "Cmd+Shift+Space", Slab: "Alt+Shift+D"}, changed)

	_, bad := pages.SetSummonShortcut(t.Context(), "center", "D")
	require.EqualError(t, bad, "The shortcut needs Cmd, Ctrl or Alt as well, or it would fire while you type.")

	reset, err := pages.ResetSummonShortcuts(t.Context())
	require.NoError(t, err)
	require.Equal(t, start, reset)
}

func TestPages_LaunchAtLoginReadsAndSetsTheLauncher(t *testing.T) {
	pages := newPages(memory.NewStore(), &bytes.Buffer{})

	off, err := pages.LaunchAtLogin(t.Context())
	require.NoError(t, err)
	require.False(t, off)
	on, err := pages.SetLaunchAtLogin(t.Context(), true)
	require.NoError(t, err)
	require.True(t, on)
	read, err := pages.LaunchAtLogin(t.Context())
	require.NoError(t, err)
	require.True(t, read)
}
