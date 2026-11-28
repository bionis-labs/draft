package capture_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bionis-labs/draft/domain"
	"github.com/bionis-labs/draft/usecases/capture"
)

type fakePages struct {
	pages   map[string]domain.Page
	saved   []domain.Page
	saveErr error
}

func newFakePages(pages ...domain.Page) *fakePages {
	f := &fakePages{pages: map[string]domain.Page{}}
	for _, p := range pages {
		f.pages[p.ID().String()] = p
	}
	return f
}

func (f *fakePages) Get(_ context.Context, id domain.PageID) (domain.Page, error) {
	page, ok := f.pages[id.String()]
	if !ok {
		return domain.Page{}, domain.ErrNotFound
	}
	return page, nil
}

func (f *fakePages) Save(_ context.Context, page domain.Page) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.pages[page.ID().String()] = page
	f.saved = append(f.saved, page)
	return nil
}

type fixedIDs struct{ id string }

func (f fixedIDs) NewID() string { return f.id }

func existing(t *testing.T, id, text string) domain.Page {
	t.Helper()
	parsed, err := domain.ParsePageID(id)
	require.NoError(t, err)
	body, err := domain.ParseBody(text)
	require.NoError(t, err)
	return domain.NewNote(parsed).Edit(body)
}

func TestNewPage_SavesAnEmptyNoteWithTheGeneratedID(t *testing.T) {
	pages := newFakePages()
	service := capture.New(pages, fixedIDs{id: "page-1"})

	view, err := service.NewPage(t.Context())

	require.NoError(t, err)
	require.Equal(t, "page-1", view.ID)
	require.Empty(t, view.Body)
	require.Len(t, pages.saved, 1)
	require.Equal(t, "page-1", pages.saved[0].ID().String())
}

func TestNewPage_RejectsAnIDThePageRulesRefuse(t *testing.T) {
	service := capture.New(newFakePages(), fixedIDs{id: "NOT/ALLOWED"})

	_, err := service.NewPage(t.Context())

	require.ErrorIs(t, err, domain.ErrInvalid)
}

func TestNewPage_ReportsAStoreFailure(t *testing.T) {
	pages := newFakePages()
	pages.saveErr = errors.New("disk full")
	service := capture.New(pages, fixedIDs{id: "page-1"})

	_, err := service.NewPage(t.Context())

	require.ErrorContains(t, err, "disk full")
}

func TestEdit_ReplacesTheBodyAndReturnsTheTitle(t *testing.T) {
	pages := newFakePages(existing(t, "page-1", "old"))
	service := capture.New(pages, fixedIDs{})

	view, err := service.Edit(t.Context(), capture.EditInput{PageID: "page-1", Body: "\nllamar a Lina\n18:00"})

	require.NoError(t, err)
	require.Equal(t, "llamar a Lina", view.Title)
	require.Equal(t, "\nllamar a Lina\n18:00", pages.pages["page-1"].Body().String())
}

func TestEdit_KeepsPinAndLookOfThePage(t *testing.T) {
	pages := newFakePages(existing(t, "page-1", "old").Pin().WithLook(domain.Cyber))
	service := capture.New(pages, fixedIDs{})

	view, err := service.Edit(t.Context(), capture.EditInput{PageID: "page-1", Body: "new"})

	require.NoError(t, err)
	require.True(t, view.Pinned)
	require.Equal(t, "cyber", view.Look)
}

func TestEdit_UnknownPageIsNotFound(t *testing.T) {
	service := capture.New(newFakePages(), fixedIDs{})

	_, err := service.Edit(t.Context(), capture.EditInput{PageID: "missing", Body: "x"})

	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestEdit_BadInputNeverTouchesTheStore(t *testing.T) {
	pages := newFakePages(existing(t, "page-1", "old"))
	service := capture.New(pages, fixedIDs{})

	_, badID := service.Edit(t.Context(), capture.EditInput{PageID: "../x", Body: "x"})
	_, badBody := service.Edit(t.Context(), capture.EditInput{PageID: "page-1", Body: "a\x00b"})

	require.ErrorIs(t, badID, domain.ErrInvalid)
	require.ErrorIs(t, badBody, domain.ErrInvalid)
	require.Empty(t, pages.saved)
}

func TestRead_ReturnsTheWholePageIncludingItsText(t *testing.T) {
	pages := newFakePages(existing(t, "page-1", "abrir en 100 ms\n- uno").Pin().WithLook(domain.Paper))
	service := capture.New(pages, fixedIDs{})

	view, err := service.Read(t.Context(), "page-1")

	require.NoError(t, err)
	require.Equal(t, capture.PageView{ID: "page-1", Title: "abrir en 100 ms", Body: "abrir en 100 ms\n- uno", Pinned: true, Look: "paper", Syntax: "plain"}, view)
	require.Empty(t, pages.saved)
}

func TestRead_UnknownPageIsNotFoundAndABadIDIsInvalid(t *testing.T) {
	service := capture.New(newFakePages(), fixedIDs{})

	_, missing := service.Read(t.Context(), "missing")
	_, bad := service.Read(t.Context(), "../x")

	require.ErrorIs(t, missing, domain.ErrNotFound)
	require.ErrorIs(t, bad, domain.ErrInvalid)
}

func TestDuplicate_CopiesTheTextSyntaxAndLookButNotThePin(t *testing.T) {
	pages := newFakePages(existing(t, "page-1", "{\"a\": 1}").Pin().WithLook(domain.Cyber).WithSyntax(domain.Code))
	service := capture.New(pages, fixedIDs{id: "page-2"})

	view, err := service.Duplicate(t.Context(), "page-1")

	require.NoError(t, err)
	require.Equal(t, capture.PageView{ID: "page-2", Title: "{\"a\": 1}", Body: "{\"a\": 1}", Look: "cyber", Syntax: "code"}, view)
	require.True(t, pages.pages["page-1"].IsPinned())
}

func TestDuplicate_OfARealFileMakesAPlainNoteCopyOfItsText(t *testing.T) {
	path, err := domain.ParseFilePath("/home/z/app.go")
	require.NoError(t, err)
	body, err := domain.ParseBody("package main\n")
	require.NoError(t, err)
	id, err := domain.ParsePageID("file-1")
	require.NoError(t, err)
	pages := newFakePages(domain.NewFilePage(id, path, body))

	view, err := capture.New(pages, fixedIDs{id: "page-2"}).Duplicate(t.Context(), "file-1")

	require.NoError(t, err)
	require.Empty(t, view.File)
	require.Equal(t, "package main\n", view.Body)
}

func TestDuplicate_UnknownPageIsNotFound(t *testing.T) {
	_, err := capture.New(newFakePages(), fixedIDs{id: "page-2"}).Duplicate(t.Context(), "missing")

	require.ErrorIs(t, err, domain.ErrNotFound)
}
