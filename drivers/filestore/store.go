package filestore

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/bionis-labs/draft/domain"
)

const (
	pagesFolder  = "pages"
	trashFolder  = "trash"
	shadowFolder = "shadow"
	workFolder   = "work"
	stateName    = "state.json"
	bodyExt      = ".txt"
	folderMode   = 0o755
)

type Store struct {
	mu        sync.Mutex
	pagesDir  string
	trashDir  string
	shadowDir string
	workDir   string
	statePath string
	state     stateFile
	bodies    map[string]cachedBody
}

func Open(root string) (*Store, error) {
	s := &Store{
		pagesDir:  filepath.Join(root, pagesFolder),
		trashDir:  filepath.Join(root, trashFolder),
		shadowDir: filepath.Join(root, shadowFolder),
		workDir:   filepath.Join(root, workFolder),
		statePath: filepath.Join(root, stateName),
		bodies:    map[string]cachedBody{},
	}
	for _, dir := range []string{s.pagesDir, s.trashDir, s.shadowDir, s.workDir} {
		if err := os.MkdirAll(dir, folderMode); err != nil {
			return nil, fmt.Errorf("filestore: create %s: %w", dir, err)
		}
	}
	state, err := loadState(s.statePath)
	if err != nil {
		return nil, err
	}
	s.state = state
	return s, nil
}

func (s *Store) List(_ context.Context) ([]domain.Page, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pages := make([]domain.Page, 0, len(s.state.Order))
	for _, raw := range s.state.Order {
		page, err := s.load(raw)
		if errors.Is(err, domain.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		pages = append(pages, page)
	}
	return pages, nil
}

func (s *Store) Get(_ context.Context, id domain.PageID) (domain.Page, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load(id.String())
}

func (s *Store) Save(_ context.Context, page domain.Page) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw := page.ID().String()
	if _, trashed := s.state.Trash[raw]; trashed {
		return fmt.Errorf("filestore: page %s is in the trash: %w", raw, domain.ErrConflict)
	}
	if err := s.writeBody(page); err != nil {
		return fmt.Errorf("filestore: save body of %s: %w", raw, err)
	}
	meta := metaOf(page)
	known, exists := s.state.Pages[raw]
	if exists && known == meta {
		return nil
	}
	if exists && known.File == "" && meta.File != "" {
		s.dropNoteBody(page.ID())
	}
	if !exists {
		s.state.Order = append(s.state.Order, raw)
	}
	s.state.Pages[raw] = meta
	return s.persist()
}

func (s *Store) dropNoteBody(id domain.PageID) {
	path := filepath.Join(s.pagesDir, id.String()+bodyExt)
	delete(s.bodies, path)
	_ = os.Remove(path)
}

func (s *Store) Read(_ context.Context, file domain.FilePath) (domain.Body, error) {
	if info, err := os.Stat(file.String()); err == nil && info.IsDir() {
		return domain.Body{}, domain.NewValidationError("file", "is a folder")
	}
	data, err := os.ReadFile(file.String())
	if errors.Is(err, fs.ErrNotExist) {
		return domain.Body{}, fmt.Errorf("filestore: %s: %w", file.Name(), domain.ErrNotFound)
	}
	if err != nil {
		return domain.Body{}, fmt.Errorf("filestore: read %s: %w", file.Name(), err)
	}
	return domain.ParseBody(string(data))
}

func (s *Store) load(raw string) (domain.Page, error) {
	meta, ok := s.state.Pages[raw]
	if !ok {
		return domain.Page{}, fmt.Errorf("filestore: page %s: %w", raw, domain.ErrNotFound)
	}
	id, err := domain.ParsePageID(raw)
	if err != nil {
		return domain.Page{}, err
	}
	if meta.File != "" {
		return s.loadFile(id, meta)
	}
	body, err := s.readBody(id, s.pagesDir)
	if err != nil {
		return domain.Page{}, err
	}
	return meta.build(id, body)
}

func (s *Store) readBody(id domain.PageID, folder string) (domain.Body, error) {
	path := filepath.Join(folder, id.String()+bodyExt)
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return domain.Body{}, fmt.Errorf("filestore: body of %s: %w", id, domain.ErrNotFound)
	}
	if err != nil {
		return domain.Body{}, fmt.Errorf("filestore: read body of %s: %w", id, err)
	}
	if hit, ok := s.bodies[path]; ok && hit.matches(info) {
		return hit.body, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return domain.Body{}, fmt.Errorf("filestore: read body of %s: %w", id, err)
	}
	body, err := domain.ParseBody(string(data))
	if err != nil {
		return domain.Body{}, err
	}
	s.bodies[path] = cachedBody{modified: info.ModTime(), size: info.Size(), body: body}
	return body, nil
}

func (s *Store) persist() error {
	data, err := s.state.encode()
	if err != nil {
		return fmt.Errorf("filestore: encode state: %w", err)
	}
	if err := writeAtomic(s.statePath, data); err != nil {
		return fmt.Errorf("filestore: save state: %w", err)
	}
	return nil
}

func (s *Store) removeFromOrder(raw string) {
	s.state.Order = slices.DeleteFunc(s.state.Order, func(o string) bool { return o == raw })
}

type cachedBody struct {
	modified time.Time
	size     int64
	body     domain.Body
}

func (c cachedBody) matches(info fs.FileInfo) bool {
	return c.size == info.Size() && c.modified.Equal(info.ModTime())
}

func (s *Store) Reorder(_ context.Context, order []domain.PageID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := make([]string, len(order))
	for i, id := range order {
		next[i] = id.String()
	}
	if len(next) != len(s.state.Order) || !slices.Equal(slices.Sorted(slices.Values(next)), slices.Sorted(slices.Values(s.state.Order))) {
		return fmt.Errorf("filestore: the new order does not hold the same pages: %w", domain.ErrConflict)
	}
	s.state.Order = next
	return s.persist()
}
