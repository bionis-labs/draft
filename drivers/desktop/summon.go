package desktop

import (
	"fmt"
	"log/slog"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/bionis-labs/draft/usecases/settings"
)

type summoner struct {
	app    *application.App
	logger *slog.Logger
	toggle map[string]func()

	mu         sync.Mutex
	registered map[string]string
}

func newSummoner(app *application.App, logger *slog.Logger, toggle map[string]func()) *summoner {
	return &summoner{app: app, logger: logger, toggle: toggle, registered: map[string]string{}}
}

func (s *summoner) apply(summon settings.Summon) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, view := range []struct{ name, keys string }{{settings.Center, summon.Center}, {settings.Slab, summon.Slab}} {
		if err := s.bind(view.name, view.keys); err != nil {
			return err
		}
	}
	return nil
}

func (s *summoner) bind(name, keys string) error {
	old := s.registered[name]
	if old == keys {
		return nil
	}
	if old != "" {
		if err := s.app.GlobalShortcut.Unregister(old); err != nil {
			s.logger.Warn("summon shortcut not released", "shortcut", old, "error", err)
		}
		delete(s.registered, name)
	}
	if err := s.app.GlobalShortcut.Register(keys, s.toggle[name]); err != nil {
		if old != "" && s.app.GlobalShortcut.Register(old, s.toggle[name]) == nil {
			s.registered[name] = old
		}
		return fmt.Errorf("desktop: register %s: %w", keys, err)
	}
	s.registered[name] = keys
	s.logger.Info("summon shortcut registered", "view", name, "shortcut", keys)
	return nil
}
