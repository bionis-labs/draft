package notebook

import (
	"context"

	"github.com/bionis-labs/draft/domain"
)

type Pages interface {
	List(ctx context.Context) ([]domain.Page, error)
	Get(ctx context.Context, id domain.PageID) (domain.Page, error)
	Save(ctx context.Context, page domain.Page) error
	Reorder(ctx context.Context, order []domain.PageID) error
}
