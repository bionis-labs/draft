package filestore

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/bionis-labs/draft/domain"
)

func (s *Store) Trash(_ context.Context, id domain.PageID, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw := id.String()
	meta, ok := s.state.Pages[raw]
	if !ok {
		return fmt.Errorf("filestore: page %s: %w", raw, domain.ErrNotFound)
	}
	if meta.File == "" {
		if err := os.Rename(filepath.Join(s.pagesDir, raw+bodyExt), filepath.Join(s.trashDir, raw+bodyExt)); err != nil {
			return fmt.Errorf("filestore: move %s to the trash: %w", raw, err)
		}
	}
	delete(s.bodies, filepath.Join(s.pagesDir, raw+bodyExt))
	delete(s.state.Pages, raw)
	s.removeFromOrder(raw)
	s.state.Trash[raw] = trashMeta{Page: meta, At: at.UTC()}
	return s.persist()
}

func (s *Store) Restore(_ context.Context, id domain.PageID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw := id.String()
	trashed, ok := s.state.Trash[raw]
	if !ok {
		return fmt.Errorf("filestore: destroyed page %s: %w", raw, domain.ErrNotFound)
	}
	if trashed.Page.File == "" {
		if err := os.Rename(filepath.Join(s.trashDir, raw+bodyExt), filepath.Join(s.pagesDir, raw+bodyExt)); err != nil {
			return fmt.Errorf("filestore: restore %s from the trash: %w", raw, err)
		}
	}
	delete(s.state.Trash, raw)
	s.state.Pages[raw] = trashed.Page
	s.state.Order = append(s.state.Order, raw)
	return s.persist()
}

func (s *Store) Purge(_ context.Context, id domain.PageID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw := id.String()
	trashed, ok := s.state.Trash[raw]
	if !ok {
		return fmt.Errorf("filestore: destroyed page %s: %w", raw, domain.ErrNotFound)
	}
	kept := []string{filepath.Join(s.trashDir, raw+bodyExt)}
	if trashed.Page.File != "" {
		kept = []string{s.shadowPath(id), s.workPath(id)}
	}
	for _, path := range kept {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("filestore: remove %s from the trash: %w", raw, err)
		}
	}
	delete(s.bodies, filepath.Join(s.trashDir, raw+bodyExt))
	delete(s.state.Trash, raw)
	return s.persist()
}

func (s *Store) Trashed(_ context.Context) ([]domain.TrashedPage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pages := make([]domain.TrashedPage, 0, len(s.state.Trash))
	for raw, trashed := range s.state.Trash {
		id, err := domain.ParsePageID(raw)
		if err != nil {
			return nil, err
		}
		body := domain.Body{}
		if trashed.Page.File == "" {
			if body, err = s.readBody(id, s.trashDir); err != nil {
				return nil, err
			}
		}
		page, err := trashed.Page.build(id, body)
		if err != nil {
			return nil, err
		}
		pages = append(pages, domain.Trash(page, trashed.At))
	}
	slices.SortFunc(pages, func(a, b domain.TrashedPage) int {
		return cmp.Or(a.At().Compare(b.At()), cmp.Compare(a.Page().ID().String(), b.Page().ID().String()))
	})
	return pages, nil
}
