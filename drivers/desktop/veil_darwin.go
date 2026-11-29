//go:build darwin

package desktop

import (
	"sync"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	veilStyleBorderless = 0
	veilBackingBuffered = 2
	veilLevel           = 2
	veilSpaceBehavior   = 1 | 16 | 256
	veilShade           = 0.58
	veilFade            = 90 * time.Millisecond
	veilFrame           = 8 * time.Millisecond
	veilBlack           = 0.0
	frameSelector       = "frame"
	initVeilSelector    = "initWithContentRect:styleMask:backing:defer:"
	screenCountSelector = "count"
	screenAtSelector    = "objectAtIndex:"
	screenListSelector  = "screens"
	allocSelector       = "alloc"
	blackSelector       = "colorWithWhite:alpha:"
	backgroundSelector  = "setBackgroundColor:"
	opaqueSelector      = "setOpaque:"
	shadowSelector      = "setHasShadow:"
	mouseSelector       = "setIgnoresMouseEvents:"
	levelSelector       = "setLevel:"
	behaviorSelector    = "setCollectionBehavior:"
	releasedSelector    = "setReleasedWhenClosed:"
	alphaSelector       = "setAlphaValue:"
	orderFrontSelector  = "orderFront:"
	orderOutSelector    = "orderOut:"
	closeSelector       = "close"
	releaseSelector     = "release"
)

type veilRect struct{ X, Y, Width, Height float64 }

var (
	veils        []objc.ID
	veilMu       sync.Mutex
	veilWanted   float64
	veilProgress float64
	veilRunning  bool
)

func send(id objc.ID, name string, args ...any) objc.ID {
	return id.Send(objc.RegisterName(name), args...)
}

func showVeil() { fadeVeil(1) }

func hideVeil() { fadeVeil(0) }

func fadeVeil(target float64) {
	veilMu.Lock()
	defer veilMu.Unlock()
	veilWanted = target
	if veilRunning {
		return
	}
	veilRunning = true
	go runVeilFade()
}

func runVeilFade() {
	last := time.Now()
	for {
		time.Sleep(veilFrame)
		now := time.Now()
		elapsed := now.Sub(last)
		last = now
		veilMu.Lock()
		fade := veilFade
		if veilProgress > veilWanted {
			fade = leaveFade
		}
		step := float64(elapsed) / float64(fade)
		switch {
		case veilProgress < veilWanted:
			veilProgress = min(veilProgress+step, veilWanted)
		case veilProgress > veilWanted:
			veilProgress = max(veilProgress-step, veilWanted)
		}
		paintVeil(veilProgress)
		done := veilProgress == veilWanted
		if done {
			veilRunning = false
		}
		veilMu.Unlock()
		if done {
			return
		}
	}
}

func paintVeil(progress float64) {
	application.InvokeSync(func() {
		if progress == 0 {
			closeVeils()
			return
		}
		if len(veils) == 0 {
			openVeils()
		}
		eased := progress * progress * (3 - 2*progress)
		for _, window := range veils {
			send(window, alphaSelector, eased)
		}
	})
}

func openVeils() {
	screens := send(objc.ID(objc.GetClass("NSScreen")), screenListSelector)
	count := objc.Send[uint64](screens, objc.RegisterName(screenCountSelector))
	for i := range count {
		screen := send(screens, screenAtSelector, i)
		veils = append(veils, newVeil(objc.Send[veilRect](screen, objc.RegisterName(frameSelector))))
	}
}

func newVeil(frame veilRect) objc.ID {
	allocated := send(objc.ID(objc.GetClass("NSWindow")), allocSelector)
	window := objc.Send[objc.ID](allocated, objc.RegisterName(initVeilSelector), frame, uint64(veilStyleBorderless), uint64(veilBackingBuffered), false)
	shade := objc.Send[objc.ID](objc.ID(objc.GetClass("NSColor")), objc.RegisterName(blackSelector), veilBlack, veilShade)
	send(window, releasedSelector, false)
	send(window, opaqueSelector, false)
	send(window, shadowSelector, false)
	send(window, backgroundSelector, shade)
	send(window, mouseSelector, true)
	send(window, levelSelector, int64(veilLevel))
	send(window, behaviorSelector, uint64(veilSpaceBehavior))
	send(window, alphaSelector, 0.0)
	send(window, orderFrontSelector, objc.ID(0))
	return window
}

func closeVeils() {
	for _, window := range veils {
		send(window, orderOutSelector, objc.ID(0))
		send(window, closeSelector)
		send(window, releaseSelector)
	}
	veils = nil
}
