package desktop

import (
	"github.com/wailsapp/wails/v3/pkg/application"
)

type Placement int32

const (
	Center Placement = iota
	Slab
)

const (
	slabWidth = 380

	centerWidthShare  = 0.4
	centerHeightShare = 0.6
	centerMinWidth    = 640
	centerMaxWidth    = 880
	centerMinHeight   = 480
	centerMaxHeight   = 760
)

func BoundsFor(placement Placement, workArea application.Rect) application.Rect {
	if placement == Slab {
		return SlabBounds(workArea)
	}
	return CenterBounds(workArea)
}

func SlabBounds(workArea application.Rect) application.Rect {
	width := min(slabWidth, workArea.Width)
	return application.Rect{
		X:      workArea.X + workArea.Width - width,
		Y:      workArea.Y,
		Width:  width,
		Height: workArea.Height,
	}
}

func CenterBounds(workArea application.Rect) application.Rect {
	width := min(workArea.Width, clamp(int(float64(workArea.Width)*centerWidthShare), centerMinWidth, centerMaxWidth))
	height := min(workArea.Height, clamp(int(float64(workArea.Height)*centerHeightShare), centerMinHeight, centerMaxHeight))
	return application.Rect{
		X:      workArea.X + (workArea.Width-width)/2,
		Y:      workArea.Y + (workArea.Height-height)/2,
		Width:  width,
		Height: height,
	}
}

func clamp(value, low, high int) int {
	return max(low, min(high, value))
}
