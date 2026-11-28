package filestore

import (
	"context"
	"fmt"

	"github.com/bionis-labs/draft/domain"
)

func (s *Store) DefaultLook(_ context.Context) (domain.Look, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state.Settings.DefaultLook == "" {
		return domain.Look{}, fmt.Errorf("filestore: default look: %w", domain.ErrNotFound)
	}
	return domain.ParseLook(s.state.Settings.DefaultLook)
}

func (s *Store) SetDefaultLook(_ context.Context, look domain.Look) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Settings.DefaultLook = look.String()
	return s.persist()
}

func (s *Store) SummonShortcuts(_ context.Context) (domain.Shortcut, domain.Shortcut, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	settings := s.state.Settings
	if settings.CenterShortcut == "" || settings.SlabShortcut == "" {
		return domain.Shortcut{}, domain.Shortcut{}, fmt.Errorf("filestore: summon shortcuts: %w", domain.ErrNotFound)
	}
	center, err := domain.ParseShortcut(settings.CenterShortcut)
	if err != nil {
		return domain.Shortcut{}, domain.Shortcut{}, err
	}
	slab, err := domain.ParseShortcut(settings.SlabShortcut)
	return center, slab, err
}

func (s *Store) SetSummonShortcuts(_ context.Context, center, slab domain.Shortcut) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Settings.CenterShortcut = center.String()
	s.state.Settings.SlabShortcut = slab.String()
	return s.persist()
}
