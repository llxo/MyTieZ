//go:build darwin && !ios

package sys

import (
	"errors"
	"os/exec"
	"sync/atomic"
	"time"

	"github.com/ebitengine/purego/objc"
)

const (
	kVKANSIV                         uint16 = 0x09
	kCGEventFlagMaskCommand          uint64 = 1 << 20
	kCGHIDEventTap                   uint32 = 0
	kCGEventSourceStateHIDSystemState int32  = 1
)

var axPrompted atomic.Bool

// CancelGameModePaste is a no-op on macOS.
func CancelGameModePaste() {}

// HasPastePermission reports whether macOS Accessibility permission is granted
// without triggering a system prompt.
func HasPastePermission() bool {
	if err := ensureDarwinLibs(); err != nil {
		return false
	}
	if axIsProcessTrusted == nil {
		return false
	}
	return axIsProcessTrusted()
}

// OpenAccessibilitySettings prompts the native macOS Accessibility dialog when
// not yet trusted (which registers the app in the Accessibility list), or
// opens System Settings -> Privacy & Security -> Accessibility if already trusted.
func OpenAccessibilitySettings() error {
	if !HasPastePermission() {
		if err := ensureDarwinLibs(); err != nil {
			return err
		}
		if axIsProcessTrustedWithOptions != nil {
			promptAccessibilityDialog()
			return nil
		}
	}
	return exec.Command("open", "x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility").Start()
}

func promptAccessibilityDialog() {
	if axIsProcessTrustedWithOptions == nil {
		return
	}
	withAutoreleasePool(func() {
		key := axTrustedCheckPromptKey
		if key == 0 {
			key = goToNSString("AXTrustedCheckOptionPrompt")
		}
		dictCls := cachedClass("NSDictionary")
		numCls := cachedClass("NSNumber")
		if dictCls != 0 && numCls != 0 && key != 0 {
			yes := objcSend(objc.ID(numCls), cachedSel("numberWithBool:"), 1)
			dict := objcSend(objc.ID(dictCls), cachedSel("dictionaryWithObject:forKey:"), uintptr(yes), uintptr(key))
			if dict != 0 {
				axIsProcessTrustedWithOptions(uintptr(dict))
			}
		}
	})
}

// EnsurePastePermission checks macOS Accessibility permission required to post
// synthetic keyboard events, prompting the system dialog at most once per
// process when not yet trusted.
func EnsurePastePermission() error {
	if err := ensureDarwinLibs(); err != nil {
		return err
	}
	if axIsProcessTrusted == nil {
		return errors.New("macOS ApplicationServices symbols unavailable")
	}
	if !axIsProcessTrusted() {
		if axPrompted.CompareAndSwap(false, true) {
			promptAccessibilityDialog()
		}
		return ErrAccessibilityPermission
	}
	return nil
}

// SendPasteWith posts a synthetic Cmd+V keystroke via CoreGraphics on macOS.
func SendPasteWith(method, text string, isTextKind bool) error {
	if err := EnsurePastePermission(); err != nil {
		return err
	}
	if cgEventSourceCreate == nil || cgEventCreateKeyboardEvent == nil || cgEventSetFlags == nil || cgEventPost == nil || cfRelease == nil {
		return errors.New("macOS CoreGraphics symbols unavailable")
	}

	src := cgEventSourceCreate(kCGEventSourceStateHIDSystemState)
	if src != 0 {
		defer cfRelease(src)
	}
	down := cgEventCreateKeyboardEvent(src, kVKANSIV, true)
	if down == 0 {
		return errors.New("CGEventCreateKeyboardEvent keydown returned nil")
	}
	defer cfRelease(down)

	up := cgEventCreateKeyboardEvent(src, kVKANSIV, false)
	if up == 0 {
		return errors.New("CGEventCreateKeyboardEvent keyup returned nil")
	}
	defer cfRelease(up)

	cgEventSetFlags(down, kCGEventFlagMaskCommand)
	cgEventSetFlags(up, kCGEventFlagMaskCommand)

	cgEventPost(kCGHIDEventTap, down)
	time.Sleep(15 * time.Millisecond)
	cgEventPost(kCGHIDEventTap, up)
	return nil
}
