//go:build darwin && !ios

package sys

import (
	"errors"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ebitengine/purego/objc"
)

const (
	kVKANSIV                          uint16 = 0x09
	kCGEventFlagMaskShift             uint64 = 1 << 17
	kCGEventFlagMaskControl           uint64 = 1 << 18
	kCGEventFlagMaskAlternate         uint64 = 1 << 19
	kCGEventFlagMaskCommand           uint64 = 1 << 20
	kCGEventFlagMaskPasteModifiers           = kCGEventFlagMaskShift | kCGEventFlagMaskControl | kCGEventFlagMaskAlternate | kCGEventFlagMaskCommand
	kCGHIDEventTap                    uint32 = 0
	kCGEventSourceStatePrivate        int32  = -1
	kCGEventSourceStateHIDSystemState int32  = 1

	darwinModifierReleaseWaitMax  = 180 * time.Millisecond
	darwinModifierReleaseWaitStep = 10 * time.Millisecond
)

var (
	axPrompted atomic.Bool
	pasteMu    sync.Mutex
)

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

func waitForDarwinModifiersRelease() {
	if cgEventSourceFlagsState == nil {
		return
	}
	if cgEventSourceFlagsState(kCGEventSourceStateHIDSystemState)&kCGEventFlagMaskPasteModifiers == 0 {
		return
	}
	deadline := time.Now().Add(darwinModifierReleaseWaitMax)
	for time.Now().Before(deadline) {
		time.Sleep(darwinModifierReleaseWaitStep)
		if cgEventSourceFlagsState(kCGEventSourceStateHIDSystemState)&kCGEventFlagMaskPasteModifiers == 0 {
			time.Sleep(15 * time.Millisecond)
			return
		}
	}
}

// SendPasteWith posts a synthetic Cmd+V keystroke via CoreGraphics on macOS.
func SendPasteWith(method, text string, isTextKind bool) error {
	if err := EnsurePastePermission(); err != nil {
		return err
	}
	if cgEventSourceCreate == nil || cgEventCreateKeyboardEvent == nil || cgEventSetFlags == nil || cgEventPost == nil || cfRelease == nil {
		return errors.New("macOS CoreGraphics symbols unavailable")
	}

	pasteMu.Lock()
	defer pasteMu.Unlock()

	waitForDarwinModifiersRelease()

	src := cgEventSourceCreate(kCGEventSourceStatePrivate)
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
	time.Sleep(25 * time.Millisecond)
	cgEventPost(kCGHIDEventTap, up)
	return nil
}
