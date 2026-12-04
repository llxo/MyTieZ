//go:build darwin && !ios

package sys

import (
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego/objc"
)

const (
	nsEventMaskLeftMouseDown  uintptr = 1 << 1
	nsEventMaskRightMouseDown uintptr = 1 << 3
	nsEventMaskOtherMouseDown uintptr = 1 << 25
)

type outsideWatchState struct {
	hwnd      uintptr
	onOutside func()
}

var (
	outsideWatchOnce  sync.Once
	outsideWatchReady bool
	outsideWatchBlock objc.Block
	outsideWatchToken objc.ID
	activeOutsideHook atomic.Pointer[outsideWatchState]
)

// SetWindowNoActivate toggles whether an NSPanel only becomes key when a view
// explicitly requires keyboard input, keeping card clicks non-activating.
func SetWindowNoActivate(hwnd uintptr, on bool) {
	if hwnd == 0 || ensureDarwinLibs() != nil {
		return
	}
	withAutoreleasePool(func() {
		panel := objc.ID(hwnd)
		sel := cachedSel("setBecomesKeyOnlyIfNeeded:")
		if byte(objcSend(panel, cachedSel("respondsToSelector:"), uintptr(sel))) == 0 {
			return
		}
		var v uintptr
		if on {
			v = 1
		}
		objcSend(panel, sel, v)
	})
}

func ensureOutsideWatchMonitor() bool {
	outsideWatchOnce.Do(func() {
		if ensureDarwinLibs() != nil {
			return
		}
		withAutoreleasePool(func() {
			cls := cachedClass("NSEvent")
			if cls == 0 {
				return
			}
			outsideWatchBlock = objc.NewBlock(func(_ objc.Block, _ objc.ID) {
				state := activeOutsideHook.Load()
				if state != nil && state.onOutside != nil {
					state.onOutside()
				}
			})
			mask := nsEventMaskLeftMouseDown | nsEventMaskRightMouseDown | nsEventMaskOtherMouseDown
			token := objcSend(
				objc.ID(cls),
				cachedSel("addGlobalMonitorForEventsMatchingMask:handler:"),
				mask,
				uintptr(outsideWatchBlock),
			)
			if token == 0 {
				return
			}
			outsideWatchToken = objcSend(token, cachedSel("retain"))
			outsideWatchReady = true
		})
	})
	return outsideWatchReady
}

// StartOutsideClickWatch invokes onOutside whenever a mouse button is pressed
// outside the application's windows while the non-activating panel is open.
func StartOutsideClickWatch(hwnd uintptr, onOutside func()) (func(), bool) {
	if hwnd == 0 || onOutside == nil || !ensureOutsideWatchMonitor() {
		return func() {}, false
	}
	state := &outsideWatchState{
		hwnd:      hwnd,
		onOutside: onOutside,
	}
	activeOutsideHook.Store(state)
	return func() {
		activeOutsideHook.CompareAndSwap(state, nil)
	}, true
}
