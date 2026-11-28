package trash

import (
	"context"
	"time"

	"github.com/bionis-labs/draft/domain"
)

type Pages interface {
	Trash(ctx context.Context, id domain.PageID, at time.Time) error
	Trashed(ctx context.Context) ([]domain.TrashedPage, error)
	Restore(ctx context.Context, id domain.PageID) error
	Purge(ctx context.Context, id domain.PageID) error
}
