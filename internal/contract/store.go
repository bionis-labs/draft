package contract

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bionis-labs/draft/domain"
)

type Store interface {
	List(ctx context.Context) ([]domain.Page, error)
	Get(ctx context.Context, id domain.PageID) (domain.Page, error)
	Save(ctx context.Context, page domain.Page) error
	Trash(ctx context.Context, id domain.PageID, at time.Time) error
	Trashed(ctx context.Context) ([]domain.TrashedPage, error)
	Restore(ctx context.Context, id domain.PageID) error
	Purge(ctx context.Context, id domain.PageID) error
	DefaultLook(ctx context.Context) (domain.Look, error)
	SetDefaultLook(ctx context.Context, look domain.Look) error
	SummonShortcuts(ctx context.Context) (center, slab domain.Shortcut, err error)
	SetSummonShortcuts(ctx context.Context, center, slab domain.Shortcut) error
	TakeDisk(ctx context.Context, id domain.PageID) (domain.Page, error)
	Overwrite(ctx context.Context, page domain.Page) error
	Commit(ctx context.Context, page domain.Page) error
	Reorder(ctx context.Context, order []domain.PageID) error
}

var destroyedAt = time.Date(2026, 11, 26, 22, 0, 0, 0, time.UTC)

func Run(t *testing.T, factory func(t *testing.T) Store) {
	t.Helper()
	scenarios := map[string]func(*testing.T, Store){
		"SaveThenGetRoundTripsBodyPinAndLook":               saveThenGet,
		"GetOfAnUnknownPageIsNotFound":                      getUnknown,
		"ListKeepsCreationOrderAcrossResaves":               listOrder,
		"AFilePageRoundTripsItsPathAndBody":                 filePage,
		"ReorderingChangesTheListOrderAndNeedsTheSamePages": reorder,
		"AFilePageInSyncReportsItselfLinked":                filePageLinked,
		"TakingTheDiskOrOverwritingNeedsAFilePage":          fileOnlyOperations,
		"TrashHidesThePageAndRestoreBringsItBackLast":       trashAndRestore,
		"TrashedListsOldestFirstWithTheTimeItWasSet":        trashedOrder,
		"PurgeForgetsADestroyedPageForGood":                 purge,
		"TrashRestoreAndPurgeOfAnUnknownPageAreNotFound":    unknownTrashOperations,
		"ASavedPageThatIsInTheTrashConflicts":               saveWhileTrashed,
		"AFilePageKeepsItsPathThroughTheTrash":              filePageThroughTrash,
		"ASyntaxChoiceSurvivesTheStore":                     syntaxRoundTrip,
		"TheDefaultLookIsNotFoundUntilItIsSet":              defaultLookUnset,
		"TheDefaultLookRoundTripsAndLeavesPagesAlone":       defaultLookRoundTrip,
		"SummonShortcutsAreNotFoundUntilSetThenRoundTrip":   summonShortcuts,
	}
	for name, scenario := range scenarios {
		t.Run(name, func(t *testing.T) { scenario(t, factory(t)) })
	}
}

func id(t *testing.T, raw string) domain.PageID {
	t.Helper()
	parsed, err := domain.ParsePageID(raw)
	require.NoError(t, err)
	return parsed
}

func note(t *testing.T, raw, text string) domain.Page {
	t.Helper()
	body, err := domain.ParseBody(text)
	require.NoError(t, err)
	return domain.NewNote(id(t, raw)).Edit(body)
}

func ids(pages []domain.Page) []string {
	out := make([]string, 0, len(pages))
	for _, p := range pages {
		out = append(out, p.ID().String())
	}
	return out
}

func saveThenGet(t *testing.T, store Store) {
	page := note(t, "a", "hola\nhello").Pin().WithLook(domain.Obsidian)
	require.NoError(t, store.Save(t.Context(), page))

	got, err := store.Get(t.Context(), id(t, "a"))

	require.NoError(t, err)
	require.Equal(t, "hola\nhello", got.Body().String())
	require.True(t, got.IsPinned())
	look, overridden := got.LookOverride()
	require.True(t, overridden)
	require.Equal(t, domain.Obsidian, look)
	require.False(t, got.IsFile())
}

func getUnknown(t *testing.T, store Store) {
	_, err := store.Get(t.Context(), id(t, "missing"))

	require.ErrorIs(t, err, domain.ErrNotFound)
}

func listOrder(t *testing.T, store Store) {
	require.NoError(t, store.Save(t.Context(), note(t, "a", "1")))
	require.NoError(t, store.Save(t.Context(), note(t, "b", "2")))
	require.NoError(t, store.Save(t.Context(), note(t, "c", "3")))
	require.NoError(t, store.Save(t.Context(), note(t, "a", "1 edited")))

	pages, err := store.List(t.Context())

	require.NoError(t, err)
	require.Equal(t, []string{"a", "b", "c"}, ids(pages))
	require.Equal(t, "1 edited", pages[0].Body().String())
}

func filePage(t *testing.T, store Store) {
	path, err := domain.ParseFilePath(filepath.Join(t.TempDir(), "app.go"))
	require.NoError(t, err)
	body, err := domain.ParseBody("package main\n")
	require.NoError(t, err)
	require.NoError(t, store.Save(t.Context(), domain.NewFilePage(id(t, "f"), path, body).Pin()))

	got, err := store.Get(t.Context(), id(t, "f"))

	require.NoError(t, err)
	require.True(t, got.IsFile())
	require.Equal(t, path, got.File())
	require.Equal(t, "package main\n", got.Body().String())
	require.Equal(t, "app.go", got.Title())
	require.True(t, got.IsPinned())
}

func trashAndRestore(t *testing.T, store Store) {
	require.NoError(t, store.Save(t.Context(), note(t, "a", "1")))
	require.NoError(t, store.Save(t.Context(), note(t, "b", "2")))
	require.NoError(t, store.Trash(t.Context(), id(t, "a"), destroyedAt))

	pages, err := store.List(t.Context())
	require.NoError(t, err)
	require.Equal(t, []string{"b"}, ids(pages))
	_, err = store.Get(t.Context(), id(t, "a"))
	require.ErrorIs(t, err, domain.ErrNotFound)

	require.NoError(t, store.Restore(t.Context(), id(t, "a")))

	pages, err = store.List(t.Context())
	require.NoError(t, err)
	require.Equal(t, []string{"b", "a"}, ids(pages))
	require.Equal(t, "1", pages[1].Body().String())
	trashed, err := store.Trashed(t.Context())
	require.NoError(t, err)
	require.Empty(t, trashed)
}

func trashedOrder(t *testing.T, store Store) {
	for _, raw := range []string{"a", "b", "c"} {
		require.NoError(t, store.Save(t.Context(), note(t, raw, "text "+raw)))
	}
	require.NoError(t, store.Trash(t.Context(), id(t, "b"), destroyedAt.Add(2*time.Hour)))
	require.NoError(t, store.Trash(t.Context(), id(t, "c"), destroyedAt))
	require.NoError(t, store.Trash(t.Context(), id(t, "a"), destroyedAt.Add(time.Hour)))

	trashed, err := store.Trashed(t.Context())

	require.NoError(t, err)
	require.Len(t, trashed, 3)
	require.Equal(t, "c", trashed[0].Page().ID().String())
	require.Equal(t, "a", trashed[1].Page().ID().String())
	require.Equal(t, "b", trashed[2].Page().ID().String())
	require.True(t, trashed[0].At().Equal(destroyedAt))
	require.Equal(t, "text c", trashed[0].Page().Body().String())
}

func purge(t *testing.T, store Store) {
	require.NoError(t, store.Save(t.Context(), note(t, "a", "1")))
	require.NoError(t, store.Trash(t.Context(), id(t, "a"), destroyedAt))

	require.NoError(t, store.Purge(t.Context(), id(t, "a")))

	trashed, err := store.Trashed(t.Context())
	require.NoError(t, err)
	require.Empty(t, trashed)
	require.ErrorIs(t, store.Restore(t.Context(), id(t, "a")), domain.ErrNotFound)
}

func unknownTrashOperations(t *testing.T, store Store) {
	require.ErrorIs(t, store.Trash(t.Context(), id(t, "x"), destroyedAt), domain.ErrNotFound)
	require.ErrorIs(t, store.Restore(t.Context(), id(t, "x")), domain.ErrNotFound)
	require.ErrorIs(t, store.Purge(t.Context(), id(t, "x")), domain.ErrNotFound)
}

func saveWhileTrashed(t *testing.T, store Store) {
	require.NoError(t, store.Save(t.Context(), note(t, "a", "1")))
	require.NoError(t, store.Trash(t.Context(), id(t, "a"), destroyedAt))

	err := store.Save(t.Context(), note(t, "a", "late autosave"))

	require.ErrorIs(t, err, domain.ErrConflict)
}

func filePageThroughTrash(t *testing.T, store Store) {
	path, err := domain.ParseFilePath(filepath.Join(t.TempDir(), ".zshrc"))
	require.NoError(t, err)
	body, err := domain.ParseBody("alias ll='ls -lah'\n")
	require.NoError(t, err)
	require.NoError(t, store.Save(t.Context(), domain.NewFilePage(id(t, "f"), path, body)))
	require.NoError(t, store.Trash(t.Context(), id(t, "f"), destroyedAt))

	trashed, err := store.Trashed(t.Context())
	require.NoError(t, err)
	require.Len(t, trashed, 1)
	require.Equal(t, path, trashed[0].Page().File())

	require.NoError(t, store.Restore(t.Context(), id(t, "f")))

	got, err := store.Get(t.Context(), id(t, "f"))
	require.NoError(t, err)
	require.Equal(t, path, got.File())
	require.Equal(t, "alias ll='ls -lah'\n", got.Body().String())
}

func defaultLookUnset(t *testing.T, store Store) {
	_, err := store.DefaultLook(t.Context())

	require.ErrorIs(t, err, domain.ErrNotFound)
}

func defaultLookRoundTrip(t *testing.T, store Store) {
	require.NoError(t, store.Save(t.Context(), note(t, "a", "uno")))
	require.NoError(t, store.SetDefaultLook(t.Context(), domain.Cyber))
	require.NoError(t, store.SetDefaultLook(t.Context(), domain.Paper))

	look, err := store.DefaultLook(t.Context())

	require.NoError(t, err)
	require.Equal(t, domain.Paper, look)
	pages, err := store.List(t.Context())
	require.NoError(t, err)
	require.Equal(t, []string{"a"}, ids(pages))
}

func summonShortcuts(t *testing.T, store Store) {
	_, _, err := store.SummonShortcuts(t.Context())
	require.ErrorIs(t, err, domain.ErrNotFound)
	center, err := domain.ParseShortcut("Cmd+Shift+Space")
	require.NoError(t, err)
	slab, err := domain.ParseShortcut("Alt+Shift+D")
	require.NoError(t, err)
	require.NoError(t, store.SetSummonShortcuts(t.Context(), center, slab))

	gotCenter, gotSlab, err := store.SummonShortcuts(t.Context())

	require.NoError(t, err)
	require.Equal(t, center, gotCenter)
	require.Equal(t, slab, gotSlab)
}

func syntaxRoundTrip(t *testing.T, store Store) {
	require.NoError(t, store.Save(t.Context(), note(t, "a", "{}").WithSyntax(domain.Code)))
	require.NoError(t, store.Save(t.Context(), note(t, "b", "plain")))

	code, err := store.Get(t.Context(), id(t, "a"))
	require.NoError(t, err)
	require.Equal(t, domain.Code, code.Syntax())
	plain, err := store.Get(t.Context(), id(t, "b"))
	require.NoError(t, err)
	require.Equal(t, domain.Plain, plain.Syntax())
}

func filePageLinked(t *testing.T, store Store) {
	location := filepath.Join(t.TempDir(), "notes.md")
	require.NoError(t, os.WriteFile(location, []byte("hello\n"), 0o644))
	path, err := domain.ParseFilePath(location)
	require.NoError(t, err)
	body, err := domain.ParseBody("hello\n")
	require.NoError(t, err)
	require.NoError(t, store.Save(t.Context(), domain.NewFilePage(id(t, "f"), path, body)))

	got, err := store.Get(t.Context(), id(t, "f"))

	require.NoError(t, err)
	require.Equal(t, domain.Linked, got.Link())
}

func fileOnlyOperations(t *testing.T, store Store) {
	require.NoError(t, store.Save(t.Context(), note(t, "n", "plain")))

	_, takeErr := store.TakeDisk(t.Context(), id(t, "n"))
	overwriteErr := store.Overwrite(t.Context(), note(t, "n", "other"))
	commitErr := store.Commit(t.Context(), note(t, "n", "other"))
	_, missingErr := store.TakeDisk(t.Context(), id(t, "nobody"))

	require.ErrorIs(t, takeErr, domain.ErrNotFound)
	require.ErrorIs(t, overwriteErr, domain.ErrNotFound)
	require.ErrorIs(t, commitErr, domain.ErrNotFound)
	require.ErrorIs(t, missingErr, domain.ErrNotFound)
}

func reorder(t *testing.T, store Store) {
	for _, raw := range []string{"a", "b", "c"} {
		require.NoError(t, store.Save(t.Context(), note(t, raw, raw)))
	}

	require.NoError(t, store.Reorder(t.Context(), []domain.PageID{id(t, "c"), id(t, "a"), id(t, "b")}))
	pages, err := store.List(t.Context())
	require.NoError(t, err)
	require.Equal(t, []string{"c", "a", "b"}, ids(pages))

	require.ErrorIs(t, store.Reorder(t.Context(), []domain.PageID{id(t, "a"), id(t, "b")}), domain.ErrConflict)
	require.ErrorIs(t, store.Reorder(t.Context(), []domain.PageID{id(t, "a"), id(t, "b"), id(t, "z")}), domain.ErrConflict)
}
