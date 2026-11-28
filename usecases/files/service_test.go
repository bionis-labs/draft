package files_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bionis-labs/draft/domain"
	"github.com/bionis-labs/draft/usecases/files"
)

type fakePages struct {
	pages       []domain.Page
	saved       []domain.Page
	overwritten []domain.Page
	committed   []domain.Page
	disk        domain.Page
}

func (f *fakePages) Get(_ context.Context, id domain.PageID) (domain.Page, error) {
	for _, page := range f.pages {
		if page.ID() == id {
			return page, nil
		}
	}
	return domain.Page{}, domain.ErrNotFound
}

func (f *fakePages) TakeDisk(context.Context, domain.PageID) (domain.Page, error) { return f.disk, nil }

func (f *fakePages) Commit(_ context.Context, page domain.Page) error {
	f.committed = append(f.committed, page)
	return nil
}

func (f *fakePages) Overwrite(_ context.Context, page domain.Page) error {
	f.overwritten = append(f.overwritten, page)
	return nil
}

func (f *fakePages) List(context.Context) ([]domain.Page, error) { return f.pages, nil }

func (f *fakePages) Save(_ context.Context, page domain.Page) error {
	f.saved = append(f.saved, page)
	return nil
}

type fakeDisk struct {
	contents map[string]string
	reads    int
}

func (f *fakeDisk) Read(_ context.Context, file domain.FilePath) (domain.Body, error) {
	f.reads++
	text, ok := f.contents[file.String()]
	if !ok {
		return domain.Body{}, domain.ErrNotFound
	}
	return domain.ParseBody(text)
}

type fixedIDs struct{ id string }

func (f fixedIDs) NewID() string { return f.id }

func TestOpen_AddsAFilePageHoldingTheFilesText(t *testing.T) {
	pages := &fakePages{}
	disk := &fakeDisk{contents: map[string]string{"/home/z/app.go": "package main\n"}}
	service := files.New(pages, disk, fixedIDs{id: "page-1"})

	view, err := service.Open(t.Context(), files.OpenInput{Path: "/home/z/app.go"})

	require.NoError(t, err)
	require.Equal(t, "page-1", view.ID)
	require.Equal(t, "app.go", view.Title)
	require.Equal(t, "package main\n", view.Body)
	require.Equal(t, "/home/z/app.go", view.File)
	require.Len(t, pages.saved, 1)
}

func TestOpen_AFileAlreadyOpenIsReturnedNotDuplicated(t *testing.T) {
	path, err := domain.ParseFilePath("/home/z/app.go")
	require.NoError(t, err)
	id, err := domain.ParsePageID("page-1")
	require.NoError(t, err)
	body, err := domain.ParseBody("package main\n")
	require.NoError(t, err)
	pages := &fakePages{pages: []domain.Page{domain.NewFilePage(id, path, body)}}
	disk := &fakeDisk{}
	service := files.New(pages, disk, fixedIDs{id: "page-2"})

	view, err := service.Open(t.Context(), files.OpenInput{Path: "/home/z/./app.go"})

	require.NoError(t, err)
	require.Equal(t, "page-1", view.ID)
	require.Empty(t, pages.saved)
	require.Zero(t, disk.reads)
}

func TestOpen_RefusesARelativePathAndReportsAMissingFile(t *testing.T) {
	pages := &fakePages{}
	service := files.New(pages, &fakeDisk{contents: map[string]string{}}, fixedIDs{id: "page-1"})

	_, relative := service.Open(t.Context(), files.OpenInput{Path: "app.go"})
	_, missing := service.Open(t.Context(), files.OpenInput{Path: "/home/z/gone.go"})

	require.ErrorIs(t, relative, domain.ErrInvalid)
	require.ErrorIs(t, missing, domain.ErrNotFound)
	require.Empty(t, pages.saved)
	require.False(t, errors.Is(missing, domain.ErrInvalid))
}

func fileOpenAs(t *testing.T, raw, text string) domain.Page {
	t.Helper()
	path, err := domain.ParseFilePath("/home/z/app.go")
	require.NoError(t, err)
	id, err := domain.ParsePageID(raw)
	require.NoError(t, err)
	body, err := domain.ParseBody(text)
	require.NoError(t, err)
	return domain.NewFilePage(id, path, body)
}

func TestTakeDisk_ReturnsThePageHoldingTheFilesCurrentText(t *testing.T) {
	pages := &fakePages{disk: fileOpenAs(t, "page-1", "from disk\n")}
	service := files.New(pages, &fakeDisk{}, fixedIDs{id: "x"})

	view, err := service.TakeDisk(t.Context(), "page-1")

	require.NoError(t, err)
	require.Equal(t, "from disk\n", view.Body)
	require.Equal(t, "linked", view.Link)
}

func TestOverwrite_WritesMyTextOverTheFileAndReportsItLinked(t *testing.T) {
	changed := fileOpenAs(t, "page-1", "old\n").WithLink(domain.Changed)
	pages := &fakePages{pages: []domain.Page{changed}}
	service := files.New(pages, &fakeDisk{}, fixedIDs{id: "x"})

	view, err := service.Overwrite(t.Context(), files.OverwriteInput{PageID: "page-1", Body: "mine\n"})

	require.NoError(t, err)
	require.Equal(t, "mine\n", view.Body)
	require.Equal(t, "linked", view.Link)
	require.Len(t, pages.overwritten, 1)
	require.Equal(t, "mine\n", pages.overwritten[0].Body().String())
}

func TestOverwrite_RefusesATextThatIsNotValidAndAPageThatIsNotThere(t *testing.T) {
	service := files.New(&fakePages{}, &fakeDisk{}, fixedIDs{id: "x"})

	_, badBody := service.Overwrite(t.Context(), files.OverwriteInput{PageID: "page-1", Body: "a\x00b"})
	_, missing := service.Overwrite(t.Context(), files.OverwriteInput{PageID: "page-1", Body: "ok"})

	require.ErrorIs(t, badBody, domain.ErrInvalid)
	require.ErrorIs(t, missing, domain.ErrNotFound)
}

func TestSave_CommitsTheTextToTheFileAndReportsItSaved(t *testing.T) {
	open := fileOpenAs(t, "page-1", "old\n").WithUnsaved(true)
	pages := &fakePages{pages: []domain.Page{open}}
	service := files.New(pages, &fakeDisk{}, fixedIDs{id: "x"})

	view, err := service.Save(t.Context(), files.SaveInput{PageID: "page-1", Body: "new\n"})

	require.NoError(t, err)
	require.Equal(t, "new\n", view.Body)
	require.Equal(t, "linked", view.Link)
	require.False(t, view.Unsaved)
	require.Len(t, pages.committed, 1)
	require.Equal(t, "new\n", pages.committed[0].Body().String())
}

func TestSave_RefusesAnInvalidTextAndAMissingPage(t *testing.T) {
	service := files.New(&fakePages{}, &fakeDisk{}, fixedIDs{id: "x"})

	_, badBody := service.Save(t.Context(), files.SaveInput{PageID: "page-1", Body: "a\x00b"})
	_, missing := service.Save(t.Context(), files.SaveInput{PageID: "page-1", Body: "ok"})

	require.ErrorIs(t, badBody, domain.ErrInvalid)
	require.ErrorIs(t, missing, domain.ErrNotFound)
}

func noteOf(t *testing.T, raw, text string) domain.Page {
	t.Helper()
	id, err := domain.ParsePageID(raw)
	require.NoError(t, err)
	body, err := domain.ParseBody(text)
	require.NoError(t, err)
	return domain.NewNote(id).Edit(body).Pin()
}

func TestSaveAs_TurnsTheNoteIntoAFilePageKeepingItsIdAndPinAndWritesTheFile(t *testing.T) {
	pages := &fakePages{pages: []domain.Page{noteOf(t, "page-1", "old\n")}}
	service := files.New(pages, &fakeDisk{}, fixedIDs{id: "x"})

	view, err := service.SaveAs(t.Context(), files.SaveAsInput{PageID: "page-1", Body: "mine\n", Path: "/home/z/notes.txt"})

	require.NoError(t, err)
	require.Equal(t, "page-1", view.ID)
	require.Equal(t, "/home/z/notes.txt", view.File)
	require.Equal(t, "mine\n", view.Body)
	require.Equal(t, "linked", view.Link)
	require.Len(t, pages.saved, 1)
	require.True(t, pages.saved[0].IsFile())
	require.True(t, pages.saved[0].IsPinned())
	require.Len(t, pages.overwritten, 1)
	require.Equal(t, "mine\n", pages.overwritten[0].Body().String())
}

func TestSaveAs_RefusesAFileAlreadyOpenAPageThatIsAlreadyAFileAndARelativePath(t *testing.T) {
	open := fileOpenAs(t, "page-2", "x\n")
	pages := &fakePages{pages: []domain.Page{noteOf(t, "page-1", "n\n"), open}}
	service := files.New(pages, &fakeDisk{}, fixedIDs{id: "x"})

	_, taken := service.SaveAs(t.Context(), files.SaveAsInput{PageID: "page-1", Body: "n\n", Path: "/home/z/app.go"})
	_, alreadyFile := service.SaveAs(t.Context(), files.SaveAsInput{PageID: "page-2", Body: "x\n", Path: "/home/z/other.go"})
	_, relative := service.SaveAs(t.Context(), files.SaveAsInput{PageID: "page-1", Body: "n\n", Path: "other.go"})

	require.ErrorIs(t, taken, domain.ErrInvalid)
	require.ErrorIs(t, alreadyFile, domain.ErrInvalid)
	require.ErrorIs(t, relative, domain.ErrInvalid)
	require.Empty(t, pages.saved)
	require.Empty(t, pages.overwritten)
}
