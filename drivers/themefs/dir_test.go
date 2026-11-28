package themefs_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bionis-labs/draft/drivers/themefs"
)

func writeTheme(t *testing.T, root, name, text string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(root, "themes", name), []byte(text), 0o644))
}

func TestDir_ListsValidThemesByIdAndReportsTheBrokenOnes(t *testing.T) {
	root := t.TempDir()
	dir, err := themefs.Open(root)
	require.NoError(t, err)
	writeTheme(t, root, "zinc.json", `{"name": "Zinc", "colors": {"bg": "#101010"}}`)
	writeTheme(t, root, "amber.json", `{"base": "paper", "scheme": "light"}`)
	writeTheme(t, root, "broken.json", `{"colors": {"bg": "red"}}`)
	writeTheme(t, root, "typo.json", `{"colours": {}}`)
	writeTheme(t, root, "cyber.json", `{}`)
	writeTheme(t, root, "notes.txt", `ignored`)
	writeTheme(t, root, ".hidden.json", `{}`)

	found, problems, err := dir.List(t.Context())

	require.NoError(t, err)
	require.Len(t, found, 2)
	require.Equal(t, "amber", found[0].ID().String())
	require.Equal(t, "zinc", found[1].ID().String())
	require.Equal(t, "Zinc", found[1].Name())
	files := make([]string, len(problems))
	for i, problem := range problems {
		files[i] = problem.File
	}
	require.ElementsMatch(t, []string{"broken.json", "typo.json", "cyber.json"}, files)
}

func TestDir_ABigFileIsAProblemNotARead(t *testing.T) {
	root := t.TempDir()
	dir, err := themefs.Open(root)
	require.NoError(t, err)
	writeTheme(t, root, "huge.json", `{"name": "`+string(make([]byte, 70*1024))+`"}`)

	found, problems, err := dir.List(t.Context())

	require.NoError(t, err)
	require.Empty(t, found)
	require.Len(t, problems, 1)
}

func TestOpen_SeedsTheSkillOnceAndNeverOverwritesIt(t *testing.T) {
	root := t.TempDir()
	_, err := themefs.Open(root)
	require.NoError(t, err)
	skill := filepath.Join(root, "skills", "draft-themes", "SKILL.md")
	data, err := os.ReadFile(skill)
	require.NoError(t, err)
	require.Contains(t, string(data), "name: draft-themes")
	require.NoError(t, os.WriteFile(skill, []byte("mine"), 0o644))

	_, err = themefs.Open(root)

	require.NoError(t, err)
	kept, err := os.ReadFile(skill)
	require.NoError(t, err)
	require.Equal(t, "mine", string(kept))
}

func TestOpen_TheSeededExampleIsAValidTheme(t *testing.T) {
	root := t.TempDir()
	dir, err := themefs.Open(root)
	require.NoError(t, err)
	example, err := os.ReadFile(filepath.Join(root, "skills", "draft-themes", "example.json"))
	require.NoError(t, err)
	writeTheme(t, root, "example.json", string(example))

	found, problems, err := dir.List(t.Context())

	require.NoError(t, err)
	require.Empty(t, problems)
	require.Len(t, found, 1)
	require.Equal(t, "Solar Dusk", found[0].Name())
}
