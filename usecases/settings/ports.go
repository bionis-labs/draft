package settings

import (
	"context"

	"github.com/bionis-labs/draft/domain"
)

type Preferences interface {
	DefaultLook(ctx context.Context) (domain.Look, error)
	SetDefaultLook(ctx context.Context, look domain.Look) error
	SummonShortcuts(ctx context.Context) (center, slab domain.Shortcut, err error)
	SetSummonShortcuts(ctx context.Context, center, slab domain.Shortcut) error
}

type Autostart interface {
	Enabled(ctx context.Context) (bool, error)
	Set(ctx context.Context, on bool) error
}
