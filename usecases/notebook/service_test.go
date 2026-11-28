package notebook_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bionis-labs/draft/domain"
	"github.com/bionis-labs/draft/usecases/notebook"
)

type fakePages struct {
	order    []string
	pages    map[string]domain.Page
	listErr  error
	saveErr  error
	saveCall int
}

func newFakePages(pages ...domain.Page) *fakePages {
	f := &fakePages{pages: map[string]domain.Page{}}
	for _, p := range pages {
		f.order = append(f.order, p.ID().String())
		f.pages[p.ID().String()] = p
	}
	return f
}

func (f *fakePages) List(context.Context) ([]domain.Page, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	out := make([]domain.Page, 0, len(f.order))
	for _, id := range f.order {
		out = append(out, f.pages[id])
	}
	return out, nil
}

func (f *fakePages) Get(_ context.Context, id domain.PageID) (domain.Page, error) {
	page, ok := f.pages[id.String()]
	if !ok {
		return domain.Page{}, domain.ErrNotFound
	}
	return page, nil
}

func (f *fakePages) Save(_ context.Context, page domain.Page) error {
	f.saveCall++
	if f.saveErr != nil {
		return f.saveErr
	}
	f.pages[page.ID().String()] = page
	return nil
}

func (f *fakePages) Reorder(_ context.Context, order []domain.PageID) error {
	f.order = f.order[:0]
	for _, id := range order {
		f.order = append(f.order, id.String())
	}
	return nil
}

func note(t *testing.T, id, text string) domain.Page {
	t.Helper()
	parsed, err := domain.ParsePageID(id)
	require.NoError(t, err)
	body, err := domain.ParseBody(text)
	require.NoError(t, err)
	return domain.NewNote(parsed).Edit(body)
}

func TestList_ReturnsPinnedPagesFirstThenStoreOrderWithTheirTitles(t *testing.T) {
	pages := newFakePages(note(t, "a", "primero\nx"), note(t, "b", "\nsegundo").Pin())
	service := notebook.New(pages)

	summaries, err := service.List(t.Context())

	require.NoError(t, err)
	require.Equal(t, []notebook.Summary{
		{ID: "b", Title: "segundo", Pinned: true, Syntax: "plain", Preview: "segundo"},
		{ID: "a", Title: "primero", Syntax: "plain", Preview: "primero\nx"},
	}, summaries)
}

func TestList_AnEmptyNotebookIsAnEmptyListNotNil(t *testing.T) {
	summaries, err := notebook.New(newFakePages()).List(t.Context())

	require.NoError(t, err)
	require.NotNil(t, summaries)
	require.Empty(t, summaries)
}

func TestList_ReportsAStoreFailure(t *testing.T) {
	pages := newFakePages()
	pages.listErr = errors.New("folder unreadable")

	_, err := notebook.New(pages).List(t.Context())

	require.ErrorContains(t, err, "folder unreadable")
}

func TestPinAndUnpin_ChangeOnlyThePinOfThePage(t *testing.T) {
	pages := newFakePages(note(t, "a", "hello"))
	service := notebook.New(pages)

	pinned, err := service.Pin(t.Context(), "a")
	require.NoError(t, err)
	require.True(t, pinned.Pinned)
	require.Equal(t, "hello", pages.pages["a"].Body().String())

	unpinned, err := service.Unpin(t.Context(), "a")
	require.NoError(t, err)
	require.False(t, unpinned.Pinned)
}

func TestPin_UnknownPageIsNotFoundAndNothingIsSaved(t *testing.T) {
	pages := newFakePages()

	_, err := notebook.New(pages).Pin(t.Context(), "missing")

	require.ErrorIs(t, err, domain.ErrNotFound)
	require.Zero(t, pages.saveCall)
}

func TestSetLook_OverridesThenClearsWithAnEmptyLook(t *testing.T) {
	pages := newFakePages(note(t, "a", "hello"))
	service := notebook.New(pages)

	set, err := service.SetLook(t.Context(), notebook.SetLookInput{PageID: "a", Look: "paper"})
	require.NoError(t, err)
	require.Equal(t, "paper", set.Look)

	cleared, err := service.SetLook(t.Context(), notebook.SetLookInput{PageID: "a"})
	require.NoError(t, err)
	require.Empty(t, cleared.Look)
}

func TestSetLook_UnknownLookIsInvalidAndNothingIsSaved(t *testing.T) {
	pages := newFakePages(note(t, "a", "hello"))

	_, err := notebook.New(pages).SetLook(t.Context(), notebook.SetLookInput{PageID: "a", Look: "not a look"})

	require.ErrorIs(t, err, domain.ErrInvalid)
	require.Zero(t, pages.saveCall)
}

func TestList_APinnedPageMovesToTheTopAndBackWhenUnpinned(t *testing.T) {
	pages := newFakePages(note(t, "a", "uno"), note(t, "b", "dos"), note(t, "c", "tres"))
	service := notebook.New(pages)

	_, err := service.Pin(t.Context(), "c")
	require.NoError(t, err)
	pinned, err := service.List(t.Context())
	require.NoError(t, err)
	require.Equal(t, []string{"c", "a", "b"}, summaryIDs(pinned))

	_, err = service.Unpin(t.Context(), "c")
	require.NoError(t, err)
	unpinned, err := service.List(t.Context())
	require.NoError(t, err)
	require.Equal(t, []string{"a", "b", "c"}, summaryIDs(unpinned))
}

func summaryIDs(summaries []notebook.Summary) []string {
	ids := make([]string, 0, len(summaries))
	for _, s := range summaries {
		ids = append(ids, s.ID)
	}
	return ids
}

func TestFind_ReturnsPagesMatchingEveryWordPinnedFirst(t *testing.T) {
	pages := newFakePages(
		note(t, "a", "Reunión semanal\nrevisar pagos"),
		note(t, "b", "lista de compras").Pin(),
		note(t, "c", "pagos del jueves\nreunion con Lina").Pin(),
	)
	service := notebook.New(pages)

	found, err := service.Find(t.Context(), "REUNION pagos")
	require.NoError(t, err)
	require.Equal(t, []string{"c", "a"}, summaryIDs(found))

	all, err := service.Find(t.Context(), "  ")
	require.NoError(t, err)
	require.Equal(t, []string{"b", "c", "a"}, summaryIDs(all))

	none, err := service.Find(t.Context(), "zzz")
	require.NoError(t, err)
	require.NotNil(t, none)
	require.Empty(t, none)
}

func TestSetSyntax_ChoosesPlainOrCodeAndRefusesAnythingElse(t *testing.T) {
	pages := newFakePages(note(t, "a", "{}"))
	service := notebook.New(pages)

	code, err := service.SetSyntax(t.Context(), notebook.SetSyntaxInput{PageID: "a", Syntax: "code"})
	require.NoError(t, err)
	require.Equal(t, "code", code.Syntax)

	saved := pages.saveCall
	_, err = service.SetSyntax(t.Context(), notebook.SetSyntaxInput{PageID: "a", Syntax: "markdown"})
	require.ErrorIs(t, err, domain.ErrInvalid)
	require.Equal(t, saved, pages.saveCall)
}

func TestMove_SwapsAPageWithItsNeighbourInTheSameGroupAndLeavesTheRestAlone(t *testing.T) {
	store := newFakePages(note(t, "a", "a"), note(t, "b", "b").Pin(), note(t, "c", "c"), note(t, "d", "d"))
	service := notebook.New(store)

	require.NoError(t, service.Move(t.Context(), notebook.MoveInput{PageID: "d", Step: -1}))

	require.Equal(t, []string{"a", "b", "d", "c"}, store.order)
}

func TestMove_AtTheEndOfItsGroupDoesNothingAndAnUnknownPageIsNotFound(t *testing.T) {
	store := newFakePages(note(t, "a", "a"), note(t, "b", "b"))
	service := notebook.New(store)

	require.NoError(t, service.Move(t.Context(), notebook.MoveInput{PageID: "a", Step: -1}))
	require.NoError(t, service.Move(t.Context(), notebook.MoveInput{PageID: "b", Step: 1}))
	missing := service.Move(t.Context(), notebook.MoveInput{PageID: "zzz", Step: 1})

	require.Equal(t, []string{"a", "b"}, store.order)
	require.ErrorIs(t, missing, domain.ErrNotFound)
}
