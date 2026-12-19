//go:build !darwin

package desktop

import "github.com/wailsapp/wails/v3/pkg/application"

type everywhere struct{}

func newSpaceProbe(*application.WebviewWindow) spaceProbe { return everywhere{} }

func (everywhere) state() spaceState { return spaceState{OnActiveSpace: true} }

func (everywhere) pull() {}
