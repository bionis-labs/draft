package themefs

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed skill/SKILL.md skill/example.json
var skillFiles embed.FS

const skillFolder = "skills/draft-themes"

func seedSkill(root string) error {
	target := filepath.Join(root, skillFolder)
	if err := os.MkdirAll(target, folderMode); err != nil {
		return fmt.Errorf("themefs: create %s: %w", target, err)
	}
	for _, name := range []string{"SKILL.md", "example.json"} {
		path := filepath.Join(target, name)
		if _, err := os.Stat(path); err == nil {
			continue
		} else if !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("themefs: check %s: %w", path, err)
		}
		data, err := skillFiles.ReadFile("skill/" + name)
		if err != nil {
			return fmt.Errorf("themefs: read embedded %s: %w", name, err)
		}
		if err := os.WriteFile(path, data, fileMode); err != nil {
			return fmt.Errorf("themefs: write %s: %w", path, err)
		}
	}
	return nil
}
