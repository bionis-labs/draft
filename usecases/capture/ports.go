package capture

import (
	"context"

	"github.com/bionis-labs/draft/domain"
)

type Pages interface {
	Get(ctx context.Context, id domain.PageID) (domain.Page, error)
	Save(ctx context.Context, page domain.Page) error
}

type IDs interface {
	NewID() string
}
