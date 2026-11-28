package filestore

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/bionis-labs/draft/domain"
)

type stateFile struct {
	Order []string             `json:"order"`
	Pages map[string]pageMeta  `json:"pages"`
	Trash map[string]trashMeta `json:"trash"`

	Settings settingsMeta `json:"settings"`
}

type settingsMeta struct {
	DefaultLook    string `json:"defaultLook,omitzero"`
	CenterShortcut string `json:"centerShortcut,omitzero"`
	SlabShortcut   string `json:"slabShortcut,omitzero"`
}

type pageMeta struct {
	Pinned bool   `json:"pinned,omitzero"`
	Look   string `json:"look,omitzero"`
	Syntax string `json:"syntax,omitzero"`
	File   string `json:"file,omitzero"`
}

type trashMeta struct {
	Page pageMeta  `json:"page"`
	At   time.Time `json:"at"`
}

func emptyState() stateFile {
	return stateFile{Pages: map[string]pageMeta{}, Trash: map[string]trashMeta{}}
}

func loadState(path string) (stateFile, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return emptyState(), nil
	}
	if err != nil {
		return stateFile{}, fmt.Errorf("filestore: read state: %w", err)
	}
	state := emptyState()
	if err := json.Unmarshal(data, &state); err != nil {
		return stateFile{}, fmt.Errorf("filestore: state file is corrupt: %w", err)
	}
	if state.Pages == nil {
		state.Pages = map[string]pageMeta{}
	}
	if state.Trash == nil {
		state.Trash = map[string]trashMeta{}
	}
	return state, state.validate()
}

func (s stateFile) validate() error {
	if s.Settings.DefaultLook != "" {
		if _, err := domain.ParseLook(s.Settings.DefaultLook); err != nil {
			return fmt.Errorf("filestore: state file holds a bad default look: %w", err)
		}
	}
	for _, shortcut := range []string{s.Settings.CenterShortcut, s.Settings.SlabShortcut} {
		if shortcut == "" {
			continue
		}
		if _, err := domain.ParseShortcut(shortcut); err != nil {
			return fmt.Errorf("filestore: state file holds a bad shortcut: %w", err)
		}
	}
	for _, raw := range s.Order {
		if _, ok := s.Pages[raw]; !ok {
			return fmt.Errorf("filestore: state file orders page %q that it does not hold", raw)
		}
	}
	for raw := range s.Pages {
		if _, err := domain.ParsePageID(raw); err != nil {
			return fmt.Errorf("filestore: state file holds a bad page id: %w", err)
		}
	}
	for raw := range s.Trash {
		if _, err := domain.ParsePageID(raw); err != nil {
			return fmt.Errorf("filestore: state file holds a bad trashed page id: %w", err)
		}
	}
	return nil
}

func (s stateFile) encode() ([]byte, error) {
	return json.Marshal(s, jsontext.Multiline(true))
}

func metaOf(page domain.Page) pageMeta {
	meta := pageMeta{Pinned: page.IsPinned(), File: page.File().String()}
	if look, ok := page.LookOverride(); ok {
		meta.Look = look.String()
	}
	if syntax, ok := page.SyntaxSetting(); ok {
		meta.Syntax = syntax.String()
	}
	return meta
}

func (m pageMeta) build(id domain.PageID, body domain.Body) (domain.Page, error) {
	page := domain.NewNote(id)
	if m.File != "" {
		file, err := domain.ParseFilePath(m.File)
		if err != nil {
			return domain.Page{}, err
		}
		page = domain.NewFilePage(id, file, body)
	} else {
		page = page.Edit(body)
	}
	if m.Pinned {
		page = page.Pin()
	}
	if m.Look != "" {
		look, err := domain.ParseLook(m.Look)
		if err != nil {
			return domain.Page{}, err
		}
		page = page.WithLook(look)
	}
	if m.Syntax != "" {
		syntax, err := domain.ParseSyntax(m.Syntax)
		if err != nil {
			return domain.Page{}, err
		}
		page = page.WithSyntax(syntax)
	}
	return page, nil
}
