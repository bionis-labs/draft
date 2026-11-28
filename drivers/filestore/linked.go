package filestore

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/bionis-labs/draft/domain"
)

func (s *Store) shadowPath(id domain.PageID) string {
	return filepath.Join(s.shadowDir, id.String()+bodyExt)
}

func (s *Store) workPath(id domain.PageID) string {
	return filepath.Join(s.workDir, id.String()+bodyExt)
}

func (s *Store) dropWork(id domain.PageID) error {
	if err := os.Remove(s.workPath(id)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

func readIfPresent(path string) ([]byte, bool, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return data, true, nil
}

func (s *Store) loadFile(id domain.PageID, meta pageMeta) (domain.Page, error) {
	disk, onDisk, err := readIfPresent(meta.File)
	if err != nil {
		return domain.Page{}, fmt.Errorf("filestore: read file of %s: %w", id, err)
	}
	shadow, kept, err := readIfPresent(s.shadowPath(id))
	if err != nil {
		return domain.Page{}, fmt.Errorf("filestore: read copy of %s: %w", id, err)
	}
	link := domain.Linked
	switch {
	case !onDisk && !kept:
		return domain.Page{}, fmt.Errorf("filestore: file of %s: %w", id, domain.ErrNotFound)
	case !onDisk:
		link = domain.Gone
	case !kept:
		shadow = disk
		if err := writeAtomic(s.shadowPath(id), shadow); err != nil {
			return domain.Page{}, fmt.Errorf("filestore: keep a copy of %s: %w", id, err)
		}
	case !bytes.Equal(disk, shadow):
		link = domain.Changed
	}
	text, unsaved := shadow, false
	if work, hasWork, err := readIfPresent(s.workPath(id)); err != nil {
		return domain.Page{}, fmt.Errorf("filestore: read edits of %s: %w", id, err)
	} else if hasWork && !bytes.Equal(work, shadow) {
		text, unsaved = work, true
	}
	body, err := domain.ParseBody(string(text))
	if err != nil {
		return domain.Page{}, err
	}
	page, err := meta.build(id, body)
	return page.WithLink(link).WithUnsaved(unsaved), err
}

func (s *Store) writeBody(page domain.Page) error {
	next := []byte(page.Body().String())
	if !page.IsFile() {
		return writeAtomic(filepath.Join(s.pagesDir, page.ID().String()+bodyExt), next)
	}
	return s.keepEdits(page, next)
}

func (s *Store) keepEdits(page domain.Page, next []byte) error {
	id := page.ID()
	shadow, kept, err := readIfPresent(s.shadowPath(id))
	if err != nil {
		return err
	}
	if !kept {
		disk, onDisk, err := readIfPresent(page.File().String())
		if err != nil {
			return err
		}
		shadow = next
		if onDisk {
			shadow = disk
		}
		if err := writeAtomic(s.shadowPath(id), shadow); err != nil {
			return err
		}
	}
	if bytes.Equal(next, shadow) {
		return s.dropWork(id)
	}
	return writeAtomic(s.workPath(id), next)
}

func (s *Store) Commit(_ context.Context, page domain.Page) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	meta, ok := s.state.Pages[page.ID().String()]
	if !ok || meta.File == "" {
		return fmt.Errorf("filestore: file page %s: %w", page.ID(), domain.ErrNotFound)
	}
	next := []byte(page.Body().String())
	disk, onDisk, err := readIfPresent(meta.File)
	if err != nil {
		return fmt.Errorf("filestore: read file of %s: %w", page.ID(), err)
	}
	shadow, kept, err := readIfPresent(s.shadowPath(page.ID()))
	if err != nil {
		return fmt.Errorf("filestore: read copy of %s: %w", page.ID(), err)
	}
	if onDisk && kept && !bytes.Equal(disk, shadow) && !bytes.Equal(disk, next) {
		return fmt.Errorf("%s changed on disk: %w", page.File().Name(), domain.ErrConflict)
	}
	return s.writeThrough(page, next)
}

func (s *Store) writeThrough(page domain.Page, next []byte) error {
	if err := writeAtomic(page.File().String(), next); err != nil {
		return domain.NewValidationError("file", "cannot be written, check that its folder still exists")
	}
	if err := writeAtomic(s.shadowPath(page.ID()), next); err != nil {
		return fmt.Errorf("filestore: keep a copy of %s: %w", page.ID(), err)
	}
	if err := s.dropWork(page.ID()); err != nil {
		return fmt.Errorf("filestore: drop edits of %s: %w", page.ID(), err)
	}
	return nil
}

func (s *Store) TakeDisk(_ context.Context, id domain.PageID) (domain.Page, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	meta, ok := s.state.Pages[id.String()]
	if !ok || meta.File == "" {
		return domain.Page{}, fmt.Errorf("filestore: file page %s: %w", id, domain.ErrNotFound)
	}
	disk, onDisk, err := readIfPresent(meta.File)
	if err != nil {
		return domain.Page{}, fmt.Errorf("filestore: read file of %s: %w", id, err)
	}
	if !onDisk {
		return domain.Page{}, fmt.Errorf("filestore: file of %s: %w", id, domain.ErrNotFound)
	}
	body, err := domain.ParseBody(string(disk))
	if err != nil {
		return domain.Page{}, err
	}
	if err := writeAtomic(s.shadowPath(id), disk); err != nil {
		return domain.Page{}, fmt.Errorf("filestore: keep a copy of %s: %w", id, err)
	}
	if err := s.dropWork(id); err != nil {
		return domain.Page{}, fmt.Errorf("filestore: drop edits of %s: %w", id, err)
	}
	return meta.build(id, body)
}

func (s *Store) Overwrite(_ context.Context, page domain.Page) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	meta, ok := s.state.Pages[page.ID().String()]
	if !ok || meta.File == "" {
		return fmt.Errorf("filestore: file page %s: %w", page.ID(), domain.ErrNotFound)
	}
	return s.writeThrough(page, []byte(page.Body().String()))
}
