package memory

import (
	"context"
	"fmt"

	"github.com/bionis-labs/draft/domain"
)

func (s *Store) DefaultLook(context.Context) (domain.Look, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.defaultLook.IsZero() {
		return domain.Look{}, fmt.Errorf("memory: default look: %w", domain.ErrNotFound)
	}
	return s.defaultLook, nil
}

func (s *Store) SetDefaultLook(_ context.Context, look domain.Look) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.defaultLook = look
	return nil
}

func (s *Store) SummonShortcuts(context.Context) (domain.Shortcut, domain.Shortcut, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.center.IsZero() {
		return domain.Shortcut{}, domain.Shortcut{}, fmt.Errorf("memory: summon shortcuts: %w", domain.ErrNotFound)
	}
	return s.center, s.slab, nil
}

func (s *Store) SetSummonShortcuts(_ context.Context, center, slab domain.Shortcut) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.center, s.slab = center, slab
	return nil
}
