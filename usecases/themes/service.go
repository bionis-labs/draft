package themes

import (
	"context"
	"fmt"
)

type Service struct {
	source Source
}

func New(source Source) *Service {
	return &Service{source: source}
}

type ThemeView struct {
	ID     string
	Name   string
	Base   string
	Scheme string
	Font   string
	Colors map[string]string
}

type Listing struct {
	Themes   []ThemeView
	Problems []Problem
}

func (s *Service) List(ctx context.Context) (Listing, error) {
	found, problems, err := s.source.List(ctx)
	if err != nil {
		return Listing{}, fmt.Errorf("themes: list: %w", err)
	}
	listing := Listing{Themes: make([]ThemeView, 0, len(found)), Problems: problems}
	for _, theme := range found {
		listing.Themes = append(listing.Themes, ThemeView{
			ID:     theme.ID().String(),
			Name:   theme.Name(),
			Base:   theme.Base().String(),
			Scheme: theme.Scheme(),
			Font:   theme.Font(),
			Colors: theme.Colors(),
		})
	}
	return listing, nil
}
