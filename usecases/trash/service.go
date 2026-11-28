package trash

import (
	"context"
	"fmt"
	"time"

	"github.com/bionis-labs/draft/domain"
)

type Service struct {
	pages Pages
	now   func() time.Time
}

func New(pages Pages, now func() time.Time) *Service {
	return &Service{pages: pages, now: now}
}

type DestroyedView struct {
	ID       string
	Title    string
	DaysLeft int
	File     string
}

func (s *Service) Destroy(ctx context.Context, rawID string) error {
	id, err := domain.ParsePageID(rawID)
	if err != nil {
		return err
	}
	if err := s.pages.Trash(ctx, id, s.now()); err != nil {
		return fmt.Errorf("trash: destroy page: %w", err)
	}
	return nil
}

func (s *Service) Restore(ctx context.Context, rawID string) error {
	id, err := domain.ParsePageID(rawID)
	if err != nil {
		return err
	}
	if err := s.pages.Restore(ctx, id); err != nil {
		return fmt.Errorf("trash: restore page: %w", err)
	}
	return nil
}

func (s *Service) Destroyed(ctx context.Context) ([]DestroyedView, error) {
	trashed, err := s.pages.Trashed(ctx)
	if err != nil {
		return nil, fmt.Errorf("trash: list destroyed pages: %w", err)
	}
	now := s.now()
	views := make([]DestroyedView, 0, len(trashed))
	for _, t := range trashed {
		page := t.Page()
		views = append(views, DestroyedView{
			ID:       page.ID().String(),
			Title:    page.Title(),
			DaysLeft: t.DaysLeft(now),
			File:     page.File().String(),
		})
	}
	return views, nil
}

func (s *Service) Sweep(ctx context.Context) (int, error) {
	trashed, err := s.pages.Trashed(ctx)
	if err != nil {
		return 0, fmt.Errorf("trash: list destroyed pages: %w", err)
	}
	now := s.now()
	purged := 0
	for _, t := range trashed {
		if !t.IsExpired(now) {
			continue
		}
		if err := s.pages.Purge(ctx, t.Page().ID()); err != nil {
			return purged, fmt.Errorf("trash: purge page: %w", err)
		}
		purged++
	}
	return purged, nil
}
