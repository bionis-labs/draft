package trash_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bionis-labs/draft/domain"
	"github.com/bionis-labs/draft/usecases/trash"
)

var now = time.Date(2026, 11, 26, 22, 0, 0, 0, time.UTC)

type fakePages struct {
	trashed    []domain.TrashedPage
	trashedAt  time.Time
	trashedID  string
	restoredID string
	purged     []string
	trashErr   error
	purgeErr   error
}

func (f *fakePages) Trash(_ context.Context, id domain.PageID, at time.Time) error {
	f.trashedID, f.trashedAt = id.String(), at
	return f.trashErr
}

func (f *fakePages) Trashed(context.Context) ([]domain.TrashedPage, error) { return f.trashed, nil }

func (f *fakePages) Restore(_ context.Context, id domain.PageID) error {
	f.restoredID = id.String()
	return nil
}

func (f *fakePages) Purge(_ context.Context, id domain.PageID) error {
	f.purged = append(f.purged, id.String())
	return f.purgeErr
}

func destroyedAt(t *testing.T, id, text string, at time.Time) domain.TrashedPage {
	t.Helper()
	parsed, err := domain.ParsePageID(id)
	require.NoError(t, err)
	body, err := domain.ParseBody(text)
	require.NoError(t, err)
	return domain.Trash(domain.NewNote(parsed).Edit(body), at)
}

func service(pages *fakePages) *trash.Service {
	return trash.New(pages, func() time.Time { return now })
}

func TestDestroy_TrashesThePageAtTheCurrentTime(t *testing.T) {
	pages := &fakePages{}

	require.NoError(t, service(pages).Destroy(t.Context(), "a"))

	require.Equal(t, "a", pages.trashedID)
	require.Equal(t, now, pages.trashedAt)
}

func TestDestroy_ReportsAMissingPageAndABadID(t *testing.T) {
	pages := &fakePages{trashErr: domain.ErrNotFound}

	require.ErrorIs(t, service(pages).Destroy(t.Context(), "a"), domain.ErrNotFound)
	require.ErrorIs(t, service(pages).Destroy(t.Context(), "../a"), domain.ErrInvalid)
}

func TestRestore_BringsThePageBack(t *testing.T) {
	pages := &fakePages{}

	require.NoError(t, service(pages).Restore(t.Context(), "a"))

	require.Equal(t, "a", pages.restoredID)
}

func TestDestroyed_ShowsTheDaysLeftOfEachPage(t *testing.T) {
	pages := &fakePages{trashed: []domain.TrashedPage{
		destroyedAt(t, "a", "viejo", now.Add(-24*time.Hour)),
		destroyedAt(t, "b", "reciente", now),
	}}

	views, err := service(pages).Destroyed(t.Context())

	require.NoError(t, err)
	require.Equal(t, []trash.DestroyedView{
		{ID: "a", Title: "viejo", DaysLeft: 29},
		{ID: "b", Title: "reciente", DaysLeft: 30},
	}, views)
}

func TestSweep_PurgesOnlyPagesPastThirtyDays(t *testing.T) {
	pages := &fakePages{trashed: []domain.TrashedPage{
		destroyedAt(t, "old", "x", now.Add(-domain.TrashRetention)),
		destroyedAt(t, "edge", "x", now.Add(-domain.TrashRetention+time.Second)),
		destroyedAt(t, "new", "x", now),
	}}

	purged, err := service(pages).Sweep(t.Context())

	require.NoError(t, err)
	require.Equal(t, 1, purged)
	require.Equal(t, []string{"old"}, pages.purged)
}

func TestSweep_StopsAtTheFirstPurgeFailureAndSaysHowManyWentFirst(t *testing.T) {
	pages := &fakePages{
		trashed:  []domain.TrashedPage{destroyedAt(t, "old", "x", now.Add(-domain.TrashRetention))},
		purgeErr: errors.New("permission denied"),
	}

	purged, err := service(pages).Sweep(t.Context())

	require.ErrorContains(t, err, "permission denied")
	require.Zero(t, purged)
}
