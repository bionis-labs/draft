package desktop

import (
	"context"
	"log/slog"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	watchEvery   = 20 * time.Second
	stallAfter   = 5 * time.Second
	suspendedGap = 3 * watchEvery
)

type watchdog struct {
	logger *slog.Logger
	last   time.Time
}

func watchMainThread(ctx context.Context, logger *slog.Logger) {
	w := &watchdog{logger: logger, last: time.Now()}
	Every(ctx, watchEvery, w.probe)
}

func (w *watchdog) probe() {
	started := time.Now()
	if gap := started.Sub(w.last); gap > suspendedGap {
		w.logger.Info("app was suspended or the machine slept", "gap", gap.Round(time.Second))
	}
	w.last = started

	done := make(chan struct{})
	go func() {
		application.InvokeSync(func() {})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(stallAfter):
		w.logger.Warn("main thread not responding", "after", stallAfter)
		<-done
		w.logger.Warn("main thread responding again", "stalled", time.Since(started).Round(time.Millisecond))
		w.last = time.Now()
	}
}
