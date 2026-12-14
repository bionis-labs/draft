package logfile_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bionis-labs/draft/drivers/logfile"
)

type clock struct{ at time.Time }

func (c *clock) now() time.Time { return c.at }

func day(year int, month time.Month, d, hour int) time.Time {
	return time.Date(year, month, d, hour, 0, 0, 0, time.Local)
}

func names(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	var found []string
	for _, e := range entries {
		found = append(found, e.Name())
	}
	return found
}

func TestWriter_AppendsToTodaysFileAcrossRestarts(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "logs")
	c := &clock{at: day(2026, 12, 14, 9)}

	first, err := logfile.Open(dir, 7, c.now)
	require.NoError(t, err)
	_, err = first.Write([]byte("one\n"))
	require.NoError(t, err)
	require.NoError(t, first.Close())

	second, err := logfile.Open(dir, 7, c.now)
	require.NoError(t, err)
	_, err = second.Write([]byte("two\n"))
	require.NoError(t, err)
	require.NoError(t, second.Close())

	body, err := os.ReadFile(filepath.Join(dir, "draft-2026-12-14.log"))
	require.NoError(t, err)
	require.Equal(t, "one\ntwo\n", string(body))
}

func TestWriter_StartsANewFileWhenTheDayChanges(t *testing.T) {
	dir := t.TempDir()
	c := &clock{at: day(2026, 12, 14, 23)}
	w, err := logfile.Open(dir, 7, c.now)
	require.NoError(t, err)
	t.Cleanup(func() { _ = w.Close() })

	_, err = w.Write([]byte("late\n"))
	require.NoError(t, err)
	c.at = day(2026, 12, 15, 1)
	_, err = w.Write([]byte("early\n"))
	require.NoError(t, err)

	require.Equal(t, []string{"draft-2026-12-14.log", "draft-2026-12-15.log"}, names(t, dir))
}

func TestWriter_KeepsOnlyTheLastNDaysAndLeavesOtherFilesAlone(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"draft-2026-12-07.log", "draft-2026-12-08.log", "draft-2026-12-09.log", "notes.txt", "draft-latest.log"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644))
	}
	c := &clock{at: day(2026, 12, 14, 9)}

	w, err := logfile.Open(dir, 7, c.now)
	require.NoError(t, err)
	t.Cleanup(func() { _ = w.Close() })

	require.Equal(t, []string{"draft-2026-12-08.log", "draft-2026-12-09.log", "draft-2026-12-14.log", "draft-latest.log", "notes.txt"}, names(t, dir))
}

func TestOpen_RefusesToKeepNoDays(t *testing.T) {
	_, err := logfile.Open(t.TempDir(), 0, time.Now)

	require.ErrorContains(t, err, "at least 1 day")
}
