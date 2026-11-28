package themes

import (
	"context"

	"github.com/bionis-labs/draft/domain"
)

type Problem struct {
	File   string
	Reason string
}

type Source interface {
	List(ctx context.Context) ([]domain.Theme, []Problem, error)
}
