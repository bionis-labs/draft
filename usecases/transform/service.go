package transform

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/bionis-labs/draft/domain"
)

type Service struct {
	ids IDs
	now func() time.Time
}

func New(ids IDs, now func() time.Time) *Service {
	return &Service{ids: ids, now: now}
}

type RunInput struct {
	ID   string
	Text string
}

type Result struct {
	Text string
	Note string
}

func (s *Service) Formats() []Format {
	return slices.Clone(catalog)
}

func (s *Service) Run(_ context.Context, in RunInput) (Result, error) {
	text, err := domain.ParseBody(in.Text)
	if err != nil {
		return Result{}, err
	}
	raw := text.String()
	switch in.ID {
	case "format-json":
		return textResult(formatJSON(raw))
	case "minify-json":
		return textResult(minifyJSON(raw))
	case "sort-lines":
		return textResult(sortLines(raw), nil)
	case "dedupe-lines":
		return textResult(dedupeLines(raw), nil)
	case "trim-trailing":
		return textResult(trimTrailing(raw), nil)
	case "uppercase":
		return textResult(upper(raw), nil)
	case "lowercase":
		return textResult(lower(raw), nil)
	case "code-fence":
		return textResult(codeFence(raw), nil)
	case "toggle-checklist":
		return textResult(toggleChecklist(raw), nil)
	case "insert-date":
		return Result{Text: s.now().Format(time.DateOnly)}, nil
	case "insert-id":
		return Result{Text: s.ids.NewID()}, nil
	case "count":
		return Result{Note: count(raw)}, nil
	case "copy-markdown":
		return textResult(asMarkdown(raw), nil)
	}
	return Result{}, fmt.Errorf("transform: %q is not a format: %w", in.ID, domain.ErrNotFound)
}

func textResult(text string, err error) (Result, error) {
	if err != nil {
		return Result{}, err
	}
	return Result{Text: text}, nil
}
