package filestore_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bionis-labs/draft/domain"
	"github.com/bionis-labs/draft/drivers/filestore"
	"github.com/bionis-labs/draft/internal/contract"
)

func TestStore_SatisfiesTheStoreContract(t *testing.T) {
	contract.Run(t, func(t *testing.T) contract.Store {
		store, err := filestore.Open(t.TempDir())
		require.NoError(t, err)
		return store
	})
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

func filePage(t *testing.T, raw, path, text string) domain.Page {
	t.Helper()
	file, err := domain.ParseFilePath(path)
	require.NoError(t, err)
	body, err := domain.ParseBody(text)
	require.NoError(t, err)
	return domain.NewFilePage(id(t, raw), file, body)
}

func TestOpen_ReloadsEverythingTheLastRunSaved(t *testing.T) {
	root := t.TempDir()
	first, err := filestore.Open(root)
	require.NoError(t, err)
	require.NoError(t, first.Save(t.Context(), note(t, "a", "uno").Pin().WithLook(domain.Cyber)))
	require.NoError(t, first.Save(t.Context(), note(t, "b", "dos")))
	require.NoError(t, first.Save(t.Context(), note(t, "c", "tres")))
	destroyed := time.Date(2026, 11, 26, 22, 0, 0, 0, time.UTC)
	require.NoError(t, first.Trash(t.Context(), id(t, "b"), destroyed))

	second, err := filestore.Open(root)
	require.NoError(t, err)

	pages, err := second.List(t.Context())
	require.NoError(t, err)
	require.Len(t, pages, 2)
	require.Equal(t, "a", pages[0].ID().String())
	require.True(t, pages[0].IsPinned())
	require.Equal(t, "tres", pages[1].Body().String())
	trashed, err := second.Trashed(t.Context())
	require.NoError(t, err)
	require.Len(t, trashed, 1)
	require.True(t, trashed[0].At().Equal(destroyed))
}

func TestStore_NotesAreTextFilesInThePagesFolder(t *testing.T) {
	root := t.TempDir()
	store, err := filestore.Open(root)
	require.NoError(t, err)

	require.NoError(t, store.Save(t.Context(), note(t, "a", "abrir en 100 ms\n")))

	data, err := os.ReadFile(filepath.Join(root, "pages", "a.txt"))
	require.NoError(t, err)
	require.Equal(t, "abrir en 100 ms\n", string(data))
}

func TestStore_AutosaveOfAnUnchangedPageDoesNotRewriteTheStateFile(t *testing.T) {
	root := t.TempDir()
	store, err := filestore.Open(root)
	require.NoError(t, err)
	require.NoError(t, store.Save(t.Context(), note(t, "a", "uno")))
	statePath := filepath.Join(root, "state.json")
	before, err := os.Stat(statePath)
	require.NoError(t, err)
	require.NoError(t, os.Chtimes(statePath, before.ModTime().Add(-time.Hour), before.ModTime().Add(-time.Hour)))
	stale, err := os.Stat(statePath)
	require.NoError(t, err)

	require.NoError(t, store.Save(t.Context(), note(t, "a", "uno y mas")))

	after, err := os.Stat(statePath)
	require.NoError(t, err)
	require.Equal(t, stale.ModTime(), after.ModTime())
}

func TestStore_WritesLeaveNoTemporaryFilesBehind(t *testing.T) {
	root := t.TempDir()
	store, err := filestore.Open(root)
	require.NoError(t, err)
	for range 5 {
		require.NoError(t, store.Save(t.Context(), note(t, "a", "uno")))
	}

	entries, err := filepath.Glob(filepath.Join(root, "*", ".draft-*"))
	require.NoError(t, err)
	require.Empty(t, entries)
	rootEntries, err := filepath.Glob(filepath.Join(root, ".draft-*"))
	require.NoError(t, err)
	require.Empty(t, rootEntries)
}

func TestStore_AFilePageWritesBackToTheFileKeepingItsMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "deploy.sh")
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755))
	store, err := filestore.Open(t.TempDir())
	require.NoError(t, err)

	require.NoError(t, store.Save(t.Context(), filePage(t, "f", path, "#!/bin/sh\n")))
	require.NoError(t, store.Commit(t.Context(), filePage(t, "f", path, "#!/bin/sh\necho hi\n")))

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "#!/bin/sh\necho hi\n", string(data))
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o755), info.Mode().Perm())
}

func TestStore_AFilePageThroughASymlinkEditsTheTargetAndKeepsTheLink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "real-zshrc")
	link := filepath.Join(dir, ".zshrc")
	require.NoError(t, os.WriteFile(target, []byte("old\n"), 0o644))
	require.NoError(t, os.Symlink(target, link))
	store, err := filestore.Open(t.TempDir())
	require.NoError(t, err)

	require.NoError(t, store.Save(t.Context(), filePage(t, "f", link, "old\n")))
	require.NoError(t, store.Commit(t.Context(), filePage(t, "f", link, "new\n")))

	info, err := os.Lstat(link)
	require.NoError(t, err)
	require.NotZero(t, info.Mode()&os.ModeSymlink)
	data, err := os.ReadFile(target)
	require.NoError(t, err)
	require.Equal(t, "new\n", string(data))
}

func TestStore_DestroyingAFilePageNeverDeletesTheFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.go")
	require.NoError(t, os.WriteFile(path, []byte("package main\n"), 0o644))
	store, err := filestore.Open(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, store.Save(t.Context(), filePage(t, "f", path, "package main\n")))

	require.NoError(t, store.Trash(t.Context(), id(t, "f"), time.Now()))
	require.NoError(t, store.Purge(t.Context(), id(t, "f")))

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "package main\n", string(data))
}

func TestStore_ReadReturnsTheFilesTextOrNotFound(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notes.md")
	require.NoError(t, os.WriteFile(path, []byte("# hola\n"), 0o644))
	store, err := filestore.Open(t.TempDir())
	require.NoError(t, err)
	file, err := domain.ParseFilePath(path)
	require.NoError(t, err)

	body, err := store.Read(t.Context(), file)
	require.NoError(t, err)
	require.Equal(t, "# hola\n", body.String())

	missing, err := domain.ParseFilePath(filepath.Join(t.TempDir(), "nope"))
	require.NoError(t, err)
	_, err = store.Read(t.Context(), missing)
	require.ErrorIs(t, err, domain.ErrNotFound)

	binary := filepath.Join(t.TempDir(), "image.bin")
	require.NoError(t, os.WriteFile(binary, []byte{0x89, 'P', 'N', 'G', 0x00, 0xff}, 0o644))
	binaryPath, err := domain.ParseFilePath(binary)
	require.NoError(t, err)
	_, err = store.Read(t.Context(), binaryPath)
	require.ErrorIs(t, err, domain.ErrInvalid)
}

func TestOpen_RefusesACorruptStateFileInsteadOfStartingEmpty(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "state.json"), []byte("{not json"), 0o644))

	_, err := filestore.Open(root)

	require.Error(t, err)
}

func TestOpen_RefusesAStateFileWithAnUnsafePageID(t *testing.T) {
	root := t.TempDir()
	state := `{"order":["../escape"],"pages":{"../escape":{}},"trash":{}}`
	require.NoError(t, os.WriteFile(filepath.Join(root, "state.json"), []byte(state), 0o644))

	_, err := filestore.Open(root)

	require.ErrorIs(t, err, domain.ErrInvalid)
}

func TestOpen_RemembersTheDefaultLookAcrossRuns(t *testing.T) {
	root := t.TempDir()
	first, err := filestore.Open(root)
	require.NoError(t, err)
	require.NoError(t, first.SetDefaultLook(t.Context(), domain.Cyber))

	second, err := filestore.Open(root)
	require.NoError(t, err)

	look, err := second.DefaultLook(t.Context())
	require.NoError(t, err)
	require.Equal(t, domain.Cyber, look)
}

func TestOpen_RefusesAStateFileWithAnUnknownDefaultLook(t *testing.T) {
	root := t.TempDir()
	state := `{"order":[],"pages":{},"trash":{},"settings":{"defaultLook":"Not A Look"}}`
	require.NoError(t, os.WriteFile(filepath.Join(root, "state.json"), []byte(state), 0o644))

	_, err := filestore.Open(root)

	require.ErrorIs(t, err, domain.ErrInvalid)
}

func TestStore_ReadingAFolderIsAUserError(t *testing.T) {
	store, err := filestore.Open(t.TempDir())
	require.NoError(t, err)
	folder, err := domain.ParseFilePath(t.TempDir())
	require.NoError(t, err)

	_, err = store.Read(t.Context(), folder)

	require.ErrorIs(t, err, domain.ErrInvalid)
}
