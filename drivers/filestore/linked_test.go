package filestore_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bionis-labs/draft/domain"
	"github.com/bionis-labs/draft/drivers/filestore"
)

type opened struct {
	store *filestore.Store
	root  string
	path  string
}

func openFile(t *testing.T, text string) opened {
	t.Helper()
	root := t.TempDir()
	store, err := filestore.Open(root)
	require.NoError(t, err)
	path := filepath.Join(t.TempDir(), "app.go")
	require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
	require.NoError(t, store.Save(t.Context(), filePage(t, "f", path, text)))
	return opened{store: store, root: root, path: path}
}

func (o opened) get(t *testing.T) domain.Page {
	t.Helper()
	page, err := o.store.Get(t.Context(), id(t, "f"))
	require.NoError(t, err)
	return page
}

func (o opened) text(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(o.path)
	require.NoError(t, err)
	return string(data)
}

func TestLinked_OpeningAFileLeavesItUntouched(t *testing.T) {
	root := t.TempDir()
	store, err := filestore.Open(root)
	require.NoError(t, err)
	path := filepath.Join(t.TempDir(), "app.go")
	require.NoError(t, os.WriteFile(path, []byte("package main\n"), 0o644))
	past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	require.NoError(t, os.Chtimes(path, past, past))

	require.NoError(t, store.Save(t.Context(), filePage(t, "f", path, "package main\n")))

	info, err := os.Stat(path)
	require.NoError(t, err)
	require.True(t, info.ModTime().Equal(past))
}

func TestLinked_AFileDeletedBehindOurBackKeepsItsLastTextAndIsNotRecreatedByTyping(t *testing.T) {
	o := openFile(t, "one\n")
	require.NoError(t, os.Remove(o.path))

	gone := o.get(t)
	require.Equal(t, domain.Gone, gone.Link())
	require.Equal(t, "one\n", gone.Body().String())
	pages, err := o.store.List(t.Context())
	require.NoError(t, err)
	require.Len(t, pages, 1)

	require.NoError(t, o.store.Save(t.Context(), filePage(t, "f", o.path, "two\n")))

	require.NoFileExists(t, o.path)
	require.Equal(t, "two\n", o.get(t).Body().String())
	require.True(t, o.get(t).Unsaved())
}

func TestLinked_AnEditElsewhereIsReportedAndNeverOverwrittenByAutosave(t *testing.T) {
	o := openFile(t, "one\n")
	require.NoError(t, os.WriteFile(o.path, []byte("elsewhere\n"), 0o644))

	changed := o.get(t)
	require.Equal(t, domain.Changed, changed.Link())
	require.Equal(t, "one\n", changed.Body().String())

	require.NoError(t, o.store.Save(t.Context(), filePage(t, "f", o.path, "mine\n")))
	err := o.store.Commit(t.Context(), filePage(t, "f", o.path, "mine\n"))

	require.ErrorIs(t, err, domain.ErrConflict)
	require.Equal(t, "elsewhere\n", o.text(t))
	require.Equal(t, "mine\n", o.get(t).Body().String())
}

func TestLinked_PinningAChangedFileIsNotAConflict(t *testing.T) {
	o := openFile(t, "one\n")
	require.NoError(t, os.WriteFile(o.path, []byte("elsewhere\n"), 0o644))

	require.NoError(t, o.store.Save(t.Context(), o.get(t).Pin()))

	require.Equal(t, "elsewhere\n", o.text(t))
	require.True(t, o.get(t).IsPinned())
	require.Equal(t, domain.Changed, o.get(t).Link())
}

func TestLinked_TakingTheDiskAcceptsTheOutsideEdit(t *testing.T) {
	o := openFile(t, "one\n")
	require.NoError(t, os.WriteFile(o.path, []byte("elsewhere\n"), 0o644))

	page, err := o.store.TakeDisk(t.Context(), id(t, "f"))

	require.NoError(t, err)
	require.Equal(t, "elsewhere\n", page.Body().String())
	require.Equal(t, domain.Linked, o.get(t).Link())
	require.NoError(t, o.store.Commit(t.Context(), filePage(t, "f", o.path, "after\n")))
	require.Equal(t, "after\n", o.text(t))
}

func TestLinked_OverwritingKeepsMyTextOverTheOutsideEdit(t *testing.T) {
	o := openFile(t, "one\n")
	require.NoError(t, os.WriteFile(o.path, []byte("elsewhere\n"), 0o644))

	require.NoError(t, o.store.Overwrite(t.Context(), filePage(t, "f", o.path, "mine\n")))

	require.Equal(t, "mine\n", o.text(t))
	require.Equal(t, domain.Linked, o.get(t).Link())
}

func TestLinked_OverwritingAGoneFileWritesItBack(t *testing.T) {
	o := openFile(t, "one\n")
	require.NoError(t, os.Remove(o.path))

	require.NoError(t, o.store.Overwrite(t.Context(), filePage(t, "f", o.path, "one again\n")))

	require.Equal(t, "one again\n", o.text(t))
	require.Equal(t, domain.Linked, o.get(t).Link())
}

func TestLinked_OverwritingIntoAMissingFolderIsAUserError(t *testing.T) {
	o := openFile(t, "one\n")
	require.NoError(t, os.RemoveAll(filepath.Dir(o.path)))

	err := o.store.Overwrite(t.Context(), filePage(t, "f", o.path, "x\n"))

	require.ErrorIs(t, err, domain.ErrInvalid)
}

func TestLinked_AFileThatComesBackIsLinkedWhenItMatchesAndChangedWhenItDoesNot(t *testing.T) {
	o := openFile(t, "one\n")
	require.NoError(t, os.Remove(o.path))
	require.NoError(t, os.WriteFile(o.path, []byte("one\n"), 0o644))
	require.Equal(t, domain.Linked, o.get(t).Link())

	require.NoError(t, os.WriteFile(o.path, []byte("different\n"), 0o644))
	require.Equal(t, domain.Changed, o.get(t).Link())
}

func TestLinked_TakingTheDiskOfAGoneFileIsNotFound(t *testing.T) {
	o := openFile(t, "one\n")
	require.NoError(t, os.Remove(o.path))

	_, err := o.store.TakeDisk(t.Context(), id(t, "f"))

	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestLinked_APageWithNoKeptCopyAndNoFileIsLeftOutOfTheList(t *testing.T) {
	o := openFile(t, "one\n")
	require.NoError(t, os.Remove(o.path))
	require.NoError(t, os.RemoveAll(filepath.Join(o.root, "shadow")))

	pages, err := o.store.List(t.Context())

	require.NoError(t, err)
	require.Empty(t, pages)
}

func TestLinked_DestroyingAndPurgingNeverTouchesTheFileOnDisk(t *testing.T) {
	o := openFile(t, "one\n")

	require.NoError(t, o.store.Trash(t.Context(), id(t, "f"), time.Now()))
	require.NoError(t, o.store.Purge(t.Context(), id(t, "f")))

	require.Equal(t, "one\n", o.text(t))
	require.NoFileExists(t, filepath.Join(o.root, "shadow", "f.txt"))
}

func TestLinked_EditsStayInDraftUntilTheyAreCommitted(t *testing.T) {
	o := openFile(t, "one\n")

	require.NoError(t, o.store.Save(t.Context(), filePage(t, "f", o.path, "one and more\n")))

	require.Equal(t, "one\n", o.text(t))
	page := o.get(t)
	require.Equal(t, "one and more\n", page.Body().String())
	require.True(t, page.Unsaved())
	require.Equal(t, domain.Linked, page.Link())
}

func TestLinked_CommittingWritesTheFileAndClearsTheUnsavedMark(t *testing.T) {
	o := openFile(t, "one\n")
	require.NoError(t, o.store.Save(t.Context(), filePage(t, "f", o.path, "two\n")))

	require.NoError(t, o.store.Commit(t.Context(), filePage(t, "f", o.path, "two\n")))

	require.Equal(t, "two\n", o.text(t))
	require.False(t, o.get(t).Unsaved())
	require.Equal(t, domain.Linked, o.get(t).Link())
}

func TestLinked_TypingBackToTheSavedTextClearsTheUnsavedMark(t *testing.T) {
	o := openFile(t, "one\n")
	require.NoError(t, o.store.Save(t.Context(), filePage(t, "f", o.path, "two\n")))

	require.NoError(t, o.store.Save(t.Context(), filePage(t, "f", o.path, "one\n")))

	require.False(t, o.get(t).Unsaved())
}

func TestLinked_UnsavedEditsSurviveRestartingTheStore(t *testing.T) {
	o := openFile(t, "one\n")
	require.NoError(t, o.store.Save(t.Context(), filePage(t, "f", o.path, "two\n")))

	reopened, err := filestore.Open(o.root)
	require.NoError(t, err)
	page, err := reopened.Get(t.Context(), id(t, "f"))

	require.NoError(t, err)
	require.Equal(t, "two\n", page.Body().String())
	require.True(t, page.Unsaved())
}

func TestLinked_CommittingAGoneFileWritesItBack(t *testing.T) {
	o := openFile(t, "one\n")
	require.NoError(t, os.Remove(o.path))

	require.NoError(t, o.store.Commit(t.Context(), filePage(t, "f", o.path, "one\n")))

	require.Equal(t, "one\n", o.text(t))
	require.Equal(t, domain.Linked, o.get(t).Link())
}

func TestLinked_CommittingTextThatMatchesAnOutsideEditIsNotAConflict(t *testing.T) {
	o := openFile(t, "one\n")
	require.NoError(t, os.WriteFile(o.path, []byte("same\n"), 0o644))

	require.NoError(t, o.store.Commit(t.Context(), filePage(t, "f", o.path, "same\n")))

	require.Equal(t, domain.Linked, o.get(t).Link())
	require.False(t, o.get(t).Unsaved())
}

func TestLinked_TakingTheDiskOrOverwritingDropsTheUnsavedEdits(t *testing.T) {
	o := openFile(t, "one\n")
	require.NoError(t, o.store.Save(t.Context(), filePage(t, "f", o.path, "mine\n")))
	require.NoError(t, os.WriteFile(o.path, []byte("theirs\n"), 0o644))

	_, err := o.store.TakeDisk(t.Context(), id(t, "f"))

	require.NoError(t, err)
	require.False(t, o.get(t).Unsaved())
	require.Equal(t, "theirs\n", o.get(t).Body().String())
}

func TestLinked_SavingANoteAsAFilePageDropsItsNoteBodyAndKeepsItsPlace(t *testing.T) {
	root := t.TempDir()
	store, err := filestore.Open(root)
	require.NoError(t, err)
	require.NoError(t, store.Save(t.Context(), note(t, "a", "first")))
	require.NoError(t, store.Save(t.Context(), note(t, "n", "scratch")))
	require.NoError(t, store.Save(t.Context(), note(t, "z", "last")))
	bodyPath := filepath.Join(root, "pages", "n.txt")
	require.FileExists(t, bodyPath)
	target := filepath.Join(t.TempDir(), "notes.txt")

	attached := note(t, "n", "scratch").AttachedTo(filePage(t, "n", target, "").File())
	require.NoError(t, store.Save(t.Context(), attached))
	require.NoError(t, store.Overwrite(t.Context(), attached))

	require.NoFileExists(t, bodyPath)
	data, err := os.ReadFile(target)
	require.NoError(t, err)
	require.Equal(t, "scratch", string(data))
	pages, err := store.List(t.Context())
	require.NoError(t, err)
	require.Len(t, pages, 3)
	require.Equal(t, "n", pages[1].ID().String())
	require.True(t, pages[1].IsFile())
	require.Equal(t, "linked", pages[1].Link().String())
}
