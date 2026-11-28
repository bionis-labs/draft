package themefs

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bionis-labs/draft/domain"
	"github.com/bionis-labs/draft/usecases/themes"
)

const (
	themesFolder = "themes"
	extension    = ".json"
	folderMode   = 0o755
	fileMode     = 0o644
	sizeLimit    = 64 * 1024
)

type Dir struct {
	path string
}

type themeFile struct {
	Name   string            `json:"name"`
	Base   string            `json:"base"`
	Scheme string            `json:"scheme"`
	Font   string            `json:"font"`
	Colors map[string]string `json:"colors"`
}

func Open(root string) (*Dir, error) {
	dir := &Dir{path: filepath.Join(root, themesFolder)}
	if err := os.MkdirAll(dir.path, folderMode); err != nil {
		return nil, fmt.Errorf("themefs: create %s: %w", dir.path, err)
	}
	if err := seedSkill(root); err != nil {
		return nil, err
	}
	return dir, nil
}

func (d *Dir) List(_ context.Context) ([]domain.Theme, []themes.Problem, error) {
	entries, err := os.ReadDir(d.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("themefs: read %s: %w", d.path, err)
	}
	var found []domain.Theme
	var problems []themes.Problem
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || strings.HasPrefix(name, ".") || !strings.HasSuffix(name, extension) {
			continue
		}
		theme, err := d.read(name)
		if err != nil {
			problems = append(problems, themes.Problem{File: name, Reason: reasonOf(err)})
			continue
		}
		found = append(found, theme)
	}
	slices.SortFunc(found, func(a, b domain.Theme) int { return strings.Compare(a.ID().String(), b.ID().String()) })
	return found, problems, nil
}

func (d *Dir) read(name string) (domain.Theme, error) {
	data, err := os.ReadFile(filepath.Join(d.path, name))
	if err != nil {
		return domain.Theme{}, err
	}
	if len(data) > sizeLimit {
		return domain.Theme{}, domain.NewValidationError("file", "is larger than 64 KB")
	}
	var parsed themeFile
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&parsed); err != nil {
		return domain.Theme{}, domain.NewValidationError("json", err.Error())
	}
	return domain.NewTheme(domain.ThemeSpec{
		ID:     strings.TrimSuffix(name, extension),
		Name:   parsed.Name,
		Base:   parsed.Base,
		Scheme: parsed.Scheme,
		Font:   parsed.Font,
		Colors: parsed.Colors,
	})
}

func reasonOf(err error) string {
	if validation, ok := errors.AsType[*domain.ValidationError](err); ok {
		return validation.Field + " " + validation.Reason
	}
	return err.Error()
}
