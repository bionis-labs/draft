package notebook

import (
	"context"
	"fmt"
	"slices"

	"github.com/bionis-labs/draft/domain"
)

type Service struct {
	pages Pages
}

func New(pages Pages) *Service {
	return &Service{pages: pages}
}

type Summary struct {
	ID      string
	Title   string
	Pinned  bool
	Look    string
	Syntax  string
	Preview string
	File    string
	Link    string
}

type SetSyntaxInput struct {
	PageID string
	Syntax string
}

type SetLookInput struct {
	PageID string
	Look   string
}

func (s *Service) List(ctx context.Context) ([]Summary, error) {
	pages, err := s.pages.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("notebook: list pages: %w", err)
	}
	summaries := make([]Summary, 0, len(pages))
	for _, page := range domain.PinnedFirst(pages) {
		summaries = append(summaries, summaryOf(page))
	}
	return summaries, nil
}

func (s *Service) Find(ctx context.Context, query string) ([]Summary, error) {
	pages, err := s.pages.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("notebook: list pages: %w", err)
	}
	summaries := make([]Summary, 0, len(pages))
	for _, page := range domain.PinnedFirst(pages) {
		if page.Matches(query) {
			summaries = append(summaries, summaryOf(page))
		}
	}
	return summaries, nil
}

func (s *Service) SetSyntax(ctx context.Context, in SetSyntaxInput) (Summary, error) {
	syntax, err := domain.ParseSyntax(in.Syntax)
	if err != nil {
		return Summary{}, err
	}
	return s.change(ctx, in.PageID, func(p domain.Page) domain.Page { return p.WithSyntax(syntax) })
}

func (s *Service) Pin(ctx context.Context, rawID string) (Summary, error) {
	return s.change(ctx, rawID, domain.Page.Pin)
}

func (s *Service) Unpin(ctx context.Context, rawID string) (Summary, error) {
	return s.change(ctx, rawID, domain.Page.Unpin)
}

func (s *Service) SetLook(ctx context.Context, in SetLookInput) (Summary, error) {
	if in.Look == "" {
		return s.change(ctx, in.PageID, domain.Page.WithDefaultLook)
	}
	look, err := domain.ParseLook(in.Look)
	if err != nil {
		return Summary{}, err
	}
	return s.change(ctx, in.PageID, func(p domain.Page) domain.Page { return p.WithLook(look) })
}

func (s *Service) change(ctx context.Context, rawID string, behave func(domain.Page) domain.Page) (Summary, error) {
	id, err := domain.ParsePageID(rawID)
	if err != nil {
		return Summary{}, err
	}
	page, err := s.pages.Get(ctx, id)
	if err != nil {
		return Summary{}, fmt.Errorf("notebook: load page: %w", err)
	}
	page = behave(page)
	if err := s.pages.Save(ctx, page); err != nil {
		return Summary{}, fmt.Errorf("notebook: save page: %w", err)
	}
	return summaryOf(page), nil
}

func summaryOf(page domain.Page) Summary {
	summary := Summary{
		ID:      page.ID().String(),
		Title:   page.Title(),
		Pinned:  page.IsPinned(),
		Syntax:  page.Syntax().String(),
		Preview: page.Body().Preview(),
		File:    page.File().String(),
	}
	if page.IsFile() {
		summary.Link = page.Link().String()
	}
	if look, ok := page.LookOverride(); ok {
		summary.Look = look.String()
	}
	return summary
}

type MoveInput struct {
	PageID string
	Step   int
}

func (s *Service) Move(ctx context.Context, in MoveInput) error {
	id, err := domain.ParsePageID(in.PageID)
	if err != nil {
		return err
	}
	pages, err := s.pages.List(ctx)
	if err != nil {
		return fmt.Errorf("notebook: list pages: %w", err)
	}
	if !slices.ContainsFunc(pages, func(p domain.Page) bool { return p.ID() == id }) {
		return fmt.Errorf("notebook: page %s: %w", id, domain.ErrNotFound)
	}
	order, moved := domain.MovedOrder(pages, id, in.Step)
	if !moved {
		return nil
	}
	if err := s.pages.Reorder(ctx, order); err != nil {
		return fmt.Errorf("notebook: reorder pages: %w", err)
	}
	return nil
}
