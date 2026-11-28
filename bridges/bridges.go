package bridges

import (
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"time"

	"github.com/bionis-labs/draft/config"
	"github.com/bionis-labs/draft/drivers/autostart"
	"github.com/bionis-labs/draft/drivers/filestore"
	"github.com/bionis-labs/draft/drivers/system"
	"github.com/bionis-labs/draft/drivers/themefs"
	"github.com/bionis-labs/draft/usecases/capture"
	"github.com/bionis-labs/draft/usecases/files"
	"github.com/bionis-labs/draft/usecases/notebook"
	"github.com/bionis-labs/draft/usecases/settings"
	"github.com/bionis-labs/draft/usecases/themes"
	"github.com/bionis-labs/draft/usecases/transform"
	"github.com/bionis-labs/draft/usecases/trash"
)

type Draft struct {
	Capture   *capture.Service
	Notebook  *notebook.Service
	Trash     *trash.Service
	Files     *files.Service
	Settings  *settings.Service
	Themes    *themes.Service
	Transform *transform.Service
}

type options struct {
	now func() time.Time
}

type Option func(*options)

func WithClock(now func() time.Time) Option {
	return func(o *options) { o.now = now }
}

func New(cfg config.Config, logger *slog.Logger, opts ...Option) (*Draft, error) {
	chosen := options{now: system.Now}
	for _, opt := range opts {
		opt(&chosen)
	}
	store, err := filestore.Open(cfg.Root)
	if err != nil {
		return nil, fmt.Errorf("bridges: open the notebook: %w", err)
	}
	logger.Info("notebook opened", "root", cfg.Root)
	themeDir, err := themefs.Open(cfg.Root)
	if err != nil {
		return nil, fmt.Errorf("bridges: open the themes folder: %w", err)
	}
	ids := system.IDs{}
	return &Draft{
		Capture:   capture.New(store, ids),
		Notebook:  notebook.New(store),
		Trash:     trash.New(store, chosen.now),
		Files:     files.New(store, store, ids),
		Settings:  settings.New(store, loginLauncher(logger)),
		Themes:    themes.New(themeDir),
		Transform: transform.New(ids, chosen.now),
	}, nil
}

func loginLauncher(logger *slog.Logger) *autostart.Launcher {
	home, homeErr := os.UserHomeDir()
	executable, exeErr := os.Executable()
	if homeErr != nil || exeErr != nil {
		logger.Warn("launch at login is unavailable", "home", homeErr, "executable", exeErr)
		return autostart.New("", "", "unsupported")
	}
	return autostart.New(home, executable, runtime.GOOS)
}
