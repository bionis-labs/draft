package files

import (
	"context"

	"github.com/bionis-labs/draft/domain"
)

type Pages interface {
	List(ctx context.Context) ([]domain.Page, error)
	Get(ctx context.Context, id domain.PageID) (domain.Page, error)
	Save(ctx context.Context, page domain.Page) error
	TakeDisk(ctx context.Context, id domain.PageID) (domain.Page, error)
	Overwrite(ctx context.Context, page domain.Page) error
	Commit(ctx context.Context, page domain.Page) error
}

type Disk interface {
	Read(ctx context.Context, file domain.FilePath) (domain.Body, error)
}

type IDs interface {
	NewID() string
}
