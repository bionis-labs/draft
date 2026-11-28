package desktop

import (
	"context"
	"time"
)

func Every(ctx context.Context, every time.Duration, task func()) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			task()
		}
	}
}
