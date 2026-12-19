//go:build darwin

package desktop

import (
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	onActiveSpaceSelector     = "isOnActiveSpace"
	collectionBehaviorGetter  = "collectionBehavior"
	levelGetter               = "level"
	orderFrontRegardlessSel   = "orderFrontRegardless"
	behaviorMoveToActiveSpace = 1 << 1
	behaviorFullScreenAux     = 1 << 8
)

type nativeSpaces struct{ window *application.WebviewWindow }

func newSpaceProbe(window *application.WebviewWindow) spaceProbe { return nativeSpaces{window} }

func (n nativeSpaces) handle() objc.ID {
	return objc.ID(uintptr(unsafe.Pointer(n.window.NativeWindow())))
}

func (n nativeSpaces) state() spaceState {
	visible := n.window.IsVisible()
	return application.InvokeSyncWithResult(func() spaceState {
		window := n.handle()
		return spaceState{
			Visible:       visible,
			OnActiveSpace: objc.Send[bool](window, objc.RegisterName(onActiveSpaceSelector)),
			Behavior:      objc.Send[uint64](window, objc.RegisterName(collectionBehaviorGetter)),
			Level:         objc.Send[int64](window, objc.RegisterName(levelGetter)),
		}
	})
}

func (n nativeSpaces) pull() {
	application.InvokeSync(func() {
		window := n.handle()
		send(window, behaviorSelector, uint64(behaviorMoveToActiveSpace|behaviorFullScreenAux))
		send(window, orderFrontRegardlessSel)
	})
}
