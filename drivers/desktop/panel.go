package desktop

import (
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type panel struct {
	app    *application.App
	window *application.WebviewWindow
	logger *slog.Logger
	last   atomic.Int32
	dim    *dimmer
	spaces spaceProbe
	leave  atomic.Int32
}

const (
	leaveFade         = 60 * time.Millisecond
	panelLeavingEvent = "panel-leaving"
)

func (p *panel) show(placement Placement) {
	p.logger.Info("panel shown", "placement", placement)
	p.last.Store(int32(placement))
	ticket := p.leave.Add(1)
	p.dim.setLeaving(false)
	p.app.Event.Emit(panelLeavingEvent, false)
	p.place(placement)
	p.window.Show()
	p.window.Focus()
	p.checkLanded(ticket, false)
}

func (p *panel) hide() {
	p.logger.Info("panel hidden")
	ticket := p.leave.Add(1)
	p.dim.setLeaving(true)
	p.app.Event.Emit(panelLeavingEvent, true)
	time.AfterFunc(leaveFade, func() {
		if p.leave.Load() == ticket {
			p.window.Hide()
		}
	})
}

func (p *panel) showLast() { p.show(Placement(p.last.Load())) }

func (p *panel) toggle(placement Placement) {
	visible, focused := p.window.IsVisible(), p.window.IsFocused()
	current := Placement(p.last.Load())
	p.logger.Info("summon shortcut pressed", "placement", placement, "visible", visible, "focused", focused, "current", current)
	if visible && focused && current == placement && !p.dim.isLeaving() {
		p.hide()
		return
	}
	p.show(placement)
}

func (p *panel) place(placement Placement) {
	screen := p.app.Screen.GetPrimary()
	if screen == nil {
		p.logger.Warn("no primary screen, keeping the window where it is")
		return
	}
	bounds := BoundsFor(placement, screen.WorkArea)
	p.window.SetBounds(bounds)
	p.logger.Debug("panel placed", "placement", placement, "workArea", screen.WorkArea, "bounds", bounds, "actual", p.window.Bounds())
}
