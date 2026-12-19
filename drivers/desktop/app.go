package desktop

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/bionis-labs/draft/domain"
	"github.com/bionis-labs/draft/usecases/capture"
	"github.com/bionis-labs/draft/usecases/files"
	"github.com/bionis-labs/draft/usecases/notebook"
	"github.com/bionis-labs/draft/usecases/settings"
	"github.com/bionis-labs/draft/usecases/themes"
	"github.com/bionis-labs/draft/usecases/transform"
	"github.com/bionis-labs/draft/usecases/trash"
)

const (
	appName      = "Draft"
	instanceID   = "com.bionislabs.draft"
	windowHeight = 800
	windowName   = "draft"
	sweepEvery   = 24 * time.Hour
	hideSettle   = 120 * time.Millisecond

	filesDroppedEvent = "files-dropped"
	panelVisibleEvent = "panel-visible"
)

type Options struct {
	Capture   *capture.Service
	Notebook  *notebook.Service
	Trash     *trash.Service
	Files     *files.Service
	Settings  *settings.Service
	Themes    *themes.Service
	Transform *transform.Service
	Assets    fs.FS
	Logger    *slog.Logger
}

func Run(opts Options) error {
	var current atomic.Pointer[panel]
	pages := NewPages(opts)
	app := application.New(application.Options{
		Name:        appName,
		Description: "A very fast, very small notebook for scratch notes",
		Logger:      opts.Logger,
		Services:    []application.Service{application.NewService(pages)},
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(opts.Assets)},
		Mac:         application.MacOptions{ActivationPolicy: application.ActivationPolicyAccessory},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: instanceID,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				if s := current.Load(); s != nil {
					s.showLast()
				}
			},
		},
	})

	sweepTrash(opts)
	sweeping, stopSweeping := context.WithCancel(context.Background())
	defer stopSweeping()
	go Every(sweeping, sweepEvery, func() { sweepTrash(opts) })
	go watchMainThread(sweeping, opts.Logger)

	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             windowName,
		Title:            appName,
		Width:            slabWidth,
		Height:           windowHeight,
		Frameless:        true,
		DisableResize:    true,
		Hidden:           true,
		EnableFileDrop:   true,
		BackgroundColour: application.NewRGB(0x0B, 0x0C, 0x0E),
		Mac: application.MacWindow{
			WindowClass:        application.MacWindowClassPanel,
			PanelPreferences:   application.MacPanelPreferences{NonActivating: true},
			CollectionBehavior: application.MacWindowCollectionBehaviorMoveToActiveSpace | application.MacWindowCollectionBehaviorFullScreenAuxiliary,
		},
		URL: "/",
	})
	dim := newDimmer(window)
	s := &panel{app: app, window: window, logger: opts.Logger, dim: dim, spaces: newSpaceProbe(window)}
	pages.dim.Store(dim)
	current.Store(s)
	pages.panel.Store(s)

	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		opts.Logger.Info("window close hidden")
		s.hide()
		e.Cancel()
	})
	window.OnWindowEvent(events.Common.WindowFilesDropped, func(e *application.WindowEvent) {
		app.Event.Emit(filesDroppedEvent, e.Context().DroppedFiles())
	})
	report := func(visible bool) {
		app.Event.Emit(panelVisibleEvent, visible)
		dim.setVisible(visible)
	}
	window.OnWindowEvent(events.Common.WindowShow, func(*application.WindowEvent) {
		report(true)
	})
	window.OnWindowEvent(events.Common.WindowHide, func(*application.WindowEvent) {
		time.AfterFunc(hideSettle, func() { report(window.IsVisible()) })
	})
	window.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		s.showLast()
	})
	startSummon(app, opts, pages, s)
	addTray(app, s)

	opts.Logger.Info("draft running")
	if err := app.Run(); err != nil {
		return fmt.Errorf("desktop: run: %w", err)
	}
	opts.Logger.Info("draft stopped running")
	return nil
}

func sweepTrash(opts Options) {
	purged, err := opts.Trash.Sweep(context.Background())
	if err != nil {
		opts.Logger.Warn("could not sweep the trash", "error", err)
		return
	}
	opts.Logger.Info("trash swept", "purged", purged)
}

func startSummon(app *application.App, opts Options, pages *Pages, s *panel) {
	summoning := newSummoner(app, opts.Logger, map[string]func(){
		settings.Center: func() { s.toggle(Center) },
		settings.Slab:   func() { s.toggle(Slab) },
	})
	pages.summoner.Store(summoning)
	bindSummon(opts, summoning)
}

func bindSummon(opts Options, summoning *summoner) {
	summon, err := opts.Settings.SummonShortcuts(context.Background())
	if err != nil {
		opts.Logger.Warn("summon shortcuts not read, using the defaults", "error", err)
		summon = settings.Summon{Center: domain.DefaultCenterShortcut, Slab: domain.DefaultSlabShortcut}
	}
	if err := summoning.apply(summon); err != nil {
		opts.Logger.Warn("summon shortcut not registered", "error", err)
	}
}
