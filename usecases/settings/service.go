package settings

import (
	"context"
	"errors"
	"fmt"

	"github.com/bionis-labs/draft/domain"
)

type Service struct {
	prefs     Preferences
	autostart Autostart
}

func New(prefs Preferences, autostart Autostart) *Service {
	return &Service{prefs: prefs, autostart: autostart}
}

func (s *Service) DefaultLook(ctx context.Context) (string, error) {
	look, err := s.prefs.DefaultLook(ctx)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.InitialLook.String(), nil
	}
	if err != nil {
		return "", fmt.Errorf("settings: read default look: %w", err)
	}
	return look.String(), nil
}

func (s *Service) SetDefaultLook(ctx context.Context, raw string) (string, error) {
	look, err := domain.ParseLook(raw)
	if err != nil {
		return "", err
	}
	if err := s.prefs.SetDefaultLook(ctx, look); err != nil {
		return "", fmt.Errorf("settings: save default look: %w", err)
	}
	return look.String(), nil
}

const (
	Center = "center"
	Slab   = "slab"
)

type Summon struct {
	Center string
	Slab   string
}

func (s *Service) SummonShortcuts(ctx context.Context) (Summon, error) {
	center, slab, err := s.prefs.SummonShortcuts(ctx)
	if errors.Is(err, domain.ErrNotFound) {
		return defaultSummon(), nil
	}
	if err != nil {
		return Summon{}, fmt.Errorf("settings: read summon shortcuts: %w", err)
	}
	return Summon{Center: center.String(), Slab: slab.String()}, nil
}

func defaultSummon() Summon {
	return Summon{Center: domain.DefaultCenterShortcut, Slab: domain.DefaultSlabShortcut}
}

type SetShortcutInput struct {
	Which    string
	Shortcut string
}

func (s *Service) SetSummonShortcut(ctx context.Context, in SetShortcutInput) (Summon, error) {
	chosen, err := domain.ParseShortcut(in.Shortcut)
	if err != nil {
		return Summon{}, err
	}
	current, err := s.SummonShortcuts(ctx)
	if err != nil {
		return Summon{}, err
	}
	switch in.Which {
	case Center:
		current.Center = chosen.String()
	case Slab:
		current.Slab = chosen.String()
	default:
		return Summon{}, domain.NewValidationError("summon view", "is not center or slab")
	}
	if current.Center == current.Slab {
		return Summon{}, domain.NewValidationError("shortcut", "is already used for the other view")
	}
	return s.saveSummon(ctx, current)
}

func (s *Service) ResetSummonShortcuts(ctx context.Context) (Summon, error) {
	return s.saveSummon(ctx, defaultSummon())
}

func (s *Service) saveSummon(ctx context.Context, summon Summon) (Summon, error) {
	center, err := domain.ParseShortcut(summon.Center)
	if err != nil {
		return Summon{}, err
	}
	slab, err := domain.ParseShortcut(summon.Slab)
	if err != nil {
		return Summon{}, err
	}
	if err := s.prefs.SetSummonShortcuts(ctx, center, slab); err != nil {
		return Summon{}, fmt.Errorf("settings: save summon shortcuts: %w", err)
	}
	return summon, nil
}

func (s *Service) LaunchAtLogin(ctx context.Context) (bool, error) {
	on, err := s.autostart.Enabled(ctx)
	if err != nil {
		return false, fmt.Errorf("settings: read launch at login: %w", err)
	}
	return on, nil
}

func (s *Service) SetLaunchAtLogin(ctx context.Context, on bool) (bool, error) {
	if err := s.autostart.Set(ctx, on); err != nil {
		return false, fmt.Errorf("settings: set launch at login: %w", err)
	}
	return on, nil
}
