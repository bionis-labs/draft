package desktop

import (
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type dimmer struct {
	veil  func(on bool)
	raise func(on bool)
	kick  chan struct{}

	mu      sync.Mutex
	wanted  bool
	visible bool
	leaving bool
	onTop   bool
	veiled  bool
	raised  bool
}

func newDimmer(main *application.WebviewWindow) *dimmer {
	d := &dimmer{
		veil: func(on bool) {
			if on {
				showVeil()
			} else {
				hideVeil()
			}
		},
		raise: func(on bool) { main.SetAlwaysOnTop(on) },
		kick:  make(chan struct{}, 1),
	}
	go func() {
		for range d.kick {
			d.apply()
		}
	}()
	return d
}

func (d *dimmer) update(change func()) {
	d.mu.Lock()
	change()
	d.mu.Unlock()
	select {
	case d.kick <- struct{}{}:
	default:
	}
}

func (d *dimmer) setWanted(on bool) { d.update(func() { d.wanted = on }) }
func (d *dimmer) setVisible(on bool) {
	d.update(func() { d.visible = on; d.leaving = d.leaving && !on })
}
func (d *dimmer) setLeaving(on bool) { d.update(func() { d.leaving = on }) }
func (d *dimmer) setOnTop(on bool)   { d.update(func() { d.onTop = on }) }

func (d *dimmer) apply() {
	d.mu.Lock()
	defer d.mu.Unlock()
	shown := d.wanted && d.visible
	if dimming := shown && !d.leaving; dimming != d.veiled {
		d.veiled = dimming
		d.veil(dimming)
	}
	if raised := d.onTop || shown; raised != d.raised {
		d.raised = raised
		d.raise(raised)
	}
}

func (d *dimmer) isLeaving() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.leaving
}
