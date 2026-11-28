package bridges_test

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bionis-labs/draft/bridges"
	"github.com/bionis-labs/draft/config"
	"github.com/bionis-labs/draft/domain"
	"github.com/bionis-labs/draft/usecases/capture"
	"github.com/bionis-labs/draft/usecases/files"
	"github.com/bionis-labs/draft/usecases/notebook"
)

var start = time.Date(2026, 11, 26, 22, 0, 0, 0, time.UTC)

func newDraft(t *testing.T, root string, clock *time.Time) *bridges.Draft {
	t.Helper()
	draft, err := bridges.New(
		config.Config{Root: root},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		bridges.WithClock(func() time.Time { return *clock }),
	)
	require.NoError(t, err)
	return draft
}

func TestDraft_AWholeDayOfCaptureSurvivesARestart(t *testing.T) {
	root := t.TempDir()
	clock := start
	draft := newDraft(t, root, &clock)
	ctx := t.Context()

	first, err := draft.Capture.NewPage(ctx)
	require.NoError(t, err)
	_, err = draft.Capture.Edit(ctx, capture.EditInput{PageID: first.ID, Body: "draft, ideas\n- abrir en menos de 100 ms"})
	require.NoError(t, err)
	_, err = draft.Notebook.Pin(ctx, first.ID)
	require.NoError(t, err)
	_, err = draft.Notebook.SetLook(ctx, notebook.SetLookInput{PageID: first.ID, Look: "cyber"})
	require.NoError(t, err)
	second, err := draft.Capture.NewPage(ctx)
	require.NoError(t, err)
	_, err = draft.Capture.Edit(ctx, capture.EditInput{PageID: second.ID, Body: "llamar a Lina 18:00"})
	require.NoError(t, err)

	restarted := newDraft(t, root, &clock)

	summaries, err := restarted.Notebook.List(ctx)
	require.NoError(t, err)
	require.Equal(t, []notebook.Summary{
		{ID: first.ID, Title: "draft, ideas", Pinned: true, Look: "cyber", Syntax: "plain", Preview: "draft, ideas\n- abrir en menos de 100 ms"},
		{ID: second.ID, Title: "llamar a Lina 18:00", Syntax: "plain", Preview: "llamar a Lina 18:00"},
	}, summaries)
}

func TestDraft_ADestroyedPageIsRecoverableForThirtyDaysThenSweptAway(t *testing.T) {
	clock := start
	draft := newDraft(t, t.TempDir(), &clock)
	ctx := t.Context()
	page, err := draft.Capture.NewPage(ctx)
	require.NoError(t, err)
	_, err = draft.Capture.Edit(ctx, capture.EditInput{PageID: page.ID, Body: "scratch"})
	require.NoError(t, err)

	require.NoError(t, draft.Trash.Destroy(ctx, page.ID))

	summaries, err := draft.Notebook.List(ctx)
	require.NoError(t, err)
	require.Empty(t, summaries)

	clock = start.Add(10 * 24 * time.Hour)
	destroyed, err := draft.Trash.Destroyed(ctx)
	require.NoError(t, err)
	require.Equal(t, 20, destroyed[0].DaysLeft)

	swept, err := draft.Trash.Sweep(ctx)
	require.NoError(t, err)
	require.Zero(t, swept)
	require.NoError(t, draft.Trash.Restore(ctx, page.ID))

	require.NoError(t, draft.Trash.Destroy(ctx, page.ID))
	clock = clock.Add(domain.TrashRetention)
	swept, err = draft.Trash.Sweep(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, swept)
	require.ErrorIs(t, draft.Trash.Restore(ctx, page.ID), domain.ErrNotFound)
}

func TestDraft_ARealFileOpensOnceAndOnlyWritesBackWhenSaved(t *testing.T) {
	clock := start
	draft := newDraft(t, t.TempDir(), &clock)
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), ".zshrc")
	require.NoError(t, os.WriteFile(path, []byte("alias ll='ls -lah'\n"), 0o644))

	opened, err := draft.Files.Open(ctx, files.OpenInput{Path: path})
	require.NoError(t, err)
	again, err := draft.Files.Open(ctx, files.OpenInput{Path: path})
	require.NoError(t, err)
	require.Equal(t, opened.ID, again.ID)
	require.Equal(t, ".zshrc", opened.Title)
	require.Equal(t, path, opened.File)

	edited := "alias ll='ls -lah'\nalias gs='git status -sb'\n"
	view, err := draft.Capture.Edit(ctx, capture.EditInput{PageID: opened.ID, Body: edited})
	require.NoError(t, err)
	require.True(t, view.Unsaved)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "alias ll='ls -lah'\n", string(data))

	saved, err := draft.Files.Save(ctx, files.SaveInput{PageID: opened.ID, Body: edited})
	require.NoError(t, err)
	require.False(t, saved.Unsaved)
	data, err = os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, edited, string(data))
}

func TestNew_ReportsACorruptNotebookInsteadOfStartingEmpty(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "state.json"), []byte("{not json"), 0o644))

	_, err := bridges.New(config.Config{Root: root}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	require.Error(t, err)
}
