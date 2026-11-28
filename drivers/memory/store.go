package memory

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/bionis-labs/draft/domain"
)

type Store struct {
	mu      sync.Mutex
	order   []string
	pages   map[string]domain.Page
	trashed map[string]domain.TrashedPage

	defaultLook domain.Look
	center      domain.Shortcut
	slab        domain.Shortcut
}

func NewStore() *Store {
	return &Store{pages: map[string]domain.Page{}, trashed: map[string]domain.TrashedPage{}}
}

func (s *Store) List(context.Context) ([]domain.Page, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pages := make([]domain.Page, 0, len(s.order))
	for _, raw := range s.order {
		pages = append(pages, s.pages[raw])
	}
	return pages, nil
}

func (s *Store) Get(_ context.Context, id domain.PageID) (domain.Page, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	page, ok := s.pages[id.String()]
	if !ok {
		return domain.Page{}, fmt.Errorf("memory: page %s: %w", id, domain.ErrNotFound)
	}
	return page, nil
}

func (s *Store) Save(_ context.Context, page domain.Page) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw := page.ID().String()
	if _, trashed := s.trashed[raw]; trashed {
		return fmt.Errorf("memory: page %s is in the trash: %w", raw, domain.ErrConflict)
	}
	if _, exists := s.pages[raw]; !exists {
		s.order = append(s.order, raw)
	}
	s.pages[raw] = page
	return nil
}

func (s *Store) Trash(_ context.Context, id domain.PageID, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw := id.String()
	page, ok := s.pages[raw]
	if !ok {
		return fmt.Errorf("memory: page %s: %w", id, domain.ErrNotFound)
	}
	delete(s.pages, raw)
	s.order = slices.DeleteFunc(s.order, func(o string) bool { return o == raw })
	s.trashed[raw] = domain.Trash(page, at.UTC())
	return nil
}

func (s *Store) Restore(_ context.Context, id domain.PageID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw := id.String()
	trashed, ok := s.trashed[raw]
	if !ok {
		return fmt.Errorf("memory: destroyed page %s: %w", id, domain.ErrNotFound)
	}
	delete(s.trashed, raw)
	s.pages[raw] = trashed.Page()
	s.order = append(s.order, raw)
	return nil
}

func (s *Store) Purge(_ context.Context, id domain.PageID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw := id.String()
	if _, ok := s.trashed[raw]; !ok {
		return fmt.Errorf("memory: destroyed page %s: %w", id, domain.ErrNotFound)
	}
	delete(s.trashed, raw)
	return nil
}

func (s *Store) Trashed(context.Context) ([]domain.TrashedPage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pages := make([]domain.TrashedPage, 0, len(s.trashed))
	for _, t := range s.trashed {
		pages = append(pages, t)
	}
	slices.SortFunc(pages, func(a, b domain.TrashedPage) int {
		return cmp.Or(a.At().Compare(b.At()), cmp.Compare(a.Page().ID().String(), b.Page().ID().String()))
	})
	return pages, nil
}

func (s *Store) TakeDisk(_ context.Context, id domain.PageID) (domain.Page, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	page, ok := s.pages[id.String()]
	if !ok || !page.IsFile() {
		return domain.Page{}, fmt.Errorf("memory: file page %s: %w", id, domain.ErrNotFound)
	}
	return page, nil
}

func (s *Store) Overwrite(_ context.Context, page domain.Page) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	known, ok := s.pages[page.ID().String()]
	if !ok || !known.IsFile() {
		return fmt.Errorf("memory: file page %s: %w", page.ID(), domain.ErrNotFound)
	}
	s.pages[page.ID().String()] = page
	return nil
}

func (s *Store) Commit(ctx context.Context, page domain.Page) error {
	return s.Overwrite(ctx, page)
}

func (s *Store) Reorder(_ context.Context, order []domain.PageID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := make([]string, len(order))
	for i, id := range order {
		next[i] = id.String()
	}
	if !slices.Equal(slices.Sorted(slices.Values(next)), slices.Sorted(slices.Values(s.order))) {
		return fmt.Errorf("memory: the new order does not hold the same pages: %w", domain.ErrConflict)
	}
	s.order = next
	return nil
}
