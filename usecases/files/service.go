package files

import (
	"context"
	"fmt"

	"github.com/bionis-labs/draft/domain"
	"github.com/bionis-labs/draft/usecases/capture"
)

type Service struct {
	pages Pages
	disk  Disk
	ids   IDs
}

func New(pages Pages, disk Disk, ids IDs) *Service {
	return &Service{pages: pages, disk: disk, ids: ids}
}

type OpenInput struct {
	Path string
}

func (s *Service) Open(ctx context.Context, in OpenInput) (capture.PageView, error) {
	file, err := domain.ParseFilePath(in.Path)
	if err != nil {
		return capture.PageView{}, err
	}
	pages, err := s.pages.List(ctx)
	if err != nil {
		return capture.PageView{}, fmt.Errorf("files: list pages: %w", err)
	}
	if existing, open := domain.FindFilePage(pages, file); open {
		return capture.ViewOf(existing), nil
	}
	id, err := domain.ParsePageID(s.ids.NewID())
	if err != nil {
		return capture.PageView{}, fmt.Errorf("files: new page id: %w", err)
	}
	body, err := s.disk.Read(ctx, file)
	if err != nil {
		return capture.PageView{}, fmt.Errorf("files: read file: %w", err)
	}
	page := domain.NewFilePage(id, file, body)
	if err := s.pages.Save(ctx, page); err != nil {
		return capture.PageView{}, fmt.Errorf("files: save page: %w", err)
	}
	return capture.ViewOf(page), nil
}

func (s *Service) TakeDisk(ctx context.Context, pageID string) (capture.PageView, error) {
	id, err := domain.ParsePageID(pageID)
	if err != nil {
		return capture.PageView{}, err
	}
	page, err := s.pages.TakeDisk(ctx, id)
	if err != nil {
		return capture.PageView{}, fmt.Errorf("files: take the file's text: %w", err)
	}
	return capture.ViewOf(page), nil
}

type OverwriteInput struct {
	PageID string
	Body   string
}

func (s *Service) Overwrite(ctx context.Context, in OverwriteInput) (capture.PageView, error) {
	id, err := domain.ParsePageID(in.PageID)
	if err != nil {
		return capture.PageView{}, err
	}
	body, err := domain.ParseBody(in.Body)
	if err != nil {
		return capture.PageView{}, err
	}
	page, err := s.pages.Get(ctx, id)
	if err != nil {
		return capture.PageView{}, fmt.Errorf("files: load page: %w", err)
	}
	page = page.Edit(body)
	if err := s.pages.Overwrite(ctx, page); err != nil {
		return capture.PageView{}, fmt.Errorf("files: write the file: %w", err)
	}
	return capture.ViewOf(page.WithLink(domain.Linked)), nil
}

type SaveAsInput struct {
	PageID string
	Body   string
	Path   string
}

func (s *Service) SaveAs(ctx context.Context, in SaveAsInput) (capture.PageView, error) {
	id, err := domain.ParsePageID(in.PageID)
	if err != nil {
		return capture.PageView{}, err
	}
	body, err := domain.ParseBody(in.Body)
	if err != nil {
		return capture.PageView{}, err
	}
	file, err := domain.ParseFilePath(in.Path)
	if err != nil {
		return capture.PageView{}, err
	}
	pages, err := s.pages.List(ctx)
	if err != nil {
		return capture.PageView{}, fmt.Errorf("files: list pages: %w", err)
	}
	if _, open := domain.FindFilePage(pages, file); open {
		return capture.PageView{}, domain.NewValidationError("file", "is already open as another page")
	}
	page, err := s.pages.Get(ctx, id)
	if err != nil {
		return capture.PageView{}, fmt.Errorf("files: load page: %w", err)
	}
	if page.IsFile() {
		return capture.PageView{}, domain.NewValidationError("page", "is already a file")
	}
	page = page.AttachedTo(file).Edit(body)
	if err := s.pages.Save(ctx, page); err != nil {
		return capture.PageView{}, fmt.Errorf("files: keep the page: %w", err)
	}
	if err := s.pages.Overwrite(ctx, page); err != nil {
		return capture.PageView{}, fmt.Errorf("files: write the file: %w", err)
	}
	return capture.ViewOf(page.WithLink(domain.Linked)), nil
}

type SaveInput struct {
	PageID string
	Body   string
}

func (s *Service) Save(ctx context.Context, in SaveInput) (capture.PageView, error) {
	id, err := domain.ParsePageID(in.PageID)
	if err != nil {
		return capture.PageView{}, err
	}
	body, err := domain.ParseBody(in.Body)
	if err != nil {
		return capture.PageView{}, err
	}
	page, err := s.pages.Get(ctx, id)
	if err != nil {
		return capture.PageView{}, fmt.Errorf("files: load page: %w", err)
	}
	page = page.Edit(body)
	if err := s.pages.Commit(ctx, page); err != nil {
		return capture.PageView{}, fmt.Errorf("files: save the file: %w", err)
	}
	return capture.ViewOf(page.WithLink(domain.Linked).WithUnsaved(false)), nil
}
