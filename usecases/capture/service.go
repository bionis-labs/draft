package capture

import (
	"context"
	"fmt"

	"github.com/bionis-labs/draft/domain"
)

type Service struct {
	pages Pages
	ids   IDs
}

func New(pages Pages, ids IDs) *Service {
	return &Service{pages: pages, ids: ids}
}

type PageView struct {
	ID      string
	Title   string
	Body    string
	Pinned  bool
	Look    string
	Syntax  string
	File    string
	Link    string
	Unsaved bool
}

type EditInput struct {
	PageID string
	Body   string
}

func (s *Service) NewPage(ctx context.Context) (PageView, error) {
	id, err := domain.ParsePageID(s.ids.NewID())
	if err != nil {
		return PageView{}, fmt.Errorf("capture: new page id: %w", err)
	}
	page := domain.NewNote(id)
	if err := s.pages.Save(ctx, page); err != nil {
		return PageView{}, fmt.Errorf("capture: save new page: %w", err)
	}
	return ViewOf(page), nil
}

func (s *Service) Edit(ctx context.Context, in EditInput) (PageView, error) {
	id, err := domain.ParsePageID(in.PageID)
	if err != nil {
		return PageView{}, err
	}
	body, err := domain.ParseBody(in.Body)
	if err != nil {
		return PageView{}, err
	}
	page, err := s.pages.Get(ctx, id)
	if err != nil {
		return PageView{}, fmt.Errorf("capture: load page: %w", err)
	}
	page = page.Edit(body)
	if err := s.pages.Save(ctx, page); err != nil {
		return PageView{}, fmt.Errorf("capture: save page: %w", err)
	}
	if page.IsFile() {
		if page, err = s.pages.Get(ctx, id); err != nil {
			return PageView{}, fmt.Errorf("capture: reload page: %w", err)
		}
	}
	return ViewOf(page), nil
}

func ViewOf(page domain.Page) PageView {
	view := PageView{
		ID:     page.ID().String(),
		Title:  page.Title(),
		Body:   page.Body().String(),
		Pinned: page.IsPinned(),
		Syntax: page.Syntax().String(),
		File:   page.File().String(),
	}
	if page.IsFile() {
		view.Link = page.Link().String()
		view.Unsaved = page.Unsaved()
	}
	if look, ok := page.LookOverride(); ok {
		view.Look = look.String()
	}
	return view
}

func (s *Service) Read(ctx context.Context, rawID string) (PageView, error) {
	id, err := domain.ParsePageID(rawID)
	if err != nil {
		return PageView{}, err
	}
	page, err := s.pages.Get(ctx, id)
	if err != nil {
		return PageView{}, fmt.Errorf("capture: load page: %w", err)
	}
	return ViewOf(page), nil
}

func (s *Service) Duplicate(ctx context.Context, rawID string) (PageView, error) {
	id, err := domain.ParsePageID(rawID)
	if err != nil {
		return PageView{}, err
	}
	source, err := s.pages.Get(ctx, id)
	if err != nil {
		return PageView{}, fmt.Errorf("capture: load page: %w", err)
	}
	copyID, err := domain.ParsePageID(s.ids.NewID())
	if err != nil {
		return PageView{}, fmt.Errorf("capture: new page id: %w", err)
	}
	page := domain.NewNote(copyID).Edit(source.Body()).WithSyntax(source.Syntax())
	if look, ok := source.LookOverride(); ok {
		page = page.WithLook(look)
	}
	if err := s.pages.Save(ctx, page); err != nil {
		return PageView{}, fmt.Errorf("capture: save copy: %w", err)
	}
	return ViewOf(page), nil
}
